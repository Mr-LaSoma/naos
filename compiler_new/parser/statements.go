package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericStatement is the dispatcher for statements.
func (p *Parser) parseGenericStatement(node *ts.Node) ast.Statement {
	return dispatch[ast.Statement](p, stmtParsers, node, "statement")
}

// parseBodyBlock parses a "block_statement".
func (p *Parser) parseBodyBlock(node *ts.Node) *ast.BodyBlock {
	statementsNode := node.ChildByFieldName("statements")
	if statementsNode == nil {
		return &ast.BodyBlock{
			Meta:       ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
			Statements: []ast.Statement{},
		}
	}

	statements := []ast.Statement{}
	for i := uint(0); i < statementsNode.ChildCount(); i++ {
		stmtNode := statementsNode.Child(i)
		if stmtNode == nil {
			p.ctx.Errorf(diag.KindInternal, node, "unexpected nil statement %d", i)
			return nil
		}
		stmt := p.parseGenericStatement(stmtNode)
		if stmt == nil {
			return nil
		}
		statements = append(statements, stmt)
	}

	return &ast.BodyBlock{
		Meta:       ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Statements: statements,
	}
}

func (p *Parser) parseReturnStatement(node *ts.Node) ast.Node {
	var expression ast.Expression
	if expressionNode := node.ChildByFieldName("expression"); expressionNode != nil {
		expression = p.parseGenericExpression(expressionNode)
		if expression == nil {
			return nil
		}
	}

	return &ast.ReturnStatement{
		Meta:       ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Expression: expression,
	}
}

func (p *Parser) parseAssignmentStatement(node *ts.Node) ast.Node {
	targetNode := node.ChildByFieldName("target")
	if targetNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "assignment without a target")
		return nil
	}

	valueNode := node.ChildByFieldName("value")
	if valueNode == nil {
		p.ctx.Errorf(diag.KindInternal, node, "%s", "assignment without a value")
		return nil
	}

	target := p.parseGenericExpression(targetNode)
	if target == nil {
		return nil
	}

	value := p.parseGenericExpression(valueNode)
	if value == nil {
		return nil
	}

	return &ast.AssignmentStatement{
		Meta:   ast.Meta{Span_: diag.SpanFromNode(node, p.ctx.Src)},
		Target: target,
		Value:  value,
	}
}
