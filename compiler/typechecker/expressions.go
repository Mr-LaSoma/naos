package typechecker

import (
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

	case *ast.StringExpression:
		return c.inferString(e)

	case *ast.WordExpression:
		return c.inferWord(e)

	case *ast.ArrayExpression:
		return c.inferArray(e, hint)

	case *ast.FunctionCallExpression:
		return c.inferCall(e)

	case *ast.BinaryExpression:
		return c.inferBinary(e, hint)

	case *ast.UnaryExpression:
		return c.inferUnary(e, hint)

	case *ast.ZeroValueExpression:
		c.errorf(e.Span(), "cannot infer the type of a declaration without type and value")
		return Invalid
	}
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
	base := UnderlyingBasic(hint)

	if base != nil && base.IsFloat() {
		if !c.checkFloatFits(e.Span(), e.Value, base) {
			return Invalid
		}
		return base
	}

	t := Int
	if base != nil && base.IsInteger() {
		t = base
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

	if base != nil && base.IsInteger() {
		return hint
	}
	return t
}

// inferFloat: a float literal takes the hinted float type, otherwise f64.
func (c *Checker) inferFloat(e *ast.FloatExpression, hint Type) Type {
	base := UnderlyingBasic(hint)

	t := F64
	if base != nil && base.IsFloat() {
		t = base
	}

	if !c.checkFloatFits(e.Span(), e.Value, t) {
		return Invalid
	}

	if base != nil && base.IsFloat() {
		return hint
	}

	return t
}

// inferString types a string literal as [N]u8, where N is the number
// of bytes in the literal (no null terminator). The hint is ignored:
// a string literal always has its natural [N]u8 type; the caller
// checks assignability against the expected type.
func (c *Checker) inferString(e *ast.StringExpression) Type {
	return &Array{Len: len(e.Value), Elem: U8}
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
	case SymVar, SymConst, SymParam, SymFunc:
		return sym.Type
	default:
		c.errorf(e.Span(), "%q is a %s, not a value", e.Name, sym.Kind)
	}
	return Invalid
}

// +---------------+
// | Array literal |
// +---------------+

// inferArray checks an array literal "[e1, e2, ...]".
// The hint, when it is an array type, drives both the expected length
// and the element type. Without an array hint:
//   - the length is the number of elements
//   - the element type comes from the first element (with no hint),
//     and every other element must be assignable to it
//
// An empty literal requires an array hint to infer the element type.
func (c *Checker) inferArray(e *ast.ArrayExpression, hint Type) Type {
	var elemHint Type
	expectedLen := -1

	if arr, ok := hint.(*Array); ok {
		elemHint = arr.Elem
		expectedLen = arr.Len
	}

	n := len(e.Elements)

	if n == 0 {
		if expectedLen != 0 || elemHint == nil {
			c.errorf(e.Span(),
				"cannot infer the element type of an empty array literal; annotate the type")
			return Invalid
		}
		return &Array{Len: 0, Elem: elemHint}
	}

	if expectedLen >= 0 && expectedLen != n {
		c.errorf(e.Span(),
			"array literal has %d element(s), but the expected type has %d", n, expectedLen)
		return Invalid
	}

	elemType := c.inferValue(e.Elements[0], elemHint)
	if elemType == Invalid {
		return Invalid
	}

	for i, el := range e.Elements[1:] {
		c.checkAssignable(el, elemType)
		_ = i
	}

	return &Array{Len: n, Elem: elemType}
}

// +---------------+
// | Function call |
// +---------------+

