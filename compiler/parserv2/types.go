package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/astv2"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// +-------+
// | Types |
// +-------+

// parseType parses a given tree-sitter [go-tree-sitter.Node]
// and returns the corrisponding [astv2.Type].
//
// NOTE: if any errors are encountered this method returns nil
func (p *Parser) parseType(node *ts.Node) astv2.Type {
	if node == nil {
		return &astv2.InferredType{Span_: diag.SpanFromNode(p.cdecl, p.ctx.Src)}
	}

	t := dispatch[astv2.Type](p, node)
	if t == nil {
		return nil
	}
	return t
}
