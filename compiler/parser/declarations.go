package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseTopLevelDeclaration is the dispatcher of the parser methods for the
// rules inside the _top_level_declaration of the Naos grammar.
//
// NOTE: if a non top level declaration is passed inside the method,
// the result will be a nil ast.Declaration
func (p *Parser) parseTopLevelDeclaration(node *ts.Node) ast.Declaration {
	switch stringToKind(node.Kind()) {
	case VarDeclaration:
		panic("not yet implemented")
	case ConstDeclaration:
		panic("not yet implemented")
	case FunctionDeclaration:
		panic("not yet implemented")
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected top level declaration %q", node.Kind(),
	)
	return nil
}

func (p *Parser) parseVariableDeclaration(node *ts.Node)
