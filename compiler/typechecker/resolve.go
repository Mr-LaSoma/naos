package typechecker

import "github.com/Mr-LaSoma/naos-scuola/ast"

// resolveType converts a syntactic type into a semantic one.
//
// It returns nil for ast.InferredType (":=" without a type) and Invalid
// (after reporting an error) when the type can't be resolved.
func (c *Checker) resolveType(t ast.Type) Type {
	switch t := t.(type) {
	case *ast.InferredType:
		return nil

	case *ast.BuiltinType:
		if b, ok := BuiltinTypes[t.Name]; ok {
			return b
		}
		c.internalf(t.Span(), "unknown builtin type %q", t.Name)
		return Invalid

	case *ast.WordType:
		sym := c.scope.Lookup(t.Name)
		if sym == nil || sym.Kind != SymType {
			c.errorf(t.Span(), "unknown type %q", t.Name)
			return Invalid
		}
		return sym.Type

	case *ast.PointerType:
		inner := c.resolveType(t.Inner)
		if inner == Invalid {
			return Invalid
		}
		if inner == Void {
			c.errorf(t.Span(), "cannot form a pointer to void")
			return Invalid
		}
		return &Pointer{Inner: inner, Const: t.Const}

	case *ast.ArrayPtrType:
		elem := c.resolveStorageType(t.Elem)
		if elem == Invalid {
			return Invalid
		}
		return &ArrayPtr{Elem: elem, Const: t.Const}

	case *ast.ArrayType:
		elem := c.resolveStorageType(t.Elem)
		if elem == Invalid {
			return Invalid
		}
		return &Array{Len: t.Len, Elem: elem}

	case *ast.FunctionType:
		params := make([]Type, 0, len(t.Params))
		for _, pt := range t.Params {
			r := c.resolveStorageType(pt)
			if r == Invalid {
				return Invalid
			}
			params = append(params, r)
		}
		result := c.resolveType(t.Result)
		if result == Invalid {
			return Invalid
		}
		return &Signature{Params: params, Result: result}
	}

	c.internalf(t.Span(), "unexpected type node %T", t)
	return Invalid
}

// resolveStorageType is resolveType for types of things that occupy
// memory (variables, constants, parameters): void is not allowed there.
func (c *Checker) resolveStorageType(t ast.Type) Type {
	r := c.resolveType(t)
	if r == Void {
		c.errorf(t.Span(), "cannot declare a variable or parameter of type void")
		return Invalid
	}
	return r
}
