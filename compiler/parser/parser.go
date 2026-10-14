package parser

import (
	bindingsts "github.com/Mr-LaSoma/naos-scuola/bindings-ts"
	ts "github.com/tree-sitter/go-tree-sitter"
)

type Parser struct {
	parser *ts.Parser
}

func New() *Parser {
	p := ts.NewParser()
	p.SetLanguage(bindingsts.Naos())
	return &Parser{parser: p}
}