// inferCall checks a call against the signature of the function and
// returns its result type (possibly void).
//
// If the name resolves to a type instead of a function, the call is
// treated as an explicit conversion (see inferConversion).
func (c *Checker) inferCall(e *ast.FunctionCallExpression) Type {
	sym := c.scope.Lookup(e.Name)

	if sym == nil {
		c.errorf(e.Span(), "undefined function %q", e.Name)
		for _, arg := range e.Arguments {
			c.inferValue(arg, nil)
		}
		return Invalid
	}

	switch sym.Kind {
	case SymFunc:
		sig := sym.Type.(*Signature)
		return c.checkCall(e, sym, sig, "function \""+e.Name+"\"", true)

	case SymType:
		return c.inferConversion(e, sym)

	case SymVar, SymConst, SymParam:
		if sig, ok := sym.Type.(*Signature); ok {
			return c.checkCall(e, sym, sig, "call to \""+e.Name+"\"", false)
		}
		c.errorf(e.Span(), "%q is a %s of type %s, not a function", e.Name, sym.Kind, sym.Type)
		c.notef(sym.Span, "%q declared here", e.Name)
		for _, arg := range e.Arguments {
			c.inferValue(arg, nil)
		}
		return Invalid

	default:
		c.errorf(e.Span(), "%q is a %s, not a function", e.Name, sym.Kind)
		c.notef(sym.Span, "%q declared here", e.Name)
		for _, arg := range e.Arguments {
			c.inferValue(arg, nil)
		}
		return Invalid
	}
}

// checkCall is the shared implementation of direct and indirect calls.
//
// When isDirect is true, the callee's symbol points to a function or
// extern declaration, and its trailing defaults relax the minimum
// argument count. Indirect calls have no defaults (Signatures do not
// carry them).
func (c *Checker) checkCall(
	e *ast.FunctionCallExpression,
	sym *Symbol,
	sig *Signature,
	what string,
	isDirect bool,
) Type {
	req := len(sig.Params)
	if isDirect {
		req -= defaultCount(sym)
	}

	if len(e.Arguments) < req {
		c.errorf(e.Span(), "%s expects at least %d argument(s), got %d",
			what, req, len(e.Arguments))
		if sym.Decl != nil {
			c.notef(sym.Span, "%q declared here", e.Name)
		}
	} else if len(e.Arguments) > len(sig.Params) {
		c.errorf(e.Span(), "%s expects at most %d argument(s), got %d",
			what, len(sig.Params), len(e.Arguments))
		if sym.Decl != nil {
			c.notef(sym.Span, "%q declared here", e.Name)
		}
	}

	for i, arg := range e.Arguments {
		if i < len(sig.Params) {
			c.checkAssignable(arg, sig.Params[i])
		} else {
			c.inferValue(arg, nil)
		}
	}

	c.info.uses[e] = sym
	return sig.Result
}

// inferConversion checks an explicit type conversion "T(x)" and returns
// the target type. The conversion is a no-op at the LLVM level: a NamedType
// has the same representation as its base type.
func (c *Checker) inferConversion(e *ast.FunctionCallExpression, sym *Symbol) Type {
	if len(e.Arguments) != 1 {
		c.errorf(e.Span(), "conversion %q expects 1 argument, got %d",
			e.Name, len(e.Arguments))
		return Invalid
	}

	arg := e.Arguments[0]

	var hint Type = nil
	if nt, ok := sym.Type.(*NamedType); ok {
		hint = nt.Base
	}

	from := c.inferValue(arg, hint)
	to := sym.Type

	if !Convertible(from, to) {
		c.errorf(e.Span(), "cannot convert %s to %s", from, to)
		if sym.Decl != nil {
			c.notef(sym.Span, "%q declared here", e.Name)
		}
		return Invalid
	}

	c.info.uses[e] = sym
	return to
}

