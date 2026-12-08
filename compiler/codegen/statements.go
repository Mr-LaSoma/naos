package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
)

// genStatement generates a statement in the current block.
func (g *Gen) genStatement(s ast.Statement, info *typechecker.Info) {
	switch s := s.(type) {
	case *ast.VarDeclaration:
		g.genLocalVar(s, info)

	case *ast.ConstDeclaration:
		g.genLocalConst(s, info)

	case *ast.ReturnStatement:
		g.genReturn(s, info)

	case *ast.FunctionCallExpression:
		// a call used as a statement: the result is discarded
		_ = g.genExpr(s, info)

	case *ast.AssignmentStatement:
		g.genAssignment(s, info)

	default:
		g.ctx.ErrorfAt(diag.KindInternal, s.Span(), "unexpected statement %T", s)
	}
}

// genLocalVar generates a local variable: an alloca slot that is
// initialized with the value. The slot is stored in g.locals so that
// later reads of the name load from it.
func (g *Gen) genLocalVar(decl *ast.VarDeclaration, info *typechecker.Info) {
	sym := info.SymbolOf(decl)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, decl.Span(), "no symbol for variable %q", decl.Name)
		return
	}

	typ := g.llvmType(sym.Type)
	ptr := g.entry.NewAlloca(typ)
	g.locals[decl] = ptr

	val := g.genExpr(decl.Value, info)
	g.entry.NewStore(val, ptr)
}

// genLocalConst is like genLocalVar for a local constant.
func (g *Gen) genLocalConst(decl *ast.ConstDeclaration, info *typechecker.Info) {
	sym := info.SymbolOf(decl)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, decl.Span(), "no symbol for constant %q", decl.Name)
		return
	}

	typ := g.llvmType(sym.Type)
	ptr := g.entry.NewAlloca(typ)
	g.locals[decl] = ptr

	val := g.genExpr(decl.Value, info)
	g.entry.NewStore(val, ptr)
}

// genReturn generates a return statement.
func (g *Gen) genReturn(r *ast.ReturnStatement, info *typechecker.Info) {
	if r.Expression == nil {
		g.entry.NewRet(nil) // "ret void"
		return
	}
	g.entry.NewRet(g.genExpr(r.Expression, info))
}

// genAssignment emits "x <- value;" as a store into the target's
// storage (alloca slot for locals/params, the global itself for
// top-level variables).
func (g *Gen) genAssignment(s *ast.AssignmentStatement, info *typechecker.Info) {
	sym := info.Referenced(s.Target)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, s.Span(), "no symbol for assignment target")
		return
	}

	ptr := g.addressOf(sym)
	if ptr == nil {
		g.ctx.ErrorfAt(diag.KindInternal, s.Span(), "no storage for %q", sym.Name)
		return
	}

	val := g.genExpr(s.Value, info)
	g.entry.NewStore(val, ptr)
}
