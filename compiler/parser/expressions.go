package parser

import (
	"math/big"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericExpression is the dispatcher for expressions.
func (p *Parser) parseGenericExpression(node *ts.Node) ast.Expression {
	return dispatch[ast.Expression](p, exprParsers, node, "expression")
}

func (p *Parser) parseIntegerLiteral(node *ts.Node) ast.Node {
	str := node.Utf8Text(p.ctx.Src.Bytes())
	rawDigits := strings.ReplaceAll(str, "_", "")

	n := new(big.Int)
	if _, ok := n.SetString(rawDigits, 0); !ok {
		p.ctx.Errorf(diag.KindSyntax, node, "invalid integer literal %q", str)
		return nil
	}

	return &ast.IntegerExpression{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Value: n.String(),
	}
}

func (p *Parser) parseFloatLiteral(node *ts.Node) ast.Node {
	str := node.Utf8Text(p.ctx.Src.Bytes())
	rawDigits := strings.ReplaceAll(str, "_", "")

	if rawDigits == "" {
		p.ctx.Errorf(diag.KindSyntax, node, "invalid float literal %q", str)
		return nil
	}

	return &ast.FloatExpression{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Value: rawDigits,
	}
}

func (p *Parser) parseBoolLiteral(node *ts.Node) ast.Node {
	str := node.Utf8Text(p.ctx.Src.Bytes())
	switch str {
	case "true":
		return &ast.BoolExpression{Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)}, Value: true}
	case "false":
		return &ast.BoolExpression{Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)}, Value: false}
	}
	p.ctx.Errorf(diag.KindSyntax, node, "invalid bool literal %q", str)
	return nil
}

// parseStringLiteral parses a string literal and stores its decoded
// content (escapes resolved) on the AST node. The type of the node
// is decided by the typechecker ([len(bytes)]u8).
func (p *Parser) parseStringLiteral(node *ts.Node) ast.Node {
	raw := node.Utf8Text(p.ctx.Src.Bytes())
	return &ast.StringExpression{
		Meta:  ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Value: unquote(raw),
	}
}

func (p *Parser) parseWordExpression(node *ts.Node) ast.Node {
	return &ast.WordExpression{
		Meta: ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name: node.Utf8Text(p.ctx.Src.Bytes()),
	}
}

func (p *Parser) parseParenthesizedExpression(node *ts.Node) ast.Node {
	inner := node.ChildByFieldName("inner")
	if inner == nil {
		p.ctx.Errorf(diag.KindInternal, node, "parenthesized expression without inner expression")
		return nil
	}
	return p.parseGenericExpression(inner)
}

// parseArrayExpression parses an array literal "[e1, e2, ...]".
// The element type and length are checked by the typechecker; here we
// only build the list of elements.
func (p *Parser) parseArrayExpression(node *ts.Node) ast.Node {
	elements := []ast.Expression{}
	for _, elemNode := range nonCommentNamedChildren(node) {
		e := p.parseGenericExpression(elemNode)
		if e == nil {
			return nil
		}
		elements = append(elements, e)
	}
	return &ast.ArrayExpression{
		Meta:     ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Elements: elements,
	}
}

// parseFunctionCallArguments parses a "function_call_argument_list".
//
// Comments are extras and are skipped. If a comma-separated list
// contains only comments, the result is an empty argument list.
func (p *Parser) parseFunctionCallArguments(node *ts.Node) []ast.Expression {
	arguments := []ast.Expression{}
	for _, expressionNode := range nonCommentNamedChildren(node) {
		expression := p.parseGenericExpression(expressionNode)
		if expression == nil {
			return nil
		}
		arguments = append(arguments, expression)
	}
	return arguments
}

func (p *Parser) parseFunctionCallExpression(node *ts.Node) ast.Node {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected function name")
		return nil
	}

	argumentsNode := node.ChildByFieldName("arguments")
	if argumentsNode == nil {
		p.ctx.Errorf(diag.KindSyntax, node, "%s", "expected '()' after function call name")
		return nil
	}

	arguments := p.parseFunctionCallArguments(argumentsNode)
	if arguments == nil {
		return nil
	}

	return &ast.FunctionCallExpression{
		Meta:      ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Name:      nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Arguments: arguments,
	}
}

func (p *Parser) parseBinaryExpression(node *ts.Node) ast.Node {
	leftNode := node.ChildByFieldName("left")
	if leftNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "binary expression without left operand")
		return nil
	}

	operatorNode := node.ChildByFieldName("operator")
	if operatorNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "binary expression without operator")
		return nil
	}

	rightNode := node.ChildByFieldName("right")
	if rightNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "binary expression without right operand")
		return nil
	}

	left := p.parseGenericExpression(leftNode)
	if left == nil {
		return nil
	}

	right := p.parseGenericExpression(rightNode)
	if right == nil {
		return nil
	}

	return &ast.BinaryExpression{
		Meta:     ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Operator: operatorNode.Utf8Text(p.ctx.Src.Bytes()),
		Left:     left,
		Right:    right,
	}
}

func (p *Parser) parseUnaryExpression(node *ts.Node) ast.Node {
	operatorNode := node.ChildByFieldName("operator")
	if operatorNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "unary expression without operator")
		return nil
	}

	operandNode := node.ChildByFieldName("operand")
	if operandNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "unary expression without operand")
		return nil
	}

	operand := p.parseGenericExpression(operandNode)
	if operand == nil {
		return nil
	}

	return &ast.UnaryExpression{
		Meta:     ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Operator: operatorNode.Utf8Text(p.ctx.Src.Bytes()),
		Operand:  operand,
	}
}
