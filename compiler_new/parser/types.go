package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericType is the dispatcher for types.
func (p *Parser) parseGenericType(node *ts.Node) ast.Type {
	return dispatch[ast.Type](p, typeParsers, node, "type")
}

func (p *Parser) parseBuiltinType(node *ts.Node) ast.Node {
	return &ast.BuiltinType{
		Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name: node.Utf8Text(p.ctx.Src.Bytes()),
	}
}

func (p *Parser) parseWordType(node *ts.Node) ast.Node {
	return &ast.WordType{
		Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name: node.Utf8Text(p.ctx.Src.Bytes()),
	}
}

func (p *Parser) parsePointerType(node *ts.Node) ast.Node {
	inner := node.ChildByFieldName("inner")
	if inner == nil {
		p.ctx.Errorf(diag.KindInternal, node, "pointer type without an inner type")
		return nil
	}

	innerType := p.parseGenericType(inner)
	if innerType == nil {
		return nil
	}

	return &ast.PointerType{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Inner: innerType,
	}
}

// parseFunctionType parses "fn(T1, T2) -> R". The parameter list is a
// function_type_parameter_list node; the return type is field return_type.
func (p *Parser) parseFunctionType(node *ts.Node) ast.Node {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "function type without parameter list")
		return nil
	}

	params := make([]ast.Type, 0, paramsNode.NamedChildCount())
	for i := uint(0); i < paramsNode.NamedChildCount(); i++ {
		child := paramsNode.NamedChild(i)
		if child == nil {
			p.ctx.Errorf(diag.KindInternal, paramsNode, "unexpected nil parameter %d", i)
			return nil
		}
		pt := p.parseGenericType(child)
		if pt == nil {
			return nil
		}
		params = append(params, pt)
	}

	resultNode := node.ChildByFieldName("return_type")
	if resultNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "function type without return type")
		return nil
	}
	result := p.parseGenericType(resultNode)
	if result == nil {
		return nil
	}

	return &ast.FunctionType{
		Meta:   ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Params: params,
		Result: result,
	}
}
