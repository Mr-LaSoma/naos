package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// parseGenericStatement is the dispatcher for any kind of statements parser methods.
//
// NOTE: if a non statement node is passed in, it returns a nil interface while adding
// an error to the parser context
func (p *Parser) parseGenericStatement(node *ts.Node) ast.Statement {
	switch stringToKind(node.Kind()) {
	case VarDeclaration:
		s := p.parseVariableDeclaration(node)
		if s == nil {
			return nil
		}
		return s

	case ConstDeclaration:
		s := p.parseConstDeclaration(node)
		if s == nil {
			return nil
		}
		return s

	case ReturnStatement:
		s := p.parseReturnStatement(node)
		if s == nil {
			return nil
		}
		return s

	case FunctionCallExpression:
		s := p.parseFunctionCallExpression(node)
		if s == nil {
			return nil
		}
		return s

	case AssignmentStatement:
		s := p.parseAssignmentStatement(node)
		if s == nil {
			return nil
		}
		return s
	}

	p.ctx.Errorf(
		diag.KindInternal, node,
		"unexpected statement %q", node.Kind(),
	)
	return nil
}

// parseBodyBlock parses every statements inside a body, this is put in
// statements file because traditionally blocks are statements of themself (not in Naos tho)
func (p *Parser) parseBodyBlock(node *ts.Node) *ast.BodyBlock {
	statementsNode := node.ChildByFieldName("statements")
	if statementsNode == nil {
		return &ast.BodyBlock{
			Statements: []ast.Statement{},
			Span_:      diag.SpanFromNode(node, p.ctx.Src),
		}
	}

	statements := []ast.Statement{}
	for i := uint(0); i < statementsNode.ChildCount(); i++ {
		stmtNode := statementsNode.Child(i)
		if stmtNode == nil {
			p.ctx.Errorf(
				diag.KindInternal, node,
				"unexpected nil statmente %d", i,
			)
			return nil
		}

		stmt := p.parseGenericStatement(stmtNode)
		if stmt == nil {
			return nil
		}

		statements = append(statements, stmt)
	}

	return &ast.BodyBlock{
		Statements: statements,
		Span_:      diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseReturnStatement parses a return statement ("return_statement")
// using the parseGenericExpression method
func (p *Parser) parseReturnStatement(node *ts.Node) *ast.ReturnStatement {
	expressionNode := node.ChildByFieldName("expression")
	var expression ast.Expression
	if expressionNode == nil {
		expression = nil
	} else {
		expression = p.parseGenericExpression(expressionNode)
		if expression == nil {
			return nil
		}
	}

	return &ast.ReturnStatement{
		Expression: expression,
		Span_:      diag.SpanFromNode(node, p.ctx.Src),
	}
}

// parseAssignmentStatement parses an "x <- value;" node into the matching
// AST node.
func (p *Parser) parseAssignmentStatement(node *ts.Node) *ast.AssignmentStatement {
	targetNode := node.ChildByFieldName("target")
	if targetNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "assignment without a target",
		)
		return nil
	}

	valueNode := node.ChildByFieldName("value")
	if valueNode == nil {
		p.ctx.Errorf(
			diag.KindInternal, node,
			"%s", "assignment without a value",
		)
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
		Target: target,
		Value:  value,
		Span_:  diag.SpanFromNode(node, p.ctx.Src),
	}
}
