package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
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

	case *ast.StringExpression:
		return stringConstant(e.Value)

	case *ast.ZeroValueExpression:
		return constant.NewZeroInitializer(g.llvmType(info.TypeOf(e)))

	case *ast.ArrayExpression:
		return g.genArrayLiteral(e, info)

	case *ast.WordExpression:
		return g.genWord(e, info)

	case *ast.FunctionCallExpression:
		return g.genCall(e, info)

	case *ast.BinaryExpression:
		return g.genBinary(e, info)

	case *ast.UnaryExpression:
		return g.genUnary(e, info)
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

// genArrayLiteral emits an array literal.
//
// If every element is a compile-time constant, a constant array is
// emitted directly. Otherwise the value is built at runtime with a
// chain of insertelement, starting from undef.
func (g *Gen) genArrayLiteral(e *ast.ArrayExpression, info *typechecker.Info) value.Value {
	t := g.llvmType(info.TypeOf(e))
	arrT, ok := t.(*types.ArrayType)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "array literal has non-array type %v", t)
		return constant.NewUndef(t)
	}

	if c := g.genConstExpr(e, info); c != nil {
		return c
	}

	var result value.Value = constant.NewUndef(arrT)
	for i, el := range e.Elements {
		v := g.genExpr(el, info)
		result = g.entry.NewInsertValue(result, v, uint64(i))
	}
	return result
}

// genWord resolves an identifier to its value: a function is used
// directly (its LLVM symbol is a value), while a variable / constant is
// loaded from its storage (alloca or global).
func (g *Gen) genWord(e *ast.WordExpression, info *typechecker.Info) value.Value {
	sym := info.Referenced(e)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no symbol for %q", e.Name)
		return constant.NewUndef(types.Void)
	}

	if sym.Kind == typechecker.SymFunc {
		fn := g.funcOf(sym)
		if fn == nil {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "function %q not found", e.Name)
			return constant.NewUndef(types.Void)
		}
		return fn
	}

	v := g.loadSymbol(sym)
	if v == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "undefined value %q", e.Name)
		return constant.NewUndef(types.Void)
	}
	return v
}

// loadSymbol loads the current value of a variable / constant / parameter
// from its storage (alloca slot or global). Returns nil if the symbol
// has no storage (a codegen bug).
func (g *Gen) loadSymbol(sym *typechecker.Symbol) value.Value {
	ptr := g.storage[sym]
	if ptr == nil {
		return nil
	}
	return g.entry.NewLoad(g.llvmType(sym.Type), ptr)
}

// genCall generates a function call, evaluating the arguments first.
// If the call is a type conversion (the name resolves to a type), it
// simply returns the converted value.
func (g *Gen) genCall(e *ast.FunctionCallExpression, info *typechecker.Info) value.Value {
	sym := info.Referenced(e)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no symbol for %q", e.Name)
		return constant.NewUndef(types.Void)
	}

	if sym.Kind == typechecker.SymType {
		if len(e.Arguments) != 1 {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "conversion %q expects 1 argument", e.Name)
			return constant.NewUndef(types.Void)
		}
		arg := g.genExpr(e.Arguments[0], info)
		return g.convertValue(arg, info.TypeOf(e.Arguments[0]), info.TypeOf(e), e.Span())
	}

	args := make([]value.Value, len(e.Arguments))
	for i, a := range e.Arguments {
		args[i] = g.genExpr(a, info)
	}

	if sym.Kind == typechecker.SymFunc {
		fn := g.funcOf(sym)
		if fn == nil {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "function %q not found", e.Name)
			return constant.NewUndef(types.Void)
		}
		sig, ok := sym.Type.(*typechecker.Signature)
		if ok && len(args) < len(sig.Params) {
			args = g.fillDefaultArgs(sym, sig, args, info)
		}
		return g.entry.NewCall(fn, args...)
	}

	if _, ok := sym.Type.(*typechecker.Signature); ok {
		callee := g.loadSymbol(sym)
		if callee == nil {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "cannot load function pointer %q", e.Name)
			return constant.NewUndef(types.Void)
		}
		return g.entry.NewCall(callee, args...)
	}

	g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no function symbol for %q", e.Name)
	return constant.NewUndef(types.Void)
}

