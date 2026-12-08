package ast

import (
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// InferredType is used when a variable or a constant declaration
// are declared without a specific type ":=", this will discover
// the type of the expression later in the compilation chain
type InferredType struct {
	Span_ diag.Span
}

// implementation

func (t *InferredType) Span() diag.Span { return t.Span_ }
func (t *InferredType) Type()           {}
func (t *InferredType) String() string  { return "@inferred" }

// WordType is used on every type that are just an identifier.
//
// NOTE: builtins are not stored as WordType but as BuiltinType
type WordType struct {
	Name  string
	Span_ diag.Span
}

// implementation

func (t *WordType) Span() diag.Span { return t.Span_ }
func (t *WordType) Type()           {}
func (t *WordType) String() string  { return t.Name }

// BuiltinType is used on predefined builtin types (marked as a "builtin_type"
// node in the Naos grammar).
// This AST node is needed to do some procedures
// inside the typechecking compilation step
type BuiltinType struct {
	Name  string
	Span_ diag.Span
}

// implementation

func (t *BuiltinType) Span() diag.Span { return t.Span_ }
func (t *BuiltinType) Type()           {}
func (t *BuiltinType) String() string  { return "@builtin(" + t.Name + ")" }

// PointerType is used on pointer types, written as "*T" in the source.
// The inner type can be any type (builtin, user defined, or another
// pointer, so "**i32" is legal).
type PointerType struct {
	Inner Type
	Span_ diag.Span
}

// implementation

func (t *PointerType) Span() diag.Span { return t.Span_ }
func (t *PointerType) Type()           {}
func (t *PointerType) String() string  { return "*" + t.Inner.String() }

// FunctionType is a first-class function type: "fn(T1, T2) -> R".
// A value of this type is a pointer to a function, so no "*" is
// written; the pointer-ness is inherent.
type FunctionType struct {
	Params []Type
	Result Type
	Span_  diag.Span
}

func (t *FunctionType) Span() diag.Span { return t.Span_ }
func (t *FunctionType) Type()           {}

func (t *FunctionType) String() string {
	var sb strings.Builder
	sb.WriteString("fn(")
	for i, p := range t.Params {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}
	sb.WriteString(") -> ")
	sb.WriteString(t.Result.String())
	return sb.String()
}
