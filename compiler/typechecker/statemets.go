package typechecker

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
)

// checkBlock checks a block in a new scope.
// It returns true if the block always terminates (returns).
func (c *Checker) checkBlock(b *ast.BodyBlock) (terminates bool) {
	c.pushScope()
	defer c.popScope()

	warned := false
	for _, s := range b.Statements {
		if terminates && !warned {
			c.warnf(s.Span(), "unreachable code")
			warned = true
		}
		if c.checkStatement(s) {
			terminates = true
		}
	}
	return terminates
}

// checkStatement is the dispatcher for the statements.
// It returns true if the statement always terminates the block
// (today only `return`; `if`/`loop` will compute it from their branches).
func (c *Checker) checkStatement(s ast.Statement) (terminates bool) {
	switch s := s.(type) {
	case *ast.VarDeclaration:
		c.checkVariable(s, s.Name, s.Type, s.Value, SymVar, c.cfg.StrictSameScope)

	case *ast.ConstDeclaration:
		c.checkVariable(s, s.Name, s.Type, s.Value, SymConst, c.cfg.StrictSameScope)

	case *ast.ReturnStatement:
		c.checkReturn(s)
		return true

	case *ast.FunctionCallExpression:
		// a call used as a statement: any result type is fine, even void
		c.inferExpr(s, nil)

	default:
		c.internalf(s.Span(), "unexpected statement %T", s)
	}
	return false
}

func (c *Checker) checkReturn(r *ast.ReturnStatement) {
	if c.fn == nil {
		c.errorf(r.Span(), "'return' outside of a function")
		c.inferExpr(r.Expression, nil)
		return
	}

	want := c.fn.sig.Result

	// `return f();` is accepted in a void function when f returns void
	if want == Void {
		if r.Expression == nil {
			return
		}

		got := c.inferExpr(r.Expression, nil)
		if got != Void && got != Invalid {
			c.errorf(r.Expression.Span(), "cannot return a value of type %s from a function returning void", got)
		}
		return
	}

	c.checkAssignable(r.Expression, want)
}
