package ast

import "github.com/Mr-LaSoma/naos-scuola/diag"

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
