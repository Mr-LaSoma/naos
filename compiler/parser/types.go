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
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected type %q", node.Kind(),
	)
	return nil
}
