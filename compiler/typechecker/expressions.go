package typechecker

import (
	"fmt"
	"math/big"

	"github.com/Mr-LaSoma/naos-scuola/ast"
)

// inferExpr computes (and records in Info.Types) the type of an expression.
// The result can be void.
//
// hint is the type the context expects, or nil. It is used ONLY to choose
// the type of literals (`var a: u8 = 5` makes 5 a u8); the caller is still
// responsible for verifying that the result matches (see checkAssignable).
func (c *Checker) inferExpr(e ast.Expression, hint Type) Type {
	t := c.inferExprInner(e, hint)
	c.info.types[e] = t
	return t
}

func (c *Checker) inferExprInner(e ast.Expression, hint Type) Type {
	switch e := e.(type) {
	case *ast.IntegerExpression:
		return c.inferInteger(e, hint)
	case *ast.FloatExpression:
		return c.inferFloat(e, hint)
	case *ast.BoolExpression:
		return Bool
	case *ast.WordExpression:
		return c.inferWord(e)
	case *ast.FunctionCallExpression:
		return c.inferCall(e)
	case *ast.ZeroValueExpression:
		c.errorf(e.Span(), "cannot infer the type of a declaration without type and value")
		return Invalid
	}
	fmt.Printf("%v\n", e)

	c.internalf(e.Span(), "unexpected expression %T", e)
	return Invalid
}

// inferValue is inferExpr for places that need an actual value:
// void is rejected there.
func (c *Checker) inferValue(e ast.Expression, hint Type) Type {
	t := c.inferExpr(e, hint)
	if t == Void {
		c.errorf(e.Span(), "expression of type void cannot be used as a value")
		return Invalid
	}
	return t
}

// checkAssignable checks that e is a value assignable to the type want.
func (c *Checker) checkAssignable(e ast.Expression, want Type) {
	got := c.inferValue(e, want)
	if got == Invalid || want == Invalid {
		return
	}
	if !Assignable(got, want) {
		c.errorf(e.Span(), "type mismatch: expected %s, found %s", want, got)
	}
}

// +----------+
// | Literals |
// +----------+

// inferInteger: an integer literal takes the hinted type if it is an
// integer (or a float), otherwise it defaults to int.
// The value must fit in the chosen type.
func (c *Checker) inferInteger(e *ast.IntegerExpression, hint Type) Type {
	h, _ := hint.(*Basic)
	if h != nil && h.IsFloat() {
		if !c.checkFloatFits(e.Span(), e.Value, h) {
			return Invalid
		}
		return h
	}

	t := Int
	if h != nil && h.IsInteger() {
		t = h
	}

	v, ok := new(big.Int).SetString(e.Value, 10)
	if !ok {
		c.internalf(e.Span(), "invalid integer literal value %q", e.Value)
		return Invalid
	}

	min, max := t.IntRange()
	if v.Cmp(min) < 0 || v.Cmp(max) > 0 {
		c.errorf(e.Span(), "literal %s does not fit in type %s (range %s..%s)", e.Value, t, min, max)
		return Invalid
	}
	return t
}

// inferFloat: a float literal takes the hinted float type, otherwise f64.
func (c *Checker) inferFloat(e *ast.FloatExpression, hint Type) Type {
	t := F64
	if h, ok := hint.(*Basic); ok && h.IsFloat() {
		t = h
	}

	fmt.Printf("%v\n", e.String())
	if !c.checkFloatFits(e.Span(), e.Value, t) {
		return Invalid
	}
	return t
}

// +-------------+
// | Identifiers |
// +-------------+

func (c *Checker) inferWord(e *ast.WordExpression) Type {
	sym := c.scope.Lookup(e.Name)
	if sym == nil {
		c.errorf(e.Span(), "undefined variable %q", e.Name)
		return Invalid
	}
	c.info.uses[e] = sym

	switch sym.Kind {
	case SymVar, SymConst, SymParam:
		return sym.Type
	case SymFunc:
		// when function values exist, return sym.Type (a *Signature) here
		c.errorf(e.Span(), "function %q cannot be used as a value", e.Name)
	default:
		c.errorf(e.Span(), "%q is a %s, not a value", e.Name, sym.Kind)
	}
	return Invalid
}

// +---------------+
// | Function call |
// +---------------+

// inferCall checks a call against the signature of the function and
// returns its result type (possibly void).
func (c *Checker) inferCall(e *ast.FunctionCallExpression) Type {
	sym := c.scope.Lookup(e.Name)

	if sym == nil || sym.Kind != SymFunc {
		if sym == nil {
			c.errorf(e.Span(), "undefined function %q", e.Name)
		} else {
			c.errorf(e.Span(), "%q is a %s, not a function", e.Name, sym.Kind)
			c.notef(sym.Span, "%q declared here", e.Name)
		}
		// still check the arguments so their own errors are reported
		for _, arg := range e.Arguments {
			c.inferValue(arg, nil)
		}
		return Invalid
	}

	c.info.uses[e] = sym
	sig := sym.Type.(*Signature)

	if len(e.Arguments) != len(sig.Params) {
		c.errorf(e.Span(), "function %q expects %d argument(s), got %d",
			e.Name, len(sig.Params), len(e.Arguments))
		c.notef(sym.Span, "function %q declared here", e.Name)
	}

	for i, arg := range e.Arguments {
		if i < len(sig.Params) {
			c.checkAssignable(arg, sig.Params[i])
		} else {
			c.inferValue(arg, nil)
		}
	}

	return sig.Result
}
