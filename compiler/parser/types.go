package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericType is the dispatcher for the type parser methods.
//
// NOTE: if a non type node is passed in, it returns a nil interface while adding
// an error to the parser context
func (p *Parser) parseGenericType(node *ts.Node) ast.Type {
	switch stringToKind(node.Kind()) {
	case BuiltinType:
		return &ast.BuiltinType{
			Name:  node.Utf8Text(p.ctx.Src.Bytes()),
			Span_: diag.SpanFromNode(node, p.ctx.Src),
		}

	case PointerType:
		inner := node.ChildByFieldName("type")
		if inner == nil {
			p.ctx.Errorf(
				diag.KindInternal, node,
				"pointer type without an inner type",
			)
			return nil
		}

		innerType := p.parseGenericType(inner)
		if innerType == nil {
			return nil
		}

		return &ast.PointerType{
			Inner: innerType,
			Span_: diag.SpanFromNode(node, p.ctx.Src),
		}

	case Identifier:
		return &ast.WordType{
			Name:  node.Utf8Text(p.ctx.Src.Bytes()),
			Span_: diag.SpanFromNode(node, p.ctx.Src),
		}

	case FunctionType:
		t := p.parseFunctionType(node)
		if t == nil {
			return nil
		}
		return t
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected type %q", node.Kind(),
	)
	return nil
}

// parseFunctionType parses "fn(T1, T2) -> R". The result is always the
// LAST named child of the node (grammar guarantee), and parameters are
// every other named child.
func (p *Parser) parseFunctionType(node *ts.Node) *ast.FunctionType {
	n := node.NamedChildCount()
	if n == 0 {
		p.ctx.Errorf(diag.KindInternal, node, "function type without result type")
		return nil
	}

	params := make([]ast.Type, 0, n-1)
	for i := uint(0); i < n-1; i++ {
		child := node.NamedChild(i)
		if child == nil {
			p.ctx.Errorf(diag.KindInternal, node, "unexpected nil parameter %d", i)
			return nil
		}
		pt := p.parseGenericType(child)
		if pt == nil {
			return nil
		}
		params = append(params, pt)
	}

	resultNode := node.NamedChild(n - 1)
	if resultNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "unexpected nil result type")
		return nil
	}
	result := p.parseGenericType(resultNode)
	if result == nil {
		return nil
	}

	return &ast.FunctionType{
		Params: params,
		Result: result,
		Span_:  diag.SpanFromNode(node, p.ctx.Src),
	}
}
