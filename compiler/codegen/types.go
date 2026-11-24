package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/llir/llvm/ir/types"
)

var archIntType = types.I64

func (g *Gen) parseGenericType(typ ast.Type, value ast.Expression) types.Type {
	switch typ.(type) {
	case *ast.InferredType:
		panic("inferred type not yet implemeted")
	case *ast.BuiltinType:
		builtin := g.parseBuiltinType(typ.(*ast.BuiltinType))
		if builtin == nil {
			return nil
		}
		return builtin

	case *ast.WordType:
		panic("word type not yet implemented")
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, typ.Span(),
		"unexpected generic type %v", typ,
	)
	return nil
}

func (g *Gen) parseBuiltinType(typ *ast.BuiltinType) types.Type {
	switch typ.Name {
	case "i8", "u8":
		return types.I8
	case "i16", "u16":
		return types.I16
	case "i32", "u32":
		return types.I32
	case "i64", "u64":
		return types.I64
	case "i128", "u128":
		return types.I128
	case "int", "uint":
		return archIntType
	case "f16":
		return types.Half
	case "f32":
		return types.Float
	case "f64":
		return types.Double
	case "bool":
		return types.I1
	case "void":
		return types.Void
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, typ.Span(),
		"unexpected builtin type %v", typ,
	)
	return nil
}
