package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/types"
)

// llvmType converts a semantic type (the one the typechecker reasons
// about) into the matching LLVM type. It is the single place where the
// semantic -> LLVM type mapping lives.
func (g *Gen) llvmType(t typechecker.Type) types.Type {
	switch t := t.(type) {
	case *typechecker.Basic:
		return g.llvmBasic(t)

	case *typechecker.Pointer:
		return types.NewPointer(g.llvmType(t.Inner))

	case *typechecker.ArrayPtr:
		return types.NewPointer(g.llvmType(t.Elem))

	case *typechecker.Array:
		return types.NewArray(uint64(t.Len), g.llvmType(t.Elem))

	case *typechecker.NamedType:
		// a new type has the same LLVM representation as its base type
		return g.llvmType(t.Base)

	case *typechecker.Signature:
		return types.NewPointer(g.llvmFuncType(t))
	}

	g.ctx.ErrorfAt(diag.KindInternal, diag.Span{}, "unexpected semantic type %v", t)
	return types.Void
}

func (g *Gen) llvmBasic(b *typechecker.Basic) types.Type {
	switch b.Kind {
	case typechecker.KindVoid:
		return types.Void
	case typechecker.KindBool:
		return types.I1
	case typechecker.KindInt:
		switch b.Bits {
		case 8:
			return types.I8
		case 16:
			return types.I16
		case 32:
			return types.I32
		case 64:
			return types.I64
		case 128:
			return types.I128
		}
	case typechecker.KindUint:
		switch b.Bits {
		case 8:
			return types.I8
		case 16:
			return types.I16
		case 32:
			return types.I32
		case 64:
			return types.I64
		case 128:
			return types.I128
		}
	case typechecker.KindFloat:
		switch b.Bits {
		case 16:
			return types.Half
		case 32:
			return types.Float
		case 64:
			return types.Double
		}
	}

	g.ctx.ErrorfAt(diag.KindInternal, diag.Span{}, "unexpected basic type %v", b)
	return types.Void
}

// stringConstant builds an LLVM [N x i8] constant from the bytes of s.
//
// No null terminator is appended: "hi" is [2 x i8] { i8 104, i8 105 }.
func stringConstant(s string) constant.Constant {
	b := []byte(s)
	arrT := types.NewArray(uint64(len(b)), types.I8)
	if len(b) == 0 {
		return constant.NewZeroInitializer(arrT)
	}
	elems := make([]constant.Constant, len(b))
	for i, c := range b {
		// int8(c) yields the signed value whose 8-bit pattern equals c.
		elems[i] = constant.NewInt(types.I8, int64(int8(c)))
	}
	return constant.NewArray(arrT, elems...)
}

// genConstExpr generates a constant for a global initializer. It only
// supports the expressions that are legal in a constant context:
// literals, zero values, and references to other globals.
//
// NOTE: a reference to another global returns the *ir.Global itself
// (LLVM type T*), not a load of it. For a target global of type T* this
// is a compile-time constant; for a target of type T it would be a
// mismatch, and the caller (defineGlobal) would then schedule a runtime
// initializer. This matches the original behaviour.
func (g *Gen) genConstExpr(e ast.Expression, info *typechecker.Info) constant.Constant {
	switch e := e.(type) {
	case *ast.IntegerExpression:
		t, ok := g.llvmType(info.TypeOf(e)).(*types.IntType)
		if !ok {
			return nil
		}
		c, err := constant.NewIntFromString(t, e.Value)
		if err != nil {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "invalid integer literal %q", e.Value)
			return nil
		}
		return c

	case *ast.FloatExpression:
		t, ok := g.llvmType(info.TypeOf(e)).(*types.FloatType)
		if !ok {
			return nil
		}
		c, err := constant.NewFloatFromString(t, e.Value)
		if err != nil {
			g.ctx.ErrorfAt(diag.KindInternal, e.Span(), "invalid float literal %q", e.Value)
			return nil
		}
		return c

	case *ast.BoolExpression:
		return constant.NewBool(e.Value)

	case *ast.StringExpression:
		return stringConstant(e.Value)

	case *ast.ArrayExpression:
		arrT, ok := g.llvmType(info.TypeOf(e)).(*types.ArrayType)
		if !ok {
			return nil
		}
		if len(e.Elements) == 0 {
			return constant.NewZeroInitializer(arrT)
		}
		elems := make([]constant.Constant, len(e.Elements))
		for i, el := range e.Elements {
			c := g.genConstExpr(el, info)
			if c == nil {
				return nil
			}
			elems[i] = c
		}
		return constant.NewArray(arrT, elems...)

	case *ast.WordExpression:
		// a reference to another global variable / constant
		sym := info.Referenced(e)
		if sym == nil {
			return nil
		}
		if gl, ok := g.storage[sym].(*ir.Global); ok {
			return gl
		}
		return nil

	case *ast.ZeroValueExpression:
		return constant.NewZeroInitializer(g.llvmType(info.TypeOf(e)))
	}

	return nil
}

// llvmFuncType is the LLVM type of the function itself (no pointer).
// Used by module.NewFunc and by pointer-to-function types.
func (g *Gen) llvmFuncType(sig *typechecker.Signature) *types.FuncType {
	params := make([]types.Type, len(sig.Params))
	for i, p := range sig.Params {
		params[i] = g.llvmType(p)
	}
	return types.NewFunc(g.llvmType(sig.Result), params...)
}

// typeByteSize returns the byte size of a semantic type, as used by
// pointer subtraction. Assumes 64-bit pointers (PlatformBits == 64).
func typeByteSize(t typechecker.Type) int64 {
	switch tt := t.(type) {
	case *typechecker.Basic:
		switch tt.Kind {
		case typechecker.KindBool:
			return 1
		case typechecker.KindVoid:
			return 0
		case typechecker.KindInt, typechecker.KindUint, typechecker.KindFloat:
			return int64(tt.Bits) / 8
		}
	case *typechecker.Pointer:
		return 8
	case *typechecker.ArrayPtr:
		return 8
	case *typechecker.Array:
		return int64(tt.Len) * typeByteSize(tt.Elem)
	case *typechecker.NamedType:
		return typeByteSize(tt.Base)
	case *typechecker.Signature:
		return 8
	}
	return 1
}
