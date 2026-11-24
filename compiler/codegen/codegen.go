package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/value"
)

// Gen is the LLVM IR generator. It walks the checked AST once and emits
// an ir.Module. It works in two passes over the file:
//
//  1. declare: every function is declared (signature only) so that
//     functions can call each other regardless of their order in the file
//  2. bodies:   globals are defined and every function body is generated
type Gen struct {
	ctx    *diag.Ctx
	module *ir.Module

	// cur is the function whose body is being generated (nil at top level).
	cur *ir.Func
	// entry is the basic block currently receiving instructions.
	entry *ir.Block
	// locals maps a local variable declaration to the value holding it.
	locals map[ast.Node]value.Value
}

func NewGen(ctx *diag.Ctx) *Gen {
	return &Gen{
		ctx:    ctx,
		module: ir.NewModule(),
		locals: map[ast.Node]value.Value{},
	}
}

// GenerateFile runs both passes and returns the generated module.
func (g *Gen) GenerateFile(info *typechecker.Info) *ir.Module {
	for _, decl := range info.File.Declarations {
		if fd, ok := decl.(*ast.FunctionDeclaration); ok {
			g.declareFunction(fd, info)
		}
	}

	for _, decl := range info.File.Declarations {
		_ = g.parseTopLevelDeclaration(decl, info)
	}

	return g.module
}

func Generate(ctx *diag.Ctx, info *typechecker.Info) *ir.Module {
	return NewGen(ctx).GenerateFile(info)
}

// findFunc returns the module function with the given name, or nil.
func (g *Gen) findFunc(name string) *ir.Func {
	for _, f := range g.module.Funcs {
		if f.Name() == name {
			return f
		}
	}
	return nil
}
