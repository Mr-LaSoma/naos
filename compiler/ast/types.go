package ast

import "github.com/Mr-LaSoma/naos-scuola/diag"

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
