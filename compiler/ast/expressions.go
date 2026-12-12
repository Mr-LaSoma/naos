package ast

import (
	"fmt"
	"strconv"
	"strings"
)

// ZeroValueExpression is used when variables or constants are declared
// without a value. It matches every type and yields the zero value.
type ZeroValueExpression struct{ Meta }

func (e *ZeroValueExpression) Expression()    {}
func (e *ZeroValueExpression) String() string { return "@zero" }

// IntegerExpression is any integer literal.
type IntegerExpression struct {
	Meta
	Value string
}

func (e *IntegerExpression) Expression()    {}
func (e *IntegerExpression) String() string { return e.Value }

// FloatExpression is any floating point literal.
type FloatExpression struct {
	Meta
	Value string
}

func (e *FloatExpression) Expression()    {}
func (e *FloatExpression) String() string { return e.Value }

// BoolExpression is "true" or "false".
type BoolExpression struct {
	Meta
	Value bool
}

func (e *BoolExpression) Expression()    {}
func (e *BoolExpression) String() string { return strconv.FormatBool(e.Value) }

// StringExpression is a string literal
// There is no null terminator: "hello" is exactly 5 bytes.
type StringExpression struct {
	Meta
	Value string
}

func (e *StringExpression) Expression()    {}
func (e *StringExpression) String() string { return strconv.Quote(e.Value) }

// WordExpression is an identifier used as a value.
type WordExpression struct {
	Meta
	Name string
}

func (e *WordExpression) Expression()    {}
func (e *WordExpression) String() string { return e.Name }

// ArrayExpression is an array literal "[e1, e2, ...]".
type ArrayExpression struct {
	Meta
	Elements []Expression
}

func (e *ArrayExpression) Expression() {}

func (e *ArrayExpression) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, el := range e.Elements {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(el.String())
	}
	sb.WriteString("]")
	return sb.String()
}

// FunctionCallExpression is a call. It implements both Expression and
// Statement, so it can be used as a value and as a raw call in a body.
type FunctionCallExpression struct {
	Meta
	Name      string
	Arguments []Expression
}

func (e *FunctionCallExpression) Expression() {}
func (e *FunctionCallExpression) Statement()  {}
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

// BinaryExpression is a binary operation (e.g. "a + b", "x < y").
type BinaryExpression struct {
	Meta
	Operator string
	Left     Expression
	Right    Expression
}

func (e *BinaryExpression) Expression() {}
func (e *BinaryExpression) String() string {
	return fmt.Sprintf("%v %s %v", e.Left, e.Operator, e.Right)
}

// UnaryExpression is a prefix unary operation (e.g. "-x", "!b", "~n").
type UnaryExpression struct {
	Meta
	Operator string
	Operand  Expression
}

func (e *UnaryExpression) Expression() {}
func (e *UnaryExpression) String() string {
	return fmt.Sprintf("(%s%v)", e.Operator, e.Operand)
}