// fillDefaultArgs appends the default value of each missing trailing
// parameter to provided. Defaults are evaluated at the call site (in
// the caller's current basic block), every time the call runs: a
// default that reads a mutable global, calls a function, or takes
// an address sees the state at the moment of the call.
func (g *Gen) fillDefaultArgs(
	sym *typechecker.Symbol,
	sig *typechecker.Signature,
	provided []value.Value,
	info *typechecker.Info,
) []value.Value {
	var params []*ast.FunctionParameter
	switch d := sym.Decl.(type) {
	case *ast.FunctionDeclaration:
		params = d.Parameters
	case *ast.ExternDeclaration:
		params = d.Parameters
	}

	for i := len(provided); i < len(params); i++ {
		p := params[i]
		if p.Default == nil {
			g.ctx.ErrorfAt(diag.KindInternal, p.Span(),
				"missing default value for parameter %q (typechecker should have caught this)",
				p.Name)
			provided = append(provided, constant.NewUndef(g.llvmType(sig.Params[i])))
			continue
		}
		provided = append(provided, g.genExpr(p.Default, info))
	}
	return provided
}

// isPtrType returns whether the type is a pointer type.
func isPtrType(t typechecker.Type) bool {
	switch t.(type) {
	case *typechecker.Pointer, *typechecker.ArrayPtr:
		return true
	}
	return false
}

// genBinary generates a binary operation (arithmetic, bitwise, shift,
// comparison). Logical operators are handled separately.
func (g *Gen) genBinary(e *ast.BinaryExpression, info *typechecker.Info) value.Value {
	if isPtrType(info.TypeOf(e.Left)) || isPtrType(info.TypeOf(e.Right)) {
		return g.genPointerBinary(e, info)
	}

	switch e.Operator {
	case "&&", "||":
		return g.genLogical(e, info)
	}

	left := g.genExpr(e.Left, info)
	right := g.genExpr(e.Right, info)

	typ := info.TypeOf(e.Left)
	basic := typechecker.UnderlyingBasic(typ)
	if basic == nil {
		g.ctx.ErrorfAt(
			diag.KindInternal, e.Span(),
			"binary expression on non basic type %v", typ,
		)
		return constant.NewUndef(types.Void)
	}

	switch e.Operator {
	case "+":
		if basic.IsFloat() {
			return g.entry.NewFAdd(left, right)
		}
		return g.entry.NewAdd(left, right)

	case "-":
		if basic.IsFloat() {
			return g.entry.NewFSub(left, right)
		}
		return g.entry.NewSub(left, right)

	case "*":
		if basic.IsFloat() {
			return g.entry.NewFMul(left, right)
		}
		return g.entry.NewMul(left, right)

	case "/":
		if basic.IsFloat() {
			return g.entry.NewFDiv(left, right)
		}
		if basic.Kind == typechecker.KindUint {
			return g.entry.NewUDiv(left, right)
		}
		return g.entry.NewSDiv(left, right)

	case "%":
		if basic.Kind == typechecker.KindUint {
			return g.entry.NewURem(left, right)
		}
		return g.entry.NewSRem(left, right)

	case "<<":
		return g.entry.NewShl(left, right)

	case ">>":
		if basic.Kind == typechecker.KindUint {
			return g.entry.NewLShr(left, right)
		}
		return g.entry.NewAShr(left, right)

	case "&":
		return g.entry.NewAnd(left, right)

	case "|":
		return g.entry.NewOr(left, right)

	case "^":
		return g.entry.NewXor(left, right)

	case "<", "<=", ">", ">=", "==", "!=":
		return g.genComparison(e, left, right, basic)
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, e.Span(),
		"unknown binary operator %q", e.Operator,
	)
	return constant.NewUndef(types.Void)
}

