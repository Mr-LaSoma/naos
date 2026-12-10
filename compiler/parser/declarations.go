package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericVariableDeclaration parses the shared shape of a var and a
// const declaration (_generic_variable_declaration).
func (p *Parser) parseGenericVariableDeclaration(node *ts.Node) (name string, t ast.Type, e ast.Expression, ok bool) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "expected name in variable declaration")
		return "", nil, nil, false
	}

	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		t = p.parseGenericType(typeNode)
		if t == nil {
			return "", nil, nil, false
		}
	} else {
		t = &ast.InferredType{Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)}}
	}

	valueNode := node.ChildByFieldName("value")
	if valueNode != nil {
		e = p.parseGenericExpression(valueNode)
		if e == nil {
			return "", nil, nil, false
		}
	} else {
		e = &ast.ZeroValueExpression{Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)}}
	}

	if typeNode == nil && valueNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "expected type or value in variable declaration")
		return "", nil, nil, false
	}

	return nameNode.Utf8Text(p.ctx.Src.Bytes()), t, e, true
}

// parseVariableDeclaration parses a "var_declaration".
func (p *Parser) parseVariableDeclaration(node *ts.Node) ast.Node {
	name, t, e, ok := p.parseGenericVariableDeclaration(node)
	if !ok {
		return nil
	}
	return &ast.VarDeclaration{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name:  name,
		Type:  t,
		Value: e,
	}
}

// parseConstDeclaration parses a "const_declaration".
func (p *Parser) parseConstDeclaration(node *ts.Node) ast.Node {
	name, t, e, ok := p.parseGenericVariableDeclaration(node)
	if !ok {
		return nil
	}
	return &ast.ConstDeclaration{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name:  name,
		Type:  t,
		Value: e,
	}
}

// parseFunctionParameters parses a "function_declaration_param_list".
//
// Comments (extras) are skipped, so a comma-separated list interspersed
// with comments yields the correct parameter count.
func (p *Parser) parseFunctionParameters(node *ts.Node) []*ast.FunctionParameter {
	params := []*ast.FunctionParameter{}

	for i, paramNode := range nonCommentNamedChildren(node) {
		paramNameNode := paramNode.ChildByFieldName("name")
		if paramNameNode == nil {
			p.ctx.Errorf(diag.KindSyntax, node, "expected parameter name of %d parameter", i)
			return nil
		}

		paramTypeNode := paramNode.ChildByFieldName("type")
		if paramTypeNode == nil {
			p.ctx.Errorf(diag.KindSyntax, node, "expected parameter type of %d parameter", i)
			return nil
		}

		paramType := p.parseGenericType(paramTypeNode)
		if paramType == nil {
			return nil
		}

		isConst := paramNode.ChildByFieldName("is_const") != nil

		params = append(params, &ast.FunctionParameter{
			Meta:    ast.Meta{Span_: diag.SpanFromNode(paramNode, p.ctx.Src)},
			Name:    paramNameNode.Utf8Text(p.ctx.Src.Bytes()),
			Type:    paramType,
			IsConst: isConst,
		})
	}
	return params
}

// parseFunctionDeclaration parses a "function_declaration".
func (p *Parser) parseFunctionDeclaration(node *ts.Node) ast.Node {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected function name after 'fn'")
		return nil
	}

	parametersNode := node.ChildByFieldName("parameters")
	if parametersNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected parameter list in function declaration")
		return nil
	}

	params := p.parseFunctionParameters(parametersNode)
	if params == nil {
		return nil
	}

	returnTypeNode := node.ChildByFieldName("return_type")
	if returnTypeNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected function return type after '->'")
		return nil
	}

	returnType := p.parseGenericType(returnTypeNode)
	if returnType == nil {
		return nil
	}

	bodyNode := node.ChildByFieldName("body")
	if bodyNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected function body")
		return nil
	}
	bodyBlock := p.parseBodyBlock(bodyNode)
	if bodyBlock == nil {
		return nil
	}

	return &ast.FunctionDeclaration{
		Meta:       ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name:       nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Parameters: params,
		ReturnType: returnType,
		Body:       bodyBlock,
	}
}

// parseTypeDeclaration parses a "type_declaration".
//
// The operator is exposed as the 'op' field. '<-' is an alias (A is
// another name for T), '<=' is a new type (B is a distinct type built
// on T).
func (p *Parser) parseTypeDeclaration(node *ts.Node) ast.Node {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "expected type name after 'type'")
		return nil
	}

	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "expected a type after the type declaration operator")
		return nil
	}

	declType := p.parseGenericType(typeNode)
	if declType == nil {
		return nil
	}

	alias := false
	if opNode := node.ChildByFieldName("op"); opNode != nil {
		alias = string(opNode.Utf8Text(p.ctx.Src.Bytes())) == "<-"
	} else {
		// Fallback: scan anonymous children (works even if the Go
		// binding does not expose the 'op' field on tokens).
		for _, child := range nonCommentChildren(node) {
			if child.IsNamed() {
				continue
			}
			switch string(child.Utf8Text(p.ctx.Src.Bytes())) {
			case "<-":
				alias = true
			case "<=":
				alias = false
			}
		}
	}

	return &ast.TypeDeclaration{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name:  nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Type:  declType,
		Alias: alias,
	}
}
