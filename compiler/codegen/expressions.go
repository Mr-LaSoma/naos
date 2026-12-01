package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"
)

// genExpr generates the LLVM value of an expression in the current block.
// The type of the result is the one the typechecker inferred for e.
func (g *Gen) genExpr(e ast.Expression, info *typechecker.Info) value.Value {
	switch e := e.(type) {
	case *ast.IntegerExpression:
		return g.genIntLiteral(e, info)
	case *ast.FloatExpression:
		return g.genFloatLiteral(e, info)
	case *ast.BoolExpression:
		return constant.NewBool(e.Value)
	case *ast.ZeroValueExpression:
		return constant.NewZeroInitializer(g.llvmType(info.TypeOf(e)))
	case *ast.WordExpression:
		return g.genWord(e, info)
	case *ast.FunctionCallExpression:
		return g.genCall(e, info)
	}

	g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "unexpected expression %T", e)
	return constant.NewUndef(types.Void)
}

// genIntLiteral emits an integer literal as a constant of its inferred type.
func (g *Gen) genIntLiteral(e *ast.IntegerExpression, info *typechecker.Info) value.Value {
	t := g.llvmType(info.TypeOf(e))
	it, ok := t.(*types.IntType)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "integer literal has non-integer type %v", t)
		return constant.NewUndef(t)
	}
	c, err := constant.NewIntFromString(it, e.Value)
	if err != nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "invalid integer literal %q", e.Value)
		return constant.NewUndef(t)
	}
	return c
}

// genFloatLiteral emits a float literal as a constant of its inferred type.
func (g *Gen) genFloatLiteral(e *ast.FloatExpression, info *typechecker.Info) value.Value {
	t := g.llvmType(info.TypeOf(e))
	ft, ok := t.(*types.FloatType)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "float literal has non-float type %v", t)
		return constant.NewUndef(t)
	}
	c, err := constant.NewFloatFromString(ft, e.Value)
	if err != nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "invalid float literal %q", e.Value)
		return constant.NewUndef(t)
	}
	return c
}

// genWord resolves an identifier to its value: a parameter is used
// directly, a local variable is loaded from its alloca slot, and a global
// is loaded from the global definition.
func (g *Gen) genWord(e *ast.WordExpression, info *typechecker.Info) value.Value {
	sym := info.Referenced(e)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no symbol for %q", e.Name)
		return constant.NewUndef(types.Void)
	}

	// a parameter is the LLVM parameter value itself
	if sym.Kind == typechecker.SymParam {
		if v, ok := g.locals[sym.Decl]; ok {
			return v
		}
	}

	// a local variable is stored as an alloca slot: load from it
	if ptr, ok := g.locals[sym.Decl]; ok {
		return g.entry.NewLoad(g.llvmType(sym.Type), ptr)
	}

	// a global variable / constant: load from the global definition
	for _, gl := range g.module.Globals {
		if gl.Name() == sym.Name {
			return g.entry.NewLoad(g.llvmType(sym.Type), gl)
		}
	}

	g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "undefined value %q", e.Name)
	return constant.NewUndef(types.Void)
}

// genCall generates a function call, evaluating the arguments first.
// If the call is a type conversion (the name resolves to a type), it
// simply returns the argument value: a NamedType has the same LLVM
// representation as its base type, so the conversion is a no-op.
func (g *Gen) genCall(e *ast.FunctionCallExpression, info *typechecker.Info) value.Value {
	sym := info.Referenced(e)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no symbol for %q", e.Name)
		return constant.NewUndef(types.Void)
	}

	// a type conversion: just return the argument value
	if sym.Kind == typechecker.SymType {
		if len(e.Arguments) != 1 {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "conversion %q expects 1 argument", e.Name)
			return constant.NewUndef(types.Void)
		}
		return g.genExpr(e.Arguments[0], info)
	}

	if sym.Kind != typechecker.SymFunc {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no function symbol for %q", e.Name)
		return constant.NewUndef(types.Void)
	}

	fn := g.findFunc(e.Name)
	if fn == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "function %q not found", e.Name)
		return constant.NewUndef(types.Void)
	}

	args := make([]value.Value, len(e.Arguments))
	for i, a := range e.Arguments {
		args[i] = g.genExpr(a, info)
	}

	return g.entry.NewCall(fn, args...)
}
