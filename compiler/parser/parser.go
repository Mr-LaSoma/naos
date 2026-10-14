package parser

import (
	bindingsts "github.com/Mr-LaSoma/naos-scuola/bindings-ts"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

type Parser struct {
	parser *ts.Parser
	ctx    *diag.Ctx
}

func New(ctx *diag.Ctx) *Parser {
	p := ts.NewParser()
	p.SetLanguage(bindingsts.Naos())
	return &Parser{parser: p, ctx: ctx}
}