// inferBinary typechecks a binary expression.
//
// Unification strategy: both operands must have the same type. If
// they don't, but one is a numeric literal, the literal is re-inferred
// using the other operand's type as hint (`x + 5` where x is i32 makes
// 5 an i32). This works because the literal rules already accept a hint.
func (c *Checker) inferBinary(e *ast.BinaryExpression, hint Type) Type {
	leftType := c.inferValue(e.Left, hint)
	rightHint := hint
	if leftType != Invalid && leftType != Void {
		rightHint = leftType
	}
	rightType := c.inferValue(e.Right, rightHint)
	if leftType == Invalid || rightType == Invalid {
		return Invalid
	}

	if isPtrType(leftType) || isPtrType(rightType) {
		return c.checkPointerBinary(e, leftType, rightType)
	}

	if !Identical(leftType, rightType) {
		if isNumericLiteral(e.Left) && isNumericType(rightType) {
			lt := c.inferValue(e.Left, rightType)
			if lt == Invalid {
				return Invalid
			}
			leftType = lt
		}

		if !Identical(leftType, rightType) && isNumericLiteral(e.Right) && isNumericType(leftType) {
			rt := c.inferValue(e.Right, leftType)
			if rt == Invalid {
				return Invalid
			}
			rightType = rt
		}
	}

	if !Identical(leftType, rightType) {
		c.errorf(e.Span(), "type mismatch in binary expression: %v and %v", leftType, rightType)
		return Invalid
	}

	return c.binaryResultType(e, leftType)
}

// isPtrType reports whether t is *T or [*]T.
func isPtrType(t Type) bool {
	switch t.(type) {
	case *Pointer, *ArrayPtr:
		return true
	}
	return false
}

// isIntegerType reports whether t is an integer (after unwrapping
// NamedTypes).
func isIntegerType(t Type) bool {
	b := UnderlyingBasic(t)
	return b != nil && b.IsInteger()
}

// checkPointerBinary applies the pointer-arithmetic rules.
//
//	[*]T + int      -> [*]T       (and int + [*]T)
//	[*]T - int      -> [*]T
//	[*]T - [*]T     -> int        (matching element types)
//	[*]T == [*]T    -> bool       (also !=, <, <=, >, >=)
//	*T == *T        -> bool       (also !=; < / > etc. are NOT allowed on *T)
//
// Pointer arithmetic (+ - < <= > >=) is reserved for [*]T: *T does not
// support it, by design. == and != work on both for null-style checks.
func (c *Checker) checkPointerBinary(e *ast.BinaryExpression, lt, rt Type) Type {
	if lt == Invalid || rt == Invalid {
		return Invalid
	}

	_, ltIsPtr := lt.(*Pointer)
	ltArr, ltIsArr := lt.(*ArrayPtr)
	_, rtIsPtr := rt.(*Pointer)
	rtArr, rtIsArr := rt.(*ArrayPtr)

	switch e.Operator {
	case "+":
		if ltIsArr && isIntegerType(rt) {
			return ltArr
		}
		if rtIsArr && isIntegerType(lt) {
			return rtArr
		}
		if ltIsPtr || rtIsPtr {
			c.errorf(e.Span(), "pointer arithmetic requires [*]T, not *T")
			return Invalid
		}
		c.errorf(e.Span(), "invalid operands for %q: %s and %s", e.Operator, lt, rt)
		return Invalid

	case "-":
		if ltIsArr && isIntegerType(rt) {
			return ltArr
		}
		if ltIsArr && rtIsArr {
			if !Identical(ltArr.Elem, rtArr.Elem) {
				c.errorf(e.Span(),
					"pointer subtraction requires matching element types: %s and %s",
					lt, rt)
				return Invalid
			}
			return Int
		}
		if ltIsPtr || rtIsPtr {
			c.errorf(e.Span(), "pointer subtraction requires [*]T, not *T")
			return Invalid
		}
		c.errorf(e.Span(), "invalid operands for %q: %s and %s", e.Operator, lt, rt)
		return Invalid

	case "==", "!=":
		if (ltIsPtr && rtIsPtr) || (ltIsArr && rtIsArr) {
			if !Assignable(lt, rt) && !Assignable(rt, lt) {
				c.errorf(e.Span(), "cannot compare %s with %s", lt, rt)
				return Invalid
			}
			return Bool
		}
		c.errorf(e.Span(), "cannot compare %s with %s", lt, rt)
		return Invalid

	case "<", "<=", ">", ">=":
		if ltIsArr && rtIsArr {
			if !Assignable(lt, rt) && !Assignable(rt, lt) {
				c.errorf(e.Span(), "cannot compare %s with %s", lt, rt)
				return Invalid
			}
			return Bool
		}
		if ltIsPtr || rtIsPtr {
			c.errorf(e.Span(),
				"operator %q requires [*]T operands (comparison on *T is not supported)",
				e.Operator)
			return Invalid
		}
		c.errorf(e.Span(), "invalid operands for %q: %s and %s", e.Operator, lt, rt)
		return Invalid
	}

	c.internalf(e.Span(), "unexpected pointer operator %q", e.Operator)
	return Invalid
}

