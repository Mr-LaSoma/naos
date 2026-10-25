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
	if expressionNode == nil {
		p.ctx.Errorf(
			diag.KindSyntax, node,
			"%s", "expected expression after 'return'",
		)
		return nil
	}

	expression := p.parseGenericExpression(expressionNode)
	if expression == nil {
		return nil
	}

	return &ast.ReturnStatement{
		Expression: expression,
		Span_:      diag.SpanFromNode(node, p.ctx.Src),
	}
}
