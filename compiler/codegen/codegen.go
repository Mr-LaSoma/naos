package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
)

type Gen struct {
	ctx    *diag.Ctx
	module *ir.Module
}

func NewGen(ctx *diag.Ctx) *Gen {
	return &Gen{
		ctx: ctx,
	}
}

func (g *Gen) GenerateFile(info *typechecker.Info) *ir.Module {
	module := ir.NewModule()
	g.module = module

	for _, decl := range info.File.Declarations {
		_ = g.parseTopLevelDeclaration(decl)
	}

	return g.module
}

func Generate(ctx *diag.Ctx, info *typechecker.Info) *ir.Module {
	return NewGen(ctx).GenerateFile(info)
}
