package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
	"github.com/llir/llvm/ir/types"
)

// parseTopLevelDeclaration is the dispatcher of the codegen methods for
// the declarations found inside the ast.File.
//
// NOTE: if a non top level declaration is passed in, this method
// returns false and adds an error to the context.
func (g *Gen) parseTopLevelDeclaration(decl ast.Declaration, info *typechecker.Info) bool {
	switch decl := decl.(type) {
	case *ast.VarDeclaration:
		return g.parseVarOrConst(decl, decl.Name, decl.Value, info)

	case *ast.ConstDeclaration:
		return g.parseVarOrConst(decl, decl.Name, decl.Value, info)

	case *ast.FunctionDeclaration:
		return g.generateFunctionBody(decl, info)

	case *ast.TypeDeclaration:
		// type declarations (aliases and new types) generate no LLVM code
		return true
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, decl.Span(),
		"unexpected top level declaration %v", decl,
	)
	return false
}

// parseVarOrConst handles a top-level var or const: it looks up its
// symbol, defines the global, and binds the global in the storage map.
func (g *Gen) parseVarOrConst(node ast.Node, name string, value ast.Expression, info *typechecker.Info) bool {
	sym := info.SymbolOf(node)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, node.Span(), "no symbol for %q", name)
		return false
	}
	g.defineGlobal(sym, value, info)
	return true
}

// declareFunction creates the LLVM function declaration (signature only)
// and binds it in the storage map, so that calls from any body — even a
// body defined before this one in source order — find the function.
func (g *Gen) declareFunction(fd *ast.FunctionDeclaration, info *typechecker.Info) {
	sym := info.SymbolOf(fd)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "no symbol for function %q", fd.Name)
		return
	}
	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q has no signature", fd.Name)
		return
	}

	params := make([]*ir.Param, len(fd.Parameters))
	for i, p := range fd.Parameters {
		params[i] = ir.NewParam(p.Name, g.llvmType(sig.Params[i]))
	}

	irFunc := g.module.NewFunc(externalName(fd), g.llvmType(sig.Result), params...)
	g.storage[sym] = irFunc

	if typechecker.HasAnnotation(fd, "inline") {
		irFunc.FuncAttrs = append(irFunc.FuncAttrs, enum.FuncAttrInlineHint)
	}
	if typechecker.HasAnnotation(fd, "noinline") {
		irFunc.FuncAttrs = append(irFunc.FuncAttrs, enum.FuncAttrNoInline)
	}
}

// externalName is the LLVM symbol the function is declared with.
// @extern(name = "x") overrides the source name.
func externalName(fd *ast.FunctionDeclaration) string {
	if ann := typechecker.FindAnnotation(fd, "extern"); ann != nil {
		if v, ok := ann.Args["name"]; ok {
			return v
		}
	}
	return fd.Name
}

// generateFunctionBody fills in the body of a function that was already
// declared in the first pass.
func (g *Gen) generateFunctionBody(fd *ast.FunctionDeclaration, info *typechecker.Info) bool {
	sym := info.SymbolOf(fd)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "no symbol for function %q", fd.Name)
		return false
	}

	fn := g.funcOf(sym)
	if fn == nil {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q was not declared", fd.Name)
		return false
	}
	if fn.Blocks != nil {
		return true // already generated
	}

	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q has no signature", fd.Name)
		return false
	}

	// bodyless function (@extern / @builtin): declare only.
	if fd.Body == nil {
		return true
	}

	g.cur = fn
	defer func() { g.cur = nil }()

	g.entry = fn.NewBlock("entry")

	// Bind parameters to alloca slots and register their symbols.
	for i, p := range fd.Parameters {
		psym := info.SymbolOf(p)
		if psym == nil {
			g.ctx.ErrorfAt(diag.KindInternal, p.Span(), "no symbol for parameter %q", p.Name)
			continue
		}
		ptr := g.entry.NewAlloca(g.llvmType(sig.Params[i]))
		g.entry.NewStore(fn.Params[i], ptr)
		g.storage[psym] = ptr
	}

	for _, s := range fd.Body.Statements {
		g.genStatement(s, info)
	}

	if g.entry.Term == nil {
		if sig.Result == typechecker.Void {
			g.entry.NewRet(nil)
		} else {
			g.entry.NewRet(constant.NewUndef(g.llvmType(sig.Result)))
		}
	}
	return true
}

// defineGlobal defines a top-level variable / constant and binds it in
// the storage map. If the initializer is a compile-time constant it is
// used directly; otherwise the global is defined with a zeroinitializer
// and scheduled for runtime initialization by the global constructor.
func (g *Gen) defineGlobal(sym *typechecker.Symbol, initExpr ast.Expression, info *typechecker.Info) {
	llvmTyp := g.llvmType(sym.Type)

	init := g.genConstExpr(initExpr, info)
	if init == nil {
		// not a compile-time constant: initialize it at runtime
		gl := g.module.NewGlobalDef(sym.Name, constant.NewZeroInitializer(llvmTyp))
		g.storage[sym] = gl
		g.globalInits = append(g.globalInits, globalInit{global: gl, value: initExpr})
		return
	}

	gl := g.module.NewGlobalDef(sym.Name, init)
	g.storage[sym] = gl
}

// generateGlobalInit emits a __naos_global_init function that stores the
// runtime initializers into their globals, and registers it in
// @llvm.global_ctors so it runs before main.
func (g *Gen) generateGlobalInit(info *typechecker.Info) {
	ctor := g.module.NewFunc("__naos_global_init", types.Void)
	entry := ctor.NewBlock("entry")

	g.cur = ctor
	g.entry = entry
	defer func() { g.entry = nil; g.cur = nil }()

	for _, gi := range g.globalInits {
		val := g.genExpr(gi.value, info)
		entry.NewStore(val, gi.global)
	}
	entry.NewRet(nil)

	// @llvm.global_ctors = [ { i32 0, ptr @__naos_global_init, i8* null } ]
	ctorPtrType := ctor.Type()
	entryType := types.NewStruct(types.I32, ctorPtrType, types.I8Ptr)
	ctorEntry := constant.NewStruct(entryType,
		constant.NewInt(types.I32, 0),
		ctor,
		constant.NewNull(types.I8Ptr),
	)
	ctorsType := types.NewArray(1, entryType)
	ctors := g.module.NewGlobalDef("llvm.global_ctors", constant.NewArray(ctorsType, ctorEntry))
	ctors.Linkage = enum.LinkageAppending
}
