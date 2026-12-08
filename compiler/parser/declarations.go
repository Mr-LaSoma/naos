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
		d := p.parseFunctionDeclaration(node)
		if d == nil {
			return nil
		}
		return d

	case TypeDeclaration:
		d := p.parseTypeDeclaration(node)
		if d == nil {
			return nil
		}
		return d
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

// parseFunctionParameters parses a list of function parameters ("function_declaration_param_list")
//
// NOTE: if an error accures it will return a nil slice, but if there are 0 parameters it will
// return a slice with len 0
func (p *Parser) parseFunctionParameters(node *ts.Node) []*ast.FunctionParameter {
	params := []*ast.FunctionParameter{}

	for i := uint(0); i < node.NamedChildCount(); i++ {
		paramNode := node.NamedChild(i)
		if paramNode == nil {
			p.ctx.Errorf(
				diag.KindInternal, node,
				"unexpected null parameter %d", i,
			)
			return nil
		}

		paramNameNode := paramNode.ChildByFieldName("name")
		if paramNameNode == nil {
			p.ctx.Errorf(
				diag.KindSyntax, node,
				"expected parameter name of %d parameter", i,
			)
			return nil
		}

		paramTypeNode := paramNode.ChildByFieldName("type")
		if paramTypeNode == nil {
			p.ctx.Errorf(
				diag.KindSyntax, node,
				"expected parameter type of %d parameter", i,
			)
			return nil
		}

		paramType := p.parseGenericType(paramTypeNode)
		if paramType == nil {
			return nil
		}

		isConst := paramNode.ChildByFieldName("is_const") != nil

		params = append(params, &ast.FunctionParameter{
			Name:    paramNameNode.Utf8Text(p.ctx.Src.Bytes()),
			Type:    paramType,
			IsConst: isConst,
			Span_:   diag.SpanFromNode(paramNode, p.ctx.Src),
		})
	}
	return params
}

// parseFunctionDeclaration parses a function declaration ("function_declaration")
// using parseFunctionParameters to parse parameters
//
// NOTE: if the method finds any kind of error it will return a nil pointer.
func (p *Parser) parseFunctionDeclaration(node *ts.Node) *ast.FunctionDeclaration {
	annotationsNode := node.ChildByFieldName("annotations")

	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected function name after 'fn'",
		)
		return nil
	}

	parametersNode := node.ChildByFieldName("parameters")
	if parametersNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected parameter list in function declaration",
		)
		return nil
	}

	params := p.parseFunctionParameters(parametersNode)
	if params == nil {
		return nil
	}

	returnTypeNode := node.ChildByFieldName("type")
	if returnTypeNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected function return type after '->'",
		)
		return nil
	}

	returnType := p.parseGenericType(returnTypeNode)
	if returnType == nil {
		return nil
	}

	var bodyBlock *ast.BodyBlock = nil
	bodyNode := node.ChildByFieldName("body")
	if bodyNode != nil {
		bodyBlock = p.parseBodyBlock(bodyNode)
		if bodyBlock == nil {
			return nil
		}
	}

	var annotations []*ast.Annotation
	if annotationsNode != nil {
		annotations = p.parseAnnotations(annotationsNode)
	}

	return &ast.FunctionDeclaration{
		Name:        nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Parameters:  params,
		ReturnType:  returnType,
		Body:        bodyBlock,
		Annotations: annotations,
		Span_:       diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseTypeDeclaration parses a type declaration ("type_declaration").
//
// The grammar is: type NAME (= | ::) TYPE ;
// The operator is an anonymous child, so it is found by scanning the
// children for the first one that is not named and is not the name.
func (p *Parser) parseTypeDeclaration(node *ts.Node) *ast.TypeDeclaration {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"expected type name after 'type'",
		)
		return nil
	}

	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"expected a type after the type declaration operator",
		)
		return nil
	}

	declType := p.parseGenericType(typeNode)
	if declType == nil {
		return nil
	}

	// find the operator: the anonymous child that is "<-" or "<="
	// (the other anonymous children are the "type" keyword and ";")
	alias := false
	for i := uint(0); i < node.ChildCount(); i++ {
		child := node.Child(i)
		if child == nil || child.IsNamed() {
			continue
		}
		switch string(child.Utf8Text(p.ctx.Src.Bytes())) {
		case "<-":
			alias = true
		case "<=":
			alias = false
		}
	}

	return &ast.TypeDeclaration{
		Name:  nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Type:  declType,
		Alias: alias,
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseAnnotations extracts every "annotation" child of a
// annotations_list node.
func (p *Parser) parseAnnotations(node *ts.Node) []*ast.Annotation {
	var out []*ast.Annotation
	for i := uint(0); i < node.NamedChildCount(); i++ {
		annotationNode := node.NamedChild(i)
		if annotationNode == nil {
			continue
		}

		ann := p.parseAnnotation(annotationNode)
		if ann != nil {
			out = append(out, ann)
		}
	}

	return out
}

// parseAnnotation parses an "annotation" tree-sitter node.
func (p *Parser) parseAnnotation(node *ts.Node) *ast.Annotation {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "annotation without name")
		return nil
	}

	ann := &ast.Annotation{
		Name:  nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Args:  map[string]string{},
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}

	argumentListNode := node.ChildByFieldName("argument_list")
	if argumentListNode == nil {
		return ann
	}

	for i := uint(0); i < argumentListNode.NamedChildCount(); i++ {
		child := argumentListNode.NamedChild(i)
		if child == nil {
			continue
		}

		keyNode := child.ChildByFieldName("name")
		valNode := child.ChildByFieldName("value")
		if keyNode == nil || valNode == nil {
			p.ctx.Errorf(diag.KindSyntax, child, "malformed annotation argument")
			continue
		}

		key := keyNode.Utf8Text(p.ctx.Src.Bytes())
		val := unquote(valNode.Utf8Text(p.ctx.Src.Bytes()))
		if _, dup := ann.Args[key]; dup {
			p.ctx.Errorf(diag.KindSyntax, child, "duplicate argument %q in @%s", key, ann.Name)
			continue
		}

		ann.Args[key] = val
	}

	return ann
}
