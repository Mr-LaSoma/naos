package ast

import "github.com/Mr-LaSoma/naos-scuola/diag"

// Node is the common interface for every type of AST Node.
// Every node knows where it came from, so diagnostics can point
// to exact spot.
type Node interface {
	Span() diag.Span
	String() string
}

// Declaration is the interface for every node that is usable
// as a top level declaration
type Declaration interface {
	Node
	Declaration()
}

// Type is the interface for every node that is used as a
// type, this contains user defined types and builtins
type Type interface {
	Node
	Type()
}

// Expression is the interface for every node that can be used
// as a value of something else.
type Expression interface {
	Node
	Expression()
}

// Statement is the interface for every node that can be used
// as a line inside a BodyBlock
type Statement interface {
	Node
	Statement()
}
