package parserv2

import (
	"reflect"

	"github.com/Mr-LaSoma/naos-scuola/astv2"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// nodeParserFunc is the type that holdes all the functions that parses a
// tree-sitter node into an [astv2.Node].
type nodeParserFunc func(*Parser, *ts.Node) astv2.Node

var (
	// declarationsRegistry is the map containing all the
	// tree-sitter declarations names [nodeParserFunc] function key-value pair.
	declarationsRegistry map[string]nodeParserFunc

	// statementsRegistry is the map containing all the
	// tree-sitter statements names [nodeParserFunc] function key-value pair.
	statementsRegistry map[string]nodeParserFunc

	// expressionsRegistry is the map containing all the
	// tree-sitter expressions names [nodeParserFunc] function key-value pair.
	expressionsRegistry map[string]nodeParserFunc

	// typesRegistry is the map containing all the
	// tree-sitter types names [nodeParserFunc] function key-value pair.
	typesRegistry map[string]nodeParserFunc
)

// Initialized here to be sure that golang doesn't have issues
// when loading the files and the [Parser] struct.
func init() {
	declarationsRegistry = map[string]nodeParserFunc{
		"declaration_variable":        (*Parser).parseVarDeclaration,
		"declaration_constant":        (*Parser).parseConstDeclaration,
		"declaration_normal_function": (*Parser).parseFunctionDeclaration,
		"declaration_extern_function": (*Parser).parseExternDeclaration,

		"declaration_link_file_directive":       (*Parser).parseLinkFileDeclaration,
		"declaration_link_force_file_directive": (*Parser).parseLinkForceFileDeclaration,
		"declaration_link_path_directive":       (*Parser).parseLinkPathDeclaration,
		"declaration_link_flags_directive":      (*Parser).parseLinkFlagsDeclaration,
	}

	statementsRegistry = map[string]nodeParserFunc{}
	expressionsRegistry = map[string]nodeParserFunc{}
	typesRegistry = map[string]nodeParserFunc{}
}

// dispatch is the helper function that dispatches the parsing
// of a given tree-sitter node to one of the [nodeParserFunc] of a registry
func dispatch[T astv2.Node](p *Parser, node *ts.Node) T {
	var zero T
	target := reflect.TypeFor[T]()

	var m map[string]nodeParserFunc
	var category string

	switch {
	case target.Implements(astv2.DeclarationType):
		m, category = declarationsRegistry, "declaration"

	case target.Implements(astv2.StatementType):
		m, category = statementsRegistry, "statement"

	case target.Implements(astv2.ExpressionType):
		m, category = expressionsRegistry, "expression"

	case target.Implements(astv2.TypeType):
		m, category = typesRegistry, "type"

	default:
		p.ctx.Errorf(diag.KindInternal, node, "unsupported node category for %v", target)
		return zero
	}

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
