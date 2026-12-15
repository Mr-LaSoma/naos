package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/astv2"
	bindingsts "github.com/Mr-LaSoma/naos-scuola/bindings-ts"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// Parser is the struct responsable to transform a given
// [diag.Source] into an AST [astv2.File].
//
// NOTE: the parser will add every error encountered
// into the passed context.
type Parser struct {
	parser *ts.Parser
	ctx    *diag.Ctx
}

// New returns a newly constructed Naos [Parser].
//
// NOTE: the context can't be nil.
func New(ctx *diag.Ctx) *Parser {
	if ctx == nil {
		panic("can't pass nil context to construct the parser!")
	}

	p := ts.NewParser()
	p.SetLanguage(bindingsts.Naos())
	return &Parser{parser: p, ctx: ctx}
}

// Parse creates a temp [Parser] and parses the passed in the given context.
//
// NOTE: the parser will function the same, it's just for fast parsing
// so it's not needed to create the struct.
func Parse(ctx *diag.Ctx) *astv2.File {
	p := New(ctx)
	defer p.Close()
	return p.ParseFile()
}

// SetContext sets a new context to the [Parser], so
// you can reuse the same parser for multiple parsing steps.
//
// NOTE: the context can't be nil.
func (p *Parser) SetContext(ctx *diag.Ctx) {
	if ctx == nil {
		panic("can't pass nil context to construct the parser!")
	}

	p.ctx = ctx
}

// Close releases the underlying parser resources.
//
// NOTE: since the parser uses a tree-sitter parser
// trought cgo bindings, if Close is not called, the parser
// will leak memory.
func (p *Parser) Close() { p.parser.Close() }

// ParseFile parses the given [diag.Source] from the given
// context and returns an AST [astv2.File].
//
// NOTE: if any fatal issues are encountered the method returns
// a nil ptr as an AST [astv2.File].
func (p *Parser) ParseFile() *astv2.File {
	tree := p.parser.Parse(p.ctx.Src.Bytes(), nil)
	if tree == nil {
		p.ctx.ErrorfAt(
			diag.KindInternal, diag.Span{},
			"tree-sitter returned a nil tree",
		)
		return nil
	}
	defer tree.Close()

	root := tree.RootNode()
	if root.HasError() {
		p.ctx.Errs = diag.CollectTreeSitterErrors(root, p.ctx.Src, p.ctx.Errs)
		return nil
	}

	file := &astv2.File{
		Path:         p.ctx.Src.Name,
		Declarations: []astv2.Declaration{},
	}

	for _, child := range nonCommentChildrens(root) {
		if decl := p.parseDeclaration(child); decl != nil {
			file.Declarations = append(file.Declarations, decl)
		}
	}

	return file
}
