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
func (g *Gen) parseTopLevelDeclaration(decl ast.Declaration, info *typechecker.Info) bool {
	switch decl := decl.(type) {
	case *ast.VarDeclaration:
		return g.parseVarOrConst(decl, decl.Name, decl.Value, info)

	case *ast.ConstDeclaration:
		return g.parseVarOrConst(decl, decl.Name, decl.Value, info)

	case *ast.FunctionDeclaration:
		return g.generateFunctionBody(decl, info)

	case *ast.TypeDeclaration:
		return true

	case *ast.LinkDeclaration:
		// consumed by the cli
		return true

	case *ast.ExternDeclaration:
		return true

	}

	g.ctx.ErrorfAt(
		diag.KindInternal, decl.Span(),
		"unexpected top level declaration %v", decl,
	)
	return false
}

// parseVarOrConst handles a top-level var or const.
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
// and binds it in the storage map, so that calls from any body find the
// function regardless of source order.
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

	irFunc := g.module.NewFunc(fd.Name, g.llvmType(sig.Result), params...)
	g.storage[sym] = irFunc
}

// declareExtern emits a bare "declare" for an extern function and
// binds it in the storage map. When CName is set, it is used as the
// LLVM/C symbol; otherwise the Naos name is used.
func (g *Gen) declareExtern(ed *ast.ExternDeclaration, info *typechecker.Info) {
	sym := info.SymbolOf(ed)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, ed.Span(), "no symbol for extern %q", ed.Name)
		return
	}
	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, ed.Span(), "extern %q has no signature", ed.Name)
		return
	}

	name := ed.Name
	if ed.CName != "" {
		name = ed.CName
	}

	params := make([]*ir.Param, len(ed.Parameters))
	for i, p := range ed.Parameters {
		params[i] = ir.NewParam(p.Name, g.llvmType(sig.Params[i]))
	}

	irFunc := g.module.NewFunc(name, g.llvmType(sig.Result), params...)
	g.storage[sym] = irFunc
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
		return true
	}

	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q has no signature", fd.Name)
		return false
	}

	// Grammar requires a body; keep a safety check.
	if fd.Body == nil {
		return true
	}

	g.cur = fn
	defer func() { g.cur = nil }()

	g.entry = fn.NewBlock("entry")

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
// the storage map.
func (g *Gen) defineGlobal(sym *typechecker.Symbol, initExpr ast.Expression, info *typechecker.Info) {
	llvmTyp := g.llvmType(sym.Type)

	init := g.genConstExpr(initExpr, info)
	if init == nil {
		gl := g.module.NewGlobalDef(sym.Name, constant.NewZeroInitializer(llvmTyp))
		g.storage[sym] = gl
		g.globalInits = append(g.globalInits, globalInit{global: gl, value: initExpr})
		return
	}

	gl := g.module.NewGlobalDef(sym.Name, init)
	g.storage[sym] = gl
}

// generateGlobalInit emits __naos_global_init and registers it in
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