// genPointerBinary emits the pointer operations validated by the
// typechecker.
func (g *Gen) genPointerBinary(e *ast.BinaryExpression, info *typechecker.Info) value.Value {
	lt := info.TypeOf(e.Left)
	rt := info.TypeOf(e.Right)

	left := g.genExpr(e.Left, info)
	right := g.genExpr(e.Right, info)

	// Element type for GEP and sizeof. One of the operands must be an
	// ArrayPtr for any arithmetic to be legal.
	var elem typechecker.Type
	if arr, ok := lt.(*typechecker.ArrayPtr); ok {
		elem = arr.Elem
	} else if arr, ok := rt.(*typechecker.ArrayPtr); ok {
		elem = arr.Elem
	}

	switch e.Operator {
	case "+":
		var ptr, idx value.Value
		var idxExpr ast.Expression
		if _, ok := lt.(*typechecker.ArrayPtr); ok {
			ptr, idx, idxExpr = left, right, e.Right
		} else {
			ptr, idx, idxExpr = right, left, e.Left
		}
		idx = g.castIndexToI64(idx, idxExpr, info)
		return g.entry.NewGetElementPtr(g.llvmType(elem), ptr, idx)

	case "-":
		if _, ok := rt.(*typechecker.ArrayPtr); ok {
			// p - q: (ptrtoint p - ptrtoint q) / sizeof(T)
			pInt := g.entry.NewPtrToInt(left, types.I64)
			qInt := g.entry.NewPtrToInt(right, types.I64)
			diff := g.entry.NewSub(pInt, qInt)
			sz := typeByteSize(elem)
			if sz <= 1 {
				return diff
			}
			return g.entry.NewSDiv(diff, constant.NewInt(types.I64, sz))
		}
		// p - n
		idx := g.castIndexToI64(right, e.Right, info)
		neg := g.entry.NewSub(constant.NewInt(types.I64, 0), idx)
		return g.entry.NewGetElementPtr(g.llvmType(elem), left, neg)

	case "==", "!=", "<", "<=", ">", ">=":
		var pred enum.IPred
		switch e.Operator {
		case "==":
			pred = enum.IPredEQ
		case "!=":
			pred = enum.IPredNE
		case "<":
			pred = enum.IPredULT
		case "<=":
			pred = enum.IPredULE
		case ">":
			pred = enum.IPredUGT
		case ">=":
			pred = enum.IPredUGE
		}
		return g.entry.NewICmp(pred, left, right)
	}

	g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "unexpected pointer op %q", e.Operator)
	return constant.NewUndef(types.Void)
}

// castIndexToI64 widens the index to i64, using zext for unsigned
// types and sext for signed ones. GEP treats the index as signed, so
// unsigned indices must be zero-extended explicitly.
func (g *Gen) castIndexToI64(v value.Value, e ast.Expression, info *typechecker.Info) value.Value {
	if v.Type().Equal(types.I64) {
		return v
	}
	it, ok := v.Type().(*types.IntType)
	if !ok {
		return v
	}
	if it.BitSize > 64 {
		return g.entry.NewTrunc(v, types.I64)
	}
	b := typechecker.UnderlyingBasic(info.TypeOf(e))
	if b != nil && b.Kind == typechecker.KindUint {
		return g.entry.NewZExt(v, types.I64)
	}
	return g.entry.NewSExt(v, types.I64)
}