// binaryResultType applies the operator rules to an already-unified
// operand type.
func (c *Checker) binaryResultType(e *ast.BinaryExpression, t Type) Type {
	basic := UnderlyingBasic(t)
	if basic == nil {
		c.errorf(e.Span(), "operator %q is not supported on type %v", e.Operator, t)
		return Invalid
	}

	switch e.Operator {
	case "+", "-", "*", "/", "<", "<=", ">", ">=":
		if !basic.IsNumeric() {
			c.errorf(e.Span(), "operator %q requires numeric operands, got %s", e.Operator, t)
			return Invalid
		}
		return t

	case "%", "<<", ">>", "&", "|", "^":
		if !basic.IsInteger() {
			c.errorf(e.Span(), "operator %q requires integer operands, got %s", e.Operator, t)
			return Invalid
		}
		return t

	case "==", "!=":
		if basic.Kind != KindBool && !basic.IsNumeric() {
			c.errorf(e.Span(), "operator %q is not supported on type %s", e.Operator, t)
			return Invalid
		}
		return t

	case "&&", "||":
		if basic.Kind != KindBool {
			c.errorf(e.Span(), "operator %q requires boolean operands, got %s", e.Operator, t)
		}
	}

	c.internalf(e.Span(), "unknown binary operator %q", e.Operator)
	return Invalid
}

// isNumericLiteral reports whether an expression is an integer or a float
// ast expression.
func isNumericLiteral(e ast.Expression) bool {
	switch e.(type) {
	case *ast.IntegerExpression, *ast.FloatExpression:
		return true
	}
	return false
}

// isNumericType reports whether the given type is a numeric basic type.
func isNumericType(t Type) bool {
	b, ok := t.(*Basic)
	return ok && b.IsNumeric()
}

// inferUnary typechecks a unary expression.
//
//	-x : x must be signed integer or float (Rust-style: no - on unsigned)
//	+x : x must be numeric (no-op at runtime, unsigned is fine)
//	~x : x must be integer (signed or unsigned)
//	!x : x must be bool
func (c *Checker) inferUnary(e *ast.UnaryExpression, hint Type) Type {
	switch e.Operator {
	case "&":
		return c.inferAddressOf(e)

	case "*":
		return c.inferDeref(e)

	case "-":
		return c.inferNeg(e, hint)

	case "+":
		return c.inferNum(e, e.Operator, hint, false)

	case "~":
		t := c.inferValue(e.Operand, hint)
		if t == Invalid {
			return Invalid
		}
		base := UnderlyingBasic(t)
		if base == nil || !base.IsInteger() {
			c.errorf(e.Span(), "operator %q requires an integer operand, got %s", e.Operator, t)
			return Invalid
		}
		return t

	case "!":
		t := c.inferValue(e.Operand, Bool)
		if t == Invalid {
			return Invalid
		}
		if UnderlyingBasic(t) != Bool {
			c.errorf(e.Span(), "operator %q requires a bool operand, got %s", e.Operator, t)
			return Invalid
		}
		return Bool
	}

	c.internalf(e.Span(), "unknown unary operator %q", e.Operator)
	return Invalid
}

