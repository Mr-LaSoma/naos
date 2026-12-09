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
		g.genLocalDecl(s, s.Value, info, "variable")

	case *ast.ConstDeclaration:
		g.genLocalDecl(s, s.Value, info, "constant")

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

// genLocalDecl handles both a local var and a local const declaration:
// allocate a slot, register it in the storage map, and store the value.
// The only difference between the two is the symbol kind (and the error
// message), so they share this single implementation.
func (g *Gen) genLocalDecl(node ast.Node, valueExpr ast.Expression, info *typechecker.Info, kind string) {
	sym := info.SymbolOf(node)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, node.Span(), "no symbol for %s", kind)
		return
	}

	typ := g.llvmType(sym.Type)
	ptr := g.entry.NewAlloca(typ)
	g.storage[sym] = ptr

	val := g.genExpr(valueExpr, info)
	g.entry.NewStore(val, ptr)
}

// genReturn generates a return statement.
func (g *Gen) genReturn(r *ast.ReturnStatement, info *typechecker.Info) {
	if r.Expression == nil {
		g.entry.NewRet(nil)
		return
	}
	g.entry.NewRet(g.genExpr(r.Expression, info))
}

// genAssignment emits "x <- value;" as a store into the target's storage.
func (g *Gen) genAssignment(s *ast.AssignmentStatement, info *typechecker.Info) {
	sym := info.Referenced(s.Target)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, s.Span(), "no symbol for assignment target")
		return
	}

	ptr := g.storage[sym]
	if ptr == nil {
		g.ctx.ErrorfAt(diag.KindInternal, s.Span(), "no storage for %q", sym.Name)
		return
	}

	val := g.genExpr(s.Value, info)
	g.entry.NewStore(val, ptr)
}
