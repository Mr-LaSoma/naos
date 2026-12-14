package parserv2

import (
	"github.com/Mr-LaSoma/naos-scuola/diag"
	ts "github.com/tree-sitter/go-tree-sitter"
)

type Parser struct {
	parser *ts.Parser
	ctx    *diag.Ctx
}

func New(ctx *diag.Ctx) *Parser
