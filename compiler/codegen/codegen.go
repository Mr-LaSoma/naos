package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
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

func (g *Gen) GenerateFile(info *typechecker.Info, f *ast.CheckedFile) *ir.Module {
	module := ir.NewModule()
	g.module = module

	for _, decl := range f.Declarations {
		_ = decl
	}

	return g.module
}

func Generate(ctx *diag.Ctx, info *typechecker.Info, f *ast.CheckedFile) *ir.Module {
	return NewGen(ctx).GenerateFile(info, f)
}
