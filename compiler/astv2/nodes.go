package astv2

import (
	"reflect"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

var (
	DeclarationType = reflect.TypeFor[Declaration]()
	StatementType   = reflect.TypeFor[Declaration]()
	ExpressionType  = reflect.TypeFor[Declaration]()
	TypeType        = reflect.TypeFor[Declaration]()
)

// +------+
// | Node |
// +------+

// Node is the common interface for every type
// of the translated AST nodes.
type Node interface {
	Span() diag.Span
	String() string
	TSName() string
}

// EmbeddedNode is the embedded struct of every AST [Node].
// It carries the [diag.Source] [diag.Span] and implements the [Node] interface
// [Node.Span] method.
type EmbeddedNode struct {
	Span_ diag.Span
}

// Span is the common implementation of the [EmbeddedNode] for
// every other [Node] inside the AST tree.
func (n EmbeddedNode) Span() diag.Span { return n.Span_ }

// File is the AST Root [Node] and contains all the code
// [Declaration]s.
type File struct {
	EmbeddedNode
	Path         string
	Declarations []Declaration
}

func (f *File) String() string {
	var sb strings.Builder
	for i, d := range f.Declarations {
		if i != 0 {
			sb.WriteRune('\n')
		}
		sb.WriteString(d.String())
	}
	return sb.String()
}

// +----------+
// | SubNodes |
// +----------+

// Declaration is the interface for every [Node] that in the language
// can be used as a top level code part.
type Declaration interface {
	Node
	Declaration()
}

// Expression is the interface for every [Node] that can be used
// as a value inside the language.
type Expression interface {
	Node
	Expression()
}

// Statement is the interface for every [Node] that can be used as
// a line inside a [BlockStatement] of the language.
type Statement interface {
	Node
	Statement()
}

// Type is the interface for every [Node] that can be used as
// a type notation inside the language.
type Type interface {
	Node
	Type()
}
