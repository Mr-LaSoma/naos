package ast

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// ZeroValueExpression is used when variables or constant are declared
// without a value, this node matches every type and returns the zero
// value defined into the codegen / typechecker.
type ZeroValueExpression struct {
	Span_ diag.Span
}

// implementations

func (e *ZeroValueExpression) Span() diag.Span { return e.Span_ }
func (e *ZeroValueExpression) Expression()     {}
func (e *ZeroValueExpression) String() string  { return "@zero" }

// IntegerExpression is used on any type of integer expression
type IntegerExpression struct {
	Value string
	Span_ diag.Span
}

// implementations

func (e *IntegerExpression) Span() diag.Span { return e.Span_ }
func (e *IntegerExpression) Expression()     {}
func (e *IntegerExpression) String() string  { return e.Value }

// FloatExpression is like the IntegerExpression node
// but for floating point literals
type FloatExpression struct {
	Value string
	Span_ diag.Span
}

// implementations

func (e *FloatExpression) Span() diag.Span { return e.Span_ }
func (e *FloatExpression) Expression()     {}
func (e *FloatExpression) String() string  { return e.Value }

// BoolExpression is used on "true" and "false" literals
//
// NOTE: in llvm there are no booleans just i1 so this should
// be converted correctly
type BoolExpression struct {
	Value bool
	Span_ diag.Span
}

func (e *BoolExpression) Span() diag.Span { return e.Span_ }
func (e *BoolExpression) Expression()     {}
func (e *BoolExpression) String() string  { return strconv.FormatBool(e.Value) }

// WordExpression is used when a identifier (variable or constant)
// is found inside an expression
type WordExpression struct {
	Name  string
	Span_ diag.Span
}

// implementations

func (e *WordExpression) Span() diag.Span { return e.Span_ }
func (e *WordExpression) Expression()     {}
func (e *WordExpression) String() string  { return e.Name }

// FunctionCallExpression is the AST node that represents a
// call for a specific function, this node should implement
// both expression and statement interfaces so it can be used
// as a value and as a raw function call inside a body
type FunctionCallExpression struct {
	Name      string
	Arguments []Expression
	Span_     diag.Span
}

// implementations

func (e *FunctionCallExpression) Span() diag.Span { return e.Span_ }
func (e *FunctionCallExpression) Expression()     {}
func (e *FunctionCallExpression) Statement()      {} // implements statement aswell to be used inside a body
func (e *FunctionCallExpression) String() string {
	var sb strings.Builder
	for i, exp := range e.Arguments {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(exp.String())
	}

	return fmt.Sprintf("%s(%s)", e.Name, sb.String())
}

// BinaryExpression is the AST node for a binary operation
// (e.g. "a + b", "x < y", "p && q").
type BinaryExpression struct {
	Operator string
	Left     Expression
	Right    Expression
	Span_    diag.Span
}

// implementations

func (e *BinaryExpression) Span() diag.Span { return e.Span_ }
func (e *BinaryExpression) Expression()     {}
func (e *BinaryExpression) String() string {
	return fmt.Sprintf("%v %s %v", e.Left, e.Operator, e.Right)
}

// UnaryExpression is the AST node for a prefix unary operation
// (e.g. "-x", "!b", "~n").
type UnaryExpression struct {
	Operator string
	Operand  Expression
	Span_    diag.Span
}

// implementations

func (e *UnaryExpression) Span() diag.Span { return e.Span_ }
func (e *UnaryExpression) Expression()     {}
func (e *UnaryExpression) String() string {
	return fmt.Sprintf("(%s%v)", e.Operator, e.Operand)
}