// genComparison generates a binary comparison between numbers.
func (g *Gen) genComparison(e *ast.BinaryExpression, left, right value.Value, basic *typechecker.Basic) value.Value {
	if basic.IsFloat() {
		var pred enum.FPred
		switch e.Operator {
		case "<":
			pred = enum.FPredOLT
		case "<=":
			pred = enum.FPredOLE
		case ">":
			pred = enum.FPredOGT
		case ">=":
			pred = enum.FPredOGE
		case "==":
			pred = enum.FPredOEQ
		case "!=":
			pred = enum.FPredUNE
		}
		return g.entry.NewFCmp(pred, left, right)
	}

	var pred enum.IPred
	switch e.Operator {
	case "==":
		pred = enum.IPredEQ
	case "!=":
		pred = enum.IPredNE
	}

	if basic.Kind == typechecker.KindUint {
		switch e.Operator {
		case "<":
			pred = enum.IPredULT
		case "<=":
			pred = enum.IPredULE
		case ">":
			pred = enum.IPredUGT
		case ">=":
			pred = enum.IPredUGE
		}
	} else {
		switch e.Operator {
		case "<":
			pred = enum.IPredSLT
		case "<=":
			pred = enum.IPredSLE
		case ">":
			pred = enum.IPredSGT
		case ">=":
			pred = enum.IPredSGE
		}
	}

	return g.entry.NewICmp(pred, left, right)
}

// genLogical emits short-circuit && and ||. The result is a phi node
// selecting between the short-circuit constant and the right operand.
func (g *Gen) genLogical(e *ast.BinaryExpression, info *typechecker.Info) value.Value {
	isAnd := e.Operator == "&&"

	left := g.genExpr(e.Left, info)
	lhsBlock := g.entry

	rhsBlock := g.cur.NewBlock("logical.rhs")
	doneBlock := g.cur.NewBlock("logical.done")

	if isAnd {
		lhsBlock.NewCondBr(left, rhsBlock, doneBlock)
	} else {
		lhsBlock.NewCondBr(left, doneBlock, rhsBlock)
	}

	g.entry = rhsBlock
	right := g.genExpr(e.Right, info)
	rhsExit := g.entry
	rhsExit.NewBr(doneBlock)

	g.entry = doneBlock
	shortCircuitVal := constant.NewBool(!isAnd)
	return doneBlock.NewPhi(
		ir.NewIncoming(shortCircuitVal, lhsBlock),
		ir.NewIncoming(right, rhsExit),
	)
}

// genUnary emits a prefix unary operation.
func (g *Gen) genUnary(e *ast.UnaryExpression, info *typechecker.Info) value.Value {
	switch e.Operator {
	case "&":
		return g.genAddressOf(e, info)

	case "*":
		return g.genDeref(e, info)

	case "+":
		return g.genExpr(e.Operand, info)

	case "-":
		if lit, ok := e.Operand.(*ast.IntegerExpression); ok {
			if it, ok := g.llvmType(info.TypeOf(e)).(*types.IntType); ok {
				if c, err := constant.NewIntFromString(it, "-"+lit.Value); err == nil {
					return c
				}
			}
		}
		operand := g.genExpr(e.Operand, info)
		if b := typechecker.UnderlyingBasic(info.TypeOf(e)); b != nil && b.IsFloat() {
			return g.entry.NewFNeg(operand)
		}
		zero := constant.NewZeroInitializer(operand.Type())
		return g.entry.NewSub(zero, operand)

	case "~":
		operand := g.genExpr(e.Operand, info)
		it, ok := operand.Type().(*types.IntType)
		if !ok {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(),
				"bitwise not on non-integer type %v", operand.Type())
			return constant.NewUndef(types.Void)
		}
		return g.entry.NewXor(operand, constant.NewInt(it, -1))

	case "!":
		operand := g.genExpr(e.Operand, info)
		return g.entry.NewXor(operand, constant.NewBool(true))
	}

	g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "unknown unary operator %q", e.Operator)
	return constant.NewUndef(types.Void)
}

