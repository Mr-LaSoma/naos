package parser

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	bindingsts "github.com/Mr-LaSoma/naos-scuola/bindings-ts"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// Config holds all the configuration for the parser.
//
// NOTE: if the config is constructed with Config{} it uses the
// default configuration
type Config struct{}

// Parser holds the reusable tree-sitter parser and the context
// collected while building the AST.
//
// The underlying tree-sitter parser is stateless between Parse calls,
// so the same Parser can be reused across files by swapping the Ctx
// with SetCtx.
type Parser struct {
	parser *ts.Parser
	ctx    *diag.Ctx
	cfg    Config
}

// New creates a Parser bound to the Naos grammar.
//
// The caller owns the returned Parser and must call Close when done.
// The provided ctx carries the source to parse and collects the
// diagnostics produced during parsing.
func New(cfg Config, ctx *diag.Ctx) *Parser {
	if ctx == nil {
		panic("can't pass nil context to the parser")
	}
	p := ts.NewParser()
	p.SetLanguage(bindingsts.Naos())
	return &Parser{parser: p, ctx: ctx, cfg: cfg}
}

// Parse parses creates a temporary Parser and parses a file.
// NOTE: For more information check the New or the
// Parser.ParseFile method.
func Parse(cfg Config, ctx *diag.Ctx) *ast.File {
	p := New(cfg, ctx)
	defer p.Close()

	f := p.ParseFile()
	return f
}

// SetContext replaces the parser context, allowing the same Parser
// instance to be reused to parse a different file.
//
// It does not reset the underlying tree-sitter parser: any previous
// Tree returned by ParseFile is independent and must be closed by
// the caller.
func (p *Parser) SetContext(ctx *diag.Ctx) {
	if ctx == nil {
		panic("can't pass nil context to the parser")
	}
	p.ctx = ctx
}

// SetConfig replaces the parser configuration, allowing the same Parser
// instance to be reused in different ways for different files.
func (p *Parser) SetConfig(cfg Config) {
	p.cfg = cfg
}

// Close releases the underlying tree-sitter parser.
//
// After Close, the Parser must not be used anymore.
func (p *Parser) Close() { p.parser.Close() }

// ParseFile returns a go AST file parsed from the AST created
// by tree-sitter.
// If any error is encountered the AST File will be returned as a nil ptr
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

	// Walk the direct children of the root (source_file) and translate
	// each top-level declaration into its AST counterpart
	for i := uint(0); i < root.ChildCount(); i++ {
		child := root.Child(i)

		if decl := p.parseTopLevelDeclaration(child); decl != nil {
			file.Declarations = append(file.Declarations, decl)
		}
	}

	return file
}
