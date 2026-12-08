package parser

import (
	"math/big"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericExpression is the dispatcher for the expressions parser methods.
//
// NOTE: if a non expression node is passed in, it returns a nil interface while adding
// an error to the parser context
func (p *Parser) parseGenericExpression(node *ts.Node) ast.Expression {
	switch stringToKind(node.Kind()) {
	case IntegerLiteral:
		l := p.parseIntegerLiteral(node)
		if l == nil {
			return nil
		}
		return l

	case FloatLiteral:
		l := p.parseFloatLiteral(node)
		if l == nil {
			return nil
		}
		return l

	case BoolLiteral:
		l := p.parseBoolLiteral(node)
		if l == nil {
			return nil
		}
		return l

	case Identifier:
		return &ast.WordExpression{
			Name:  node.Utf8Text(p.ctx.Src.Bytes()),
			Span_: diag.SpanFromNode(node, p.ctx.Src),
		}

	case FunctionCallExpression:
		e := p.parseFunctionCallExpression(node)
		if e == nil {
			return nil
		}
		return e

	case BinaryExpression:
		e := p.parseBinaryExpression(node)
		if e == nil {
			return nil
		}
		return e

	case ParenthesizedExpression:
		inner := node.ChildByFieldName("inner")
		if inner == nil {
			p.ctx.Errorf(diag.KindInternal, node, "parenthesized expression without inner expression")
			return nil
		}

		return p.parseGenericExpression(inner)

	case UnaryExpression:
		e := p.parseUnaryExpression(node)
		if e == nil {
			return nil
		}
		return e
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected expression %q", node.Kind(),
	)
	return nil
}

// parseIntegerLiteral formats an integer literal ("integer_literal") and
// returns a pointer to the integer expression node.
//
// NOTE: the method uses the big.Int to parse the string so the
// validation / type checking should be made by the next compilation step
func (p *Parser) parseIntegerLiteral(node *ts.Node) *ast.IntegerExpression {
	str := node.Utf8Text(p.ctx.Src.Bytes())
	rawDigits := strings.ReplaceAll(str, "_", "")

	n := new(big.Int)
	if _, ok := n.SetString(rawDigits, 0); !ok {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"invalid integer literal %q", str,
		)

		return nil
	}

	return &ast.IntegerExpression{
		Value: n.String(),
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseFloatLiteral formats an float literal ("float_literal") and
// returns a pointer to the float expression node.
//
// NOTE: the method uses the big.Float to parse the string so the
// validation / type checking should be made by the next compilation step
func (p *Parser) parseFloatLiteral(node *ts.Node) *ast.FloatExpression {
	str := node.Utf8Text(p.ctx.Src.Bytes())
	rawDigits := strings.ReplaceAll(str, "_", "")

	if rawDigits == "" {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"invalid float literal %q", str,
		)
		return nil
	}

	return &ast.FloatExpression{
		Value: rawDigits,
		Span_: diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseBoolLiteral parses a bool literal node ("bool_literal") and
// returns a pointer to a BoolExpression node.
func (p *Parser) parseBoolLiteral(node *ts.Node) *ast.BoolExpression {
	str := node.Utf8Text(p.ctx.Src.Bytes())

	switch str {
	case "true":
		return &ast.BoolExpression{Value: true, Span_: diag.SpanFromNode(node, p.ctx.Src)}
	case "false":
		return &ast.BoolExpression{Value: false, Span_: diag.SpanFromNode(node, p.ctx.Src)}
	}

	p.ctx.Errorf(
		diag.KindSyntax, node,
		"invalid bool literal %q", str,
	)
	return nil
}

// parseFunctionCallArguments parses a function call argument list ("function_call_argument_list")
// and returns a slice of Expression AST node.
//
// NOTE: if the method fails it will return nil, not an empty slice
func (p *Parser) parseFunctionCallArguments(node *ts.Node) []ast.Expression {
	arguments := []ast.Expression{}
	for i := uint(0); i < node.NamedChildCount(); i++ {
		expressionNode := node.NamedChild(i)
		if expressionNode == nil {
			p.ctx.Errorf(
				diag.KindInternal, node,
				"unexpected nil expression %d", i,
			)
			return nil
		}

		expression := p.parseGenericExpression(expressionNode)
		if expression == nil {
			return nil
		}

		arguments = append(arguments, expression)
	}

	return arguments
}

// parseFunctionCallExpression parses a function call ("function_call") using
// the parseFunctionCallArguments for the arguments
func (p *Parser) parseFunctionCallExpression(node *ts.Node) *ast.FunctionCallExpression {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected function name",
		)
		return nil
	}

	argumentsNode := node.ChildByFieldName("arguments")
	if argumentsNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected '()' after function call name",
		)
		return nil
	}

	arguments := p.parseFunctionCallArguments(argumentsNode)
	if arguments == nil {
		return nil
	}

	return &ast.FunctionCallExpression{
		Name:      nameNode.Utf8Text(p.ctx.Src.Bytes()),
		Arguments: arguments,
		Span_:     diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseBinaryExpression parses a binary_expression node into the
// matching AST node. All operators are left-associative and share
// the same shape (left, operator, right).
func (p *Parser) parseBinaryExpression(node *ts.Node) *ast.BinaryExpression {
	leftNode := node.ChildByFieldName("left")
	if leftNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "binary expression without left operand",
		)
		return nil
	}

	operatorNode := node.ChildByFieldName("operator")
	if operatorNode == nil {
		p.ctx.Errorf(diag.KindInternal, node,
			"%s", "binary expression without operator",
		)
		return nil
	}

	rightNode := node.ChildByFieldName("right")
	if rightNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "binary expression without right operand",
		)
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
		Operator: operatorNode.Utf8Text(p.ctx.Src.Bytes()),
		Left:     left,
		Right:    right,
		Span_:    diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseUnaryExpression parses a unary_expression node
func (p *Parser) parseUnaryExpression(node *ts.Node) *ast.UnaryExpression {
	operatorNode := node.ChildByFieldName("operator")
	if operatorNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "unary expression without operator",
		)
		return nil
	}

	operandNode := node.ChildByFieldName("operand")
	if operatorNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "unary expression without operand",
		)
		return nil
	}

	operand := p.parseGenericExpression(operandNode)
	if operand == nil {
		return nil
	}

	return &ast.UnaryExpression{
		Operator: operatorNode.Utf8Text(p.ctx.Src.Bytes()),
		Operand:  operand,
		Span_:    diag.SpanFromNode(node, p.ctx.Src),
	}
}