// inferAddressOf types "&e".
//
// The operand must be an lvalue:
//   - a WordExpression referring to a var, const, or parameter
//   - a dereference "*p" (the special case &*p = p)
//
// The resulting type is *T, or *const T if the variable/parameter is
// const. *const T itself is orthogonal: "&x" where x is *const T gives
// "*(*const T)", i.e. a mutable pointer to a const pointer.
func (c *Checker) inferAddressOf(e *ast.UnaryExpression) Type {
	// Special case: &*p = p.
	if inner, ok := e.Operand.(*ast.UnaryExpression); ok && inner.Operator == "*" {
		return c.inferValue(inner.Operand, nil)
	}

	word, ok := e.Operand.(*ast.WordExpression)
	if !ok {
		c.errorf(e.Span(), "cannot take address: operand is not an lvalue")
		return Invalid
	}

	sym := c.scope.Lookup(word.Name)
	if sym == nil {
		c.errorf(e.Span(), "undefined variable %q", word.Name)
		return Invalid
	}

	switch sym.Kind {
	case SymFunc:
		c.errorf(e.Span(),
			"cannot take address of function %q; use the function directly", word.Name)
		return Invalid
	case SymType:
		c.errorf(e.Span(), "cannot take address of type %q", word.Name)
		return Invalid
	}

	c.info.uses[word] = sym
	c.info.types[word] = sym.Type

	constPtr := sym.Kind == SymConst || (sym.Kind == SymParam && sym.IsConst)
	return &Pointer{Inner: sym.Type, Const: constPtr}
}

// inferDeref types "*e". The operand must be a pointer or array
// pointer; the result is its inner / element type.
func (c *Checker) inferDeref(e *ast.UnaryExpression) Type {
	t := c.inferValue(e.Operand, nil)
	if t == Invalid {
		return Invalid
	}

	switch tt := t.(type) {
	case *Pointer:
		return tt.Inner
	case *ArrayPtr:
		return tt.Elem
	}

	c.errorf(e.Span(), "cannot dereference value of type %s", t)
	return Invalid
}

// inferNeg handles "-x". Besides the numeric check, it has a special
// case for the smallest representable literal: with `var x: i32 = -2147483648`,
// the positive value `2147483648` alone doesn't fit in i32, but the
// negated value does, so we must not report a "does not fit" error on
// the operand.
func (c *Checker) inferNeg(e *ast.UnaryExpression, hint Type) Type {
	if lit, ok := e.Operand.(*ast.IntegerExpression); ok {
		base := UnderlyingBasic(hint)
		if base != nil && base.Kind == KindInt {
			if v, ok := new(big.Int).SetString("-"+lit.Value, 10); ok {
				min, max := base.IntRange()
				if v.Cmp(min) >= 0 && v.Cmp(max) <= 0 {
					c.info.types[lit] = hint
					return hint
				}
				c.errorf(e.Span(),
					"literal -%s does not fit in type %s (range %s..%s)",
					lit.Value, base, min, max)
				c.info.types[lit] = Invalid
				return Invalid
			}
		}
	}

	return c.inferNum(e, "-", hint, true)
}

// inferNum checks that the operand of a numeric unary operator is
// numeric, and optionally that it is not unsigned.
//
// rejectUnsigned is true for "-" (unary minus on unsigned is a bug)
// and false for "+" (which is a no-op and accepts any numeric).
func (c *Checker) inferNum(e *ast.UnaryExpression, op string, hint Type, rejectUnsigned bool) Type {
	t := c.inferValue(e.Operand, hint)
	if t == Invalid {
		return Invalid
	}

	base := UnderlyingBasic(t)
	if base == nil || !base.IsNumeric() {
		c.errorf(e.Span(), "operator %q requires a numeric operand, got %s", op, t)
		return Invalid
	}
	if rejectUnsigned && base.Kind == KindUint {
		c.errorf(e.Span(), "operator %q cannot be applied to unsigned type %s", op, t)
		return Invalid
	}
	return t
}
