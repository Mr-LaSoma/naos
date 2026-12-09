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

	case *ast.AssignmentStatement:
		c.checkAssignment(s)
		return false

	default:
		c.internalf(s.Span(), "unexpected statement %T", s)
	}
	return false
}

func (c *Checker) checkReturn(r *ast.ReturnStatement) {
	if c.fn == nil {
		c.errorf(r.Span(), "'return' outside of a function")
		if r.Expression != nil {
			c.inferExpr(r.Expression, nil)
		}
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

// checkAssignment checks an assignment "x <- value;":
//
//   - the target must resolve to a mutable symbol (var or param)
//   - the value must be assignable to the target's type
//
// The target is recorded in the "uses" table so codegen can locate
// its symbol, and its inferred type is stored like for any other
// identifier expression.
func (c *Checker) checkAssignment(s *ast.AssignmentStatement) {
	target, ok := s.Target.(*ast.WordExpression)
	if !ok {
		c.internalf(s.Span(), "assignment target is %T, not an identifier", s.Target)
		c.inferValue(s.Value, nil)
		return
	}

	sym := c.scope.Lookup(target.Name)
	if sym == nil {
		c.errorf(target.Span(), "undefined variable %q", target.Name)
		c.inferValue(s.Value, nil)
		return
	}
	c.info.uses[target] = sym
	c.info.types[target] = sym.Type

	switch sym.Kind {
	case SymVar:
		// assignable

	case SymParam:
		if sym.IsConst {
			c.errorf(target.Span(), "cannot assign to const parameter %q", target.Name)
			c.notef(sym.Span, "%q declared here", target.Name)
			c.inferValue(s.Value, sym.Type)
			return
		}
		// assignable

	case SymConst:
		c.errorf(target.Span(), "cannot assign to constant %q", target.Name)
		c.notef(sym.Span, "%q declared here", target.Name)
		c.inferValue(s.Value, sym.Type)
		return

	case SymFunc:
		c.errorf(target.Span(), "cannot assign to function %q", target.Name)
		c.inferValue(s.Value, nil)
		return

	case SymType:
		c.errorf(target.Span(), "cannot assign to type %q", target.Name)
		c.inferValue(s.Value, nil)
		return

	default:
		c.internalf(target.Span(), "unexpected symbol kind %v", sym.Kind)
		return
	}

	c.checkAssignable(s.Value, sym.Type)
}
