package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// nodeParser parses a tree-sitter node into an AST node. It returns
// nil (after recording a diagnostic in the parser context) when the
// node can't be parsed.
type nodeParser func(*Parser, *ts.Node) ast.Node

var (
	declParsers map[string]nodeParser
	stmtParsers map[string]nodeParser
	exprParsers map[string]nodeParser
	typeParsers map[string]nodeParser
)

func init() {
	// declParsers maps a tree-sitter kind to its top-level declaration parser.
	declParsers = map[string]nodeParser{
		"var_declaration":      (*Parser).parseVariableDeclaration,
		"const_declaration":    (*Parser).parseConstDeclaration,
		"function_declaration": (*Parser).parseFunctionDeclaration,
		"type_declaration":     (*Parser).parseTypeDeclaration,
		"link_declaration":     (*Parser).parseLinkDeclaration,
		"extern_declaration":   (*Parser).parseExternDeclaration,
	}

	// stmtParsers maps a tree-sitter kind to its statement parser.
	//
	// var_declaration and const_declaration appear here too because they are
	// legal inside a body; the same parse function is reused.
	stmtParsers = map[string]nodeParser{
		"var_declaration":         (*Parser).parseVariableDeclaration,
		"const_declaration":       (*Parser).parseConstDeclaration,
		"return_statement":        (*Parser).parseReturnStatement,
		"function_call_statement": (*Parser).parseFunctionCallExpression,
		"assignment_statement":    (*Parser).parseAssignmentStatement,
	}

	// exprParsers maps a tree-sitter kind to its expression parser.
	exprParsers = map[string]nodeParser{
		"integer_literal":          (*Parser).parseIntegerLiteral,
		"float_literal":            (*Parser).parseFloatLiteral,
		"bool_literal":             (*Parser).parseBoolLiteral,
		"string_literal":           (*Parser).parseStringLiteral,
		"identifier":               (*Parser).parseWordExpression,
		"array_expression":         (*Parser).parseArrayExpression,
		"function_call_expression": (*Parser).parseFunctionCallExpression,
		"binary_expression":        (*Parser).parseBinaryExpression,
		"parenthesized_expression": (*Parser).parseParenthesizedExpression,
		"unary_expression":         (*Parser).parseUnaryExpression,
	}

	// typeParsers maps a tree-sitter kind to its type parser.
	typeParsers = map[string]nodeParser{
		"builtin_type":  (*Parser).parseBuiltinType,
		"identifier":    (*Parser).parseWordType,
		"pointer_type":  (*Parser).parsePointerType,
		"array_type":    (*Parser).parseArrayType,
		"arrayptr_type": (*Parser).parseArrayPtrType,
		"function_type": (*Parser).parseFunctionType,
	}
}

// dispatch looks up node's kind in m, calls the parser and type-asserts
// the result to T. It reports a diagnostic (and returns the zero value
// of T) if the kind is unknown or produces the wrong category.
func dispatch[T ast.Node](p *Parser, m map[string]nodeParser, node *ts.Node, category string) T {
	var zero T

	fn, ok := m[node.Kind()]
	if !ok {
		p.ctx.Errorf(diag.KindInternal, node, "unexpected %s %q", category, node.Kind())
		return zero
	}

	n := fn(p, node)
	if n == nil {
		return zero
	}

	t, ok := n.(T)
	if !ok {
		p.ctx.Errorf(diag.KindInternal, node, "%q is not a %s", node.Kind(), category)
		return zero
	}
	return t
}
