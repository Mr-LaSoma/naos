package ast

import "github.com/Mr-LaSoma/naos-scuola/diag"

// Meta is embedded in every AST node. It carries the source span and
// provides the Span method required by Node, so that each node only
// has to declare its own fields and its own String.
type Meta struct {
	Span_ diag.Span
}

func (m Meta) Span() diag.Span { return m.Span_ }

// Node is the common interface for every type of AST Node.
type Node interface {
	Span() diag.Span
	String() string
}

// Declaration is the interface for every node usable as a top level
// declaration.
type Declaration interface {
	Node
	Declaration()
}

// Type is the interface for every node used as a type.
type Type interface {
	Node
	Type()
}

// Expression is the interface for every node usable as a value.
type Expression interface {
	Node
	Expression()
}

// Statement is the interface for every node usable as a line inside a
// BodyBlock.
type Statement interface {
	Node
	Statement()
}
