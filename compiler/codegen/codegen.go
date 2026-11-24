package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/value"
)

// Gen is the LLVM IR generator. It walks the checked AST and emits an
// ir.Module. It works in three passes over the file:
//
//  1. declare: every function is declared (signature only) so that
//     functions can call each other regardless of their order in the file
//  2. bodies:   globals are defined and every function body is generated
//  3. ctor:     a global constructor is emitted for any global whose
//     initializer is not a compile-time constant (e.g. a function call)
type Gen struct {
	ctx    *diag.Ctx
	module *ir.Module

	// cur is the function whose body is being generated (nil at top level).
	cur *ir.Func
	// entry is the basic block currently receiving instructions.
	entry *ir.Block
	// locals maps a local variable declaration to the value holding it.
	locals map[ast.Node]value.Value

	// globalInits holds globals whose initializer is not a compile-time
	// constant. They are initialized at runtime by the generated
	// __naos_global_init constructor.
	globalInits []globalInit
}

// globalInit is a global that must be initialized at runtime.
type globalInit struct {
	global *ir.Global
	value  ast.Expression
}

func NewGen(ctx *diag.Ctx) *Gen {
	return &Gen{
		ctx:    ctx,
		module: ir.NewModule(),
		locals: map[ast.Node]value.Value{},
	}
}

// GenerateFile runs all the passes and returns the generated module.
func (g *Gen) GenerateFile(info *typechecker.Info) *ir.Module {
	for _, decl := range info.File.Declarations {
		if fd, ok := decl.(*ast.FunctionDeclaration); ok {
			g.declareFunction(fd, info)
		}
	}

	for _, decl := range info.File.Declarations {
		_ = g.parseTopLevelDeclaration(decl, info)
	}

	if len(g.globalInits) > 0 {
		g.generateGlobalInit(info)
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
