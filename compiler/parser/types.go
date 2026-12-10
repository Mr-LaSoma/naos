package parser

import (
	"math"
	"math/big"
	"strings"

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

	is_const := node.ChildByFieldName("is_const") != nil

	innerType := p.parseGenericType(inner)
	if innerType == nil {
		return nil
	}

	return &ast.PointerType{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Inner: innerType,
		Const: is_const,
	}
}

// parseArrayPtrType parses "[*]T". T is any type.
func (p *Parser) parseArrayPtrType(node *ts.Node) ast.Node {
	elemNode := node.ChildByFieldName("element")
	if elemNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "array pointer type without element type")
		return nil
	}

	is_const := node.ChildByFieldName("is_const") != nil

	elem := p.parseGenericType(elemNode)
	if elem == nil {
		return nil
	}

	return &ast.ArrayPtrType{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Elem:  elem,
		Const: is_const,
	}
}

// parseArrayType parses "[N]T". N is an integer literal, T is any type.
// The size must fit in int; negative sizes are impossible in the
// grammar (integer_literal has no sign), but we still check for safety.
func (p *Parser) parseArrayType(node *ts.Node) ast.Node {
	sizeNode := node.ChildByFieldName("size")
	if sizeNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "array type without size")
		return nil
	}

	sizeStr := strings.ReplaceAll(sizeNode.Utf8Text(p.ctx.Src.Bytes()), "_", "")
	v, ok := new(big.Int).SetString(sizeStr, 0)
	if !ok {
		p.ctx.Errorf(diag.KindSyntax, sizeNode, "invalid array size %q", sizeStr)
		return nil
	}
	if !v.IsInt64() || v.Int64() > int64(math.MaxInt) {
		p.ctx.Errorf(diag.KindSemantic, sizeNode, "array size %q is too large", sizeStr)
		return nil
	}
	size := int(v.Int64())
	if size < 0 {
		p.ctx.Errorf(diag.KindSemantic, sizeNode, "array size cannot be negative")
		return nil
	}

	elemNode := node.ChildByFieldName("element")
	if elemNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "array type without element type")
		return nil
	}
	elem := p.parseGenericType(elemNode)
	if elem == nil {
		return nil
	}

	return &ast.ArrayType{
		Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Len:  size,
		Elem: elem,
	}
}

// parseFunctionType parses "fn(T1, T2) -> R". The parameter list is a
// function_type_parameter_list node; the return type is field
// return_type.
//
// Comments in the parameter list are extras: they are skipped.
func (p *Parser) parseFunctionType(node *ts.Node) ast.Node {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "function type without parameter list")
		return nil
	}

	params := make([]ast.Type, 0, paramsNode.NamedChildCount())
	for _, child := range nonCommentNamedChildren(paramsNode) {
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
