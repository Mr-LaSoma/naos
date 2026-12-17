package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/astv2"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// +-------------+
// | Expressions |
// +-------------+

// parseExpression parses a given tree-sitter [go-tree-sitter.Node]
// and returns the corrisponding [astv2.Expression].
//
// NOTE: if any errors are encountered this method returns nil
func (p *Parser) parseExpression(node *ts.Node) astv2.Expression {
	if node == nil {
		return &astv2.ZeroValueExpression{Span_: diag.SpanFromNode(p.cdecl, p.ctx.Src)}
	}

	e := dispatch[astv2.Expression](p, node)
	if e == nil {
		return nil
	}
	return e
}
