package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	bindingsts "github.com/Mr-LaSoma/naos-scuola/bindings-ts"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// Config holds the parser configuration.
//
// NOTE: Config{} is the default configuration.
type Config struct{}

// Parser holds the reusable tree-sitter parser and the context collected
// while building the AST.
type Parser struct {
	parser *ts.Parser
	ctx    *diag.Ctx
	cfg    Config
}

// New creates a Parser bound to the Naos grammar.
// The caller owns the returned Parser and must call Close when done.
func New(cfg Config, ctx *diag.Ctx) *Parser {
	if ctx == nil {
		panic("can't pass nil context to the parser")
	}
	p := ts.NewParser()
	p.SetLanguage(bindingsts.Naos())
	return &Parser{parser: p, ctx: ctx, cfg: cfg}
}

// Parse creates a temporary Parser and parses the source in ctx.
func Parse(cfg Config, ctx *diag.Ctx) *ast.File {
	p := New(cfg, ctx)
	defer p.Close()
	return p.ParseFile()
}

// SetContext replaces the parser context, allowing the same Parser to be
// reused to parse a different file.
func (p *Parser) SetContext(ctx *diag.Ctx) {
	if ctx == nil {
		panic("can't pass nil context to the parser")
	}
	p.ctx = ctx
}

// SetConfig replaces the parser configuration.
func (p *Parser) SetConfig(cfg Config) { p.cfg = cfg }

// Close releases the underlying tree-sitter parser.
func (p *Parser) Close() { p.parser.Close() }

// ParseFile parses ctx.Src into an AST file.
// It returns nil after recording diagnostics if tree-sitter reports an
// error, or if any declaration fails to parse.
func (p *Parser) ParseFile() *ast.File {
	tree := p.parser.Parse(p.ctx.Src.Bytes(), nil)
	if tree == nil {
		p.ctx.Errs.Add(diag.NewError(
			diag.KindInternal, diag.Span{},
			p.ctx.Src.Name, "%s", "tree-sitter returned a nil tree",
		))
		return nil
	}
	defer tree.Close()

	root := tree.RootNode()
	if root.HasError() {
		p.ctx.Errs = diag.CollectTreeSitterErrors(root, p.ctx.Src, p.ctx.Errs)
		return nil
	}

	file := &ast.File{
		Path:         p.ctx.Src.Name,
		Declarations: []ast.Declaration{},
	}

	// Comments are extras: they are siblings of the top-level
	// declarations. Skip them.
	for _, child := range nonCommentChildren(root) {
		if decl := p.parseGenericDeclaration(child); decl != nil {
			file.Declarations = append(file.Declarations, decl)
		}
	}

	return file
}

// parseGenericDeclaration is the dispatcher for top level declarations.
func (p *Parser) parseGenericDeclaration(node *ts.Node) ast.Declaration {
	return dispatch[ast.Declaration](p, declParsers, node, "top level declaration")
}
