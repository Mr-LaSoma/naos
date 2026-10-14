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
		d := p.parseVariableDeclaration(node)

		// to ensure that the interface is confrontable
		// with nil (go wonky stuff)
		if d == nil {
			return nil
		}
		return d

	case ConstDeclaration:
		d := p.parseConstDeclaration(node)
		if d == nil {
			return nil
		}
		return d

	case FunctionDeclaration:
		panic("(top level declaration): function declaration not yet implemented")
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected top level declaration %q", node.Kind(),
	)
	return nil
}

// parseGenericVariableDeclaration parses any type of variable declaration (both variable and constant).
// The grammar parsed is defined as _generic_variable_declaration.
//
// NOTE: if either the name or both the type and value are nil the method
// will add an error to the parser context and returns invalid data (check with the ok return)
func (p *Parser) parseGenericVariableDeclaration(node *ts.Node) (n string, t ast.Type, e ast.Expression, ok bool) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"expected name in variable declaration",
		)

		return "", nil, nil, false
	}

	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		t = p.parseGenericType(typeNode)
		if t == nil {
			return "", nil, nil, false
		}

	} else {
		t = &ast.InferredType{Span_: diag.SpanFromNode(node, p.ctx.Src)}
	}

	valueNode := node.ChildByFieldName("value")
	if valueNode != nil {
		e = p.parseGenericExpression(valueNode)
		if e == nil {
			return "", nil, nil, false
		}
	} else {
		e = &ast.ZeroValueExpression{Span_: diag.SpanFromNode(node, p.ctx.Src)}
	}

	if typeNode == nil && valueNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"expected type or value in variable declaration",
		)
		return "", nil, nil, false
	}

	return nameNode.Utf8Text(p.ctx.Src.Bytes()), t, e, true
}

// parseVariableDeclaration parses a variable declaration ("var_declaration")
// calling the parseGenericVariableDeclaration method.
//
// NOTE: if parseGenericVariableDeclaration returns an invalid result, this method
// will return a nil pointer.
func (p *Parser) parseVariableDeclaration(node *ts.Node) *ast.VarDeclaration {
	n, t, e, ok := p.parseGenericVariableDeclaration(node)
	if !ok {
		return nil
	}

	return &ast.VarDeclaration{
		Name: n, Type: t, Value: e,
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseConstDeclaration parses a const declaration ("const_declaration")
// calling the parseGenericVariableDeclaration method.
//
// NOTE: if parseGenericVariableDeclaration returns an invalid result, this method
// will return a nil pointer.
func (p *Parser) parseConstDeclaration(node *ts.Node) *ast.ConstDeclaration {
	n, t, e, ok := p.parseGenericVariableDeclaration(node)
	if !ok {
		return nil
	}

	return &ast.ConstDeclaration{
		Name: n, Type: t, Value: e,
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}
