package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"
)

// parseTopLevelDeclaration is the dispatcher of the llvm ir generator methods for the
// declarations found inside the ast.File Declarations member.
//
// NOTE: if a non top level declaration is passed inside the method
// this will return false and add an error to the context.
func (g *Gen) parseTopLevelDeclaration(decl ast.Declaration, info *typechecker.Info) bool {
	switch decl := decl.(type) {
	case *ast.VarDeclaration:
		return g.parseVariableDeclaration(decl, info)

	case *ast.ConstDeclaration:
		return g.parseConstDeclaration(decl, info)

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
	g.funcByName[fd.Name] = irFunc

	if typechecker.HasAnnotation(fd, "inline") {
		irFunc.FuncAttrs = append(irFunc.FuncAttrs, enum.FuncAttrInlineHint)
	}
	if typechecker.HasAnnotation(fd, "noinline") {
		irFunc.FuncAttrs = append(irFunc.FuncAttrs, enum.FuncAttrNoInline)
	}
}

// externalName is the LLVM symbol the function is declared with.
// @extern(name = "x") overrides the source name (e.g. the Naos function
// "my_c_function" can be linked against a C symbol "normal_c_function").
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
	fn := g.funcByName[fd.Name]
	if fn == nil {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q was not declared", fd.Name)
		return false
	}
	if fn.Blocks != nil {
		return true
	}

	sym := info.SymbolOf(fd)
	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q has no signature", fd.Name)
		return false
	}

	// bodyless function (builtin / extern): declare only.
	if fd.Body == nil {
		return true
	}

	g.cur = fn
	defer func() { g.cur = nil }()

	entry := fn.NewBlock("entry")
	g.entry = entry

	g.locals = map[ast.Node]value.Value{}
	defer func() { g.locals = map[ast.Node]value.Value{} }()
	for i, p := range fd.Parameters {
		ptr := entry.NewAlloca(g.llvmType(sig.Params[i]))
		entry.NewStore(fn.Params[i], ptr)
		g.locals[p] = ptr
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

func (g *Gen) parseVariableDeclaration(decl *ast.VarDeclaration, info *typechecker.Info) bool {
	sym := info.SymbolOf(decl)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, decl.Span(), "no symbol for variable %q", decl.Name)
		return false
	}
	g.defineGlobal(decl.Name, sym.Type, decl.Value, info)
	return true
}

func (g *Gen) parseConstDeclaration(decl *ast.ConstDeclaration, info *typechecker.Info) bool {
	sym := info.SymbolOf(decl)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, decl.Span(), "no symbol for constant %q", decl.Name)
		return false
	}
	g.defineGlobal(decl.Name, sym.Type, decl.Value, info)
	return true
}

// defineGlobal defines a top-level variable / constant. If the initializer
// is a compile-time constant it is used directly; otherwise the global is
// defined with a zeroinitializer and scheduled for runtime initialization
// by the global constructor (see generateGlobalInit).
func (g *Gen) defineGlobal(name string, typ typechecker.Type, initExpr ast.Expression, info *typechecker.Info) {
	llvmTyp := g.llvmType(typ)

	init := g.genConstExpr(initExpr, info)
	if init == nil {
		// not a compile-time constant: initialize it at runtime
		gl := g.module.NewGlobalDef(name, constant.NewZeroInitializer(llvmTyp))
		g.globalInits = append(g.globalInits, globalInit{global: gl, value: initExpr})
		return
	}

	g.module.NewGlobalDef(name, init)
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
	entry.NewRet(nil) // "ret void"

	// @llvm.global_ctors = [ { i32 0, ptr @__naos_global_init, i8* null } ]
	// NOTE: the third field must be i8*, not void* (void pointers are invalid in LLVM).
	ctorPtrType := ctor.Type() // pointer to the function
	entryType := types.NewStruct(types.I32, ctorPtrType, types.I8Ptr)
	ctorEntry := constant.NewStruct(entryType,
		constant.NewInt(types.I32, 0),
		ctor,
		constant.NewNull(types.I8Ptr),
	)
	ctorsType := types.NewArray(1, entryType)
	ctors := g.module.NewGlobalDef("llvm.global_ctors", constant.NewArray(ctorsType, ctorEntry))
	ctors.Linkage = enum.LinkageAppending // required for intrinsic globals
}
