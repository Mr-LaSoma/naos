package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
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
//
// The Gen keeps a single storage map from a typechecker.Symbol to the
// LLVM value that holds it. This is the only place to look up "where is
// this symbol stored?". There is no separate map for locals vs globals,
// no per-declaration map to keep in sync, and no name-based search
// through ir.Module.Globals.
type Gen struct {
	ctx    *diag.Ctx
	module *ir.Module

	// cur is the function whose body is being generated (nil at top level).
	cur *ir.Func
	// entry is the basic block currently receiving instructions.
	entry *ir.Block

	// storage maps a symbol to the LLVM value that holds it:
	//   - parameters and locals: *ir.InstAlloca
	//   - top-level var/const:   *ir.Global
	//   - functions:             *ir.Func (for direct references and calls)
	storage map[*typechecker.Symbol]value.Value

	constValues map[*typechecker.Symbol]constant.Constant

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
		ctx:         ctx,
		module:      ir.NewModule(),
		storage:     map[*typechecker.Symbol]value.Value{},
		constValues: map[*typechecker.Symbol]constant.Constant{},
	}
}

// GenerateFile runs all the passes and returns the generated module.
func (g *Gen) GenerateFile(info *typechecker.Info) *ir.Module {
	// Pass 1: declare every function.
	for _, decl := range info.File.Declarations {
		switch d := decl.(type) {
		case *ast.FunctionDeclaration:
			g.declareFunction(d, info)
		case *ast.ExternDeclaration:
			g.declareExtern(d, info)
		}
	}

	// Pass 2: define globals and generate function bodies.
	var funcs []*ast.FunctionDeclaration
	for _, decl := range info.File.Declarations {
		// fix where codegen wouln't see a default parameter value inside
		// the global scope.
		switch decl.(type) {
		case *ast.VarDeclaration, *ast.ConstDeclaration,
			*ast.TypeDeclaration, *ast.LinkDeclaration, *ast.ExternDeclaration:
			_ = g.parseTopLevelDeclaration(decl, info)
		default:
			funcs = append(funcs, decl.(*ast.FunctionDeclaration))
		}
	}

	for _, decl := range funcs {
		_ = g.parseTopLevelDeclaration(decl, info)
	}

	// Pass 3: emit the runtime initializer if needed.
	if len(g.globalInits) > 0 {
		g.generateGlobalInit(info)
	}

	return g.module
}

func Generate(ctx *diag.Ctx, info *typechecker.Info) *ir.Module {
	return NewGen(ctx).GenerateFile(info)
}

// funcOf returns the *ir.Func bound to a function symbol, or nil if the
// symbol is not a function (or was never declared).
func (g *Gen) funcOf(sym *typechecker.Symbol) *ir.Func {
	if sym == nil {
		return nil
	}
	fn, _ := g.storage[sym].(*ir.Func)
	return fn
}