// genAddressOf emits "&x" / "&*p".
func (g *Gen) genAddressOf(e *ast.UnaryExpression, info *typechecker.Info) value.Value {
	// &*p = p
	if inner, ok := e.Operand.(*ast.UnaryExpression); ok && inner.Operator == "*" {
		return g.genExpr(inner.Operand, info)
	}

	word, ok := e.Operand.(*ast.WordExpression)
	if !ok {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "address-of on non-lvalue")
		return constant.NewUndef(types.Void)
	}

	sym := info.Referenced(word)
	if sym == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no symbol for %q", word.Name)
		return constant.NewUndef(types.Void)
	}

	ptr := g.storage[sym]
	if ptr == nil {
		g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "no storage for %q", word.Name)
		return constant.NewUndef(types.Void)
	}
	return ptr
}

// genDeref emits "*p": a load of the pointee type.
func (g *Gen) genDeref(e *ast.UnaryExpression, info *typechecker.Info) value.Value {
	ptr := g.genExpr(e.Operand, info)
	t := info.TypeOf(e)
	return g.entry.NewLoad(g.llvmType(t), ptr)
}

// convertValue converts v from type from to type to using LLVM casts.
// The behavior is the same as the original convertValue.
func (g *Gen) convertValue(v value.Value, from, to typechecker.Type, span diag.Span) value.Value {
	if typechecker.Identical(from, to) {
		return v
	}

	fromBasic := typechecker.UnderlyingBasic(from)
	toBasic := typechecker.UnderlyingBasic(to)
	if fromBasic == nil || toBasic == nil {
		g.ctx.ErrorfAt(
			diag.KindInternal, span,
			"cannot convert %v to %v", from, to,
		)
		return constant.NewUndef(types.Void)
	}

	fromLT := g.llvmType(fromBasic)
	toLT := g.llvmType(toBasic)

	if fromLT.Equal(toLT) {
		return v
	}

	if fromBasic.Kind == typechecker.KindBool && toBasic.IsInteger() {
		return g.entry.NewZExt(v, toLT)
	}

	if fromBasic.Kind == typechecker.KindBool && toBasic.IsFloat() {
		return g.entry.NewUIToFP(v, toLT)
	}

	if fromBasic.IsInteger() && toBasic.Kind == typechecker.KindBool {
		return g.entry.NewICmp(enum.IPredNE, v, constant.NewZeroInitializer(fromLT))
	}

	if fromBasic.IsFloat() && toBasic.Kind == typechecker.KindBool {
		ft := fromLT.(*types.FloatType)
		return g.entry.NewFCmp(enum.FPredUNE, v, constant.NewFloat(ft, 0))
	}

	if fromBasic.IsInteger() && toBasic.IsInteger() {
		fromIt := fromLT.(*types.IntType)
		toIt := toLT.(*types.IntType)
		switch {
		case fromIt.BitSize > toIt.BitSize:
			return g.entry.NewTrunc(v, toLT)
		case fromIt.BitSize < toIt.BitSize:
			if fromBasic.Kind == typechecker.KindUint {
				return g.entry.NewZExt(v, toLT)
			}
			return g.entry.NewSExt(v, toLT)
		}
	}

	if fromBasic.IsInteger() && toBasic.IsFloat() {
		if fromBasic.Kind == typechecker.KindUint {
			return g.entry.NewUIToFP(v, toLT)
		}
		return g.entry.NewSIToFP(v, toLT)
	}

	if fromBasic.IsFloat() && toBasic.IsInteger() {
		if toBasic.Kind == typechecker.KindUint {
			return g.entry.NewFPToUI(v, toLT)
		}
		return g.entry.NewFPToSI(v, toLT)
	}

	if fromBasic.IsFloat() && toBasic.IsFloat() {
		switch {
		case toBasic.Bits > fromBasic.Bits:
			return g.entry.NewFPExt(v, toLT)
		case toBasic.Bits < fromBasic.Bits:
			return g.entry.NewFPTrunc(v, toLT)
		}
	}

	g.ctx.ErrorfAt(diag.KindInternal, span, "cannot convert %s to %s", from, to)
	return constant.NewUndef(types.Void)
}
