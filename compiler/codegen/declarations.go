package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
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
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, decl.Span(),
		"unexpected top level declaration %v", decl,
	)
	return false
}

// declareFunction creates the LLVM function (signature only, no body) so
// that other functions can already call it. It is run in the first pass.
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
	g.module.NewFunc(fd.Name, g.llvmType(sig.Result), params...)
}

// generateFunctionBody fills in the body of a function that was already
// declared in the first pass.
func (g *Gen) generateFunctionBody(fd *ast.FunctionDeclaration, info *typechecker.Info) bool {
	fn := g.findFunc(fd.Name)
	if fn == nil {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q was not declared", fd.Name)
		return false
	}
	if fn.Blocks != nil {
		return true // already generated
	}

	sym := info.SymbolOf(fd)
	sig, ok := sym.Type.(*typechecker.Signature)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, fd.Span(), "function %q has no signature", fd.Name)
		return false
	}

	// a bodyless function is already an error in the typechecker;
	// there is nothing to generate.
	if fd.Body == nil {
		return true
	}

	g.cur = fn
	defer func() { g.cur = nil }()

	// parameters are bound to the LLVM parameter values
	g.locals = map[ast.Node]value.Value{}
	for i, p := range fd.Parameters {
		g.locals[p] = fn.Params[i]
	}
	defer func() { g.locals = map[ast.Node]value.Value{} }()

	entry := fn.NewBlock("entry")
	g.entry = entry

	for _, s := range fd.Body.Statements {
		g.genStatement(s, info)
	}

	// if the body did not end with a terminator, add one
	if g.entry.Term == nil {
		if sig.Result == typechecker.Void {
			g.entry.NewRet(nil) // "ret void"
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
	typ := g.llvmType(sym.Type)

	// the initializer is a constant expression (literals, other globals)
	init := g.genConstExpr(decl.Value, info)
	if init == nil {
		init = constant.NewZeroInitializer(typ)
	}

	g.module.NewGlobalDef(decl.Name, init)
	return true
}

func (g *Gen) parseConstDeclaration(decl *ast.ConstDeclaration, info *typechecker.Info) bool {
	sym := info.SymbolOf(decl)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, decl.Span(), "no symbol for constant %q", decl.Name)
		return false
	}
	typ := g.llvmType(sym.Type)

	init := g.genConstExpr(decl.Value, info)
	if init == nil {
		init = constant.NewZeroInitializer(typ)
	}

	g.module.NewGlobalDef(decl.Name, init)
	return true
}
