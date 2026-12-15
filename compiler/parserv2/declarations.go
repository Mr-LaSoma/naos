package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/astv2"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseDeclaration parses a given tree-sitter [go-tree-sitter.Node]
// and returns the corrisponding [astv2.Declaration].
//
// NOTE: if any errors are encountered this method returns nil
func (p *Parser) parseDeclaration(node *ts.Node) astv2.Declaration {
	d := dispatch[astv2.Declaration](p, node)
	if d == nil {
		return nil
	}
	return d
}
