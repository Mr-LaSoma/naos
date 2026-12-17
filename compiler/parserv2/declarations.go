package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/astv2"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// +--------------+
// | Declarations |
// +--------------+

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

// +-----------+
// | Variables |
// +-----------+

// parseCommonVariableDeclaration is the common method to parse a variable declaration.
// If isVar passed is true this will return a parsed AST [astv2.VarDeclaration], if not this
// will return a parsed AST [astv2.ConstDeclaration].
//
// NOTE: if an error is found, this will return nil.
func (p *Parser) parseCommonVariableDeclaration(node *ts.Node, isVar bool) astv2.Node {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindInternal, node,
			"%s", "variable declaration without name")
		return nil
	}

	typeNode := node.ChildByFieldName("type")
	valueNode := node.ChildByFieldName("value")

	// the compiler can't infer both of them...
	if typeNode == nil && valueNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node,
			"%s", "expected either type or value inside variable declaration")
		return nil
	}

	type_ := p.parseType(typeNode)
	if type_ == nil {
		return nil
	}

	value := p.parseExpression(valueNode)
	if value == nil {
		return nil
	}

	if isVar {
		return &astv2.VarDeclaration{
			Name:  nameNode.Utf8Text(p.ctx.Src.Bytes()),
			Type:  type_,
			Value: value,
			Span_: diag.SpanFromNode(node, p.ctx.Src),
		}
	}

	return &astv2.ConstDeclaration{
		Name:  nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Type:  type_,
		Value: value,
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseVarDeclaration parses a tree-sitter 'declaration_variable'
// into an AST [astv2.VarDeclaration]
//
// NOTE: this uses the common variable declaration method
// [Parser.parseCommonVariableDeclaration].
func (p *Parser) parseVarDeclaration(node *ts.Node) astv2.Node {
	decl := p.parseCommonVariableDeclaration(node, true)
	if decl == nil {
		return nil
	}
	return decl
}

// parseVarDeclaration parses a tree-sitter 'declaration_constant'
// into an AST [astv2.ConstDeclaration]
//
// NOTE: this uses the common variable declaration method
// [Parser.parseCommonVariableDeclaration].
func (p *Parser) parseConstDeclaration(node *ts.Node) astv2.Node {
	decl := p.parseCommonVariableDeclaration(node, false)
	if decl == nil {
		return nil
	}
	return decl
}
