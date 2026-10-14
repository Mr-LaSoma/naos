package ast

import (
	"strconv"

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
