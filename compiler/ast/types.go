package ast

import (
	"fmt"
	"strings"
)

// InferredType is the type of a declaration that has no explicit type
// (":="); it is resolved later by the typechecker.
type InferredType struct{ Meta }

func (t *InferredType) Type()          {}
func (t *InferredType) String() string { return "@inferred" }

// WordType is a type written as an identifier (user defined types).
type WordType struct {
	Meta
	Name string
}

func (t *WordType) Type()          {}
func (t *WordType) String() string { return t.Name }

// BuiltinType is a predefined builtin type.
type BuiltinType struct {
	Meta
	Name string
}

func (t *BuiltinType) Type()          {}
func (t *BuiltinType) String() string { return "@builtin(" + t.Name + ")" }

// PointerType is a pointer type, written as "*T".
type PointerType struct {
	Meta
	Inner Type
	Const bool
}

func (t *PointerType) Type() {}
func (t *PointerType) String() string {
	if t.Const {
		return "*const " + t.Inner.String()
	}
	return "*" + t.Inner.String()
}

// ArrayPtrType is a pointer-to-array-of-unknown-size type, written as
// "[*]T". It is a distinct type from "*T" and from "*[N]T": it exists
// to allow pointer arithmetic.
type ArrayPtrType struct {
	Meta
	Elem  Type
	Const bool
}

func (t *ArrayPtrType) Type() {}
func (t *ArrayPtrType) String() string {
	if t.Const {
		return "[*]const " + t.Elem.String()
	}
	return "[*]" + t.Elem.String()
}

// ArrayType is a sized array type, written as "[N]T".
// N is the number of elements; the array owns its storage inline.
type ArrayType struct {
	Meta
	Len  int
	Elem Type
}

func (t *ArrayType) Type() {}
func (t *ArrayType) String() string {
	return fmt.Sprintf("[%d]%v", t.Len, t.Elem)
}

// FunctionType is a first-class function type: "fn(T1, T2) -> R".
// A value of this type is a pointer to a function.
type FunctionType struct {
	Meta
	Params []Type
	Result Type
}

func (t *FunctionType) Type() {}

func (t *FunctionType) String() string {
	var sb strings.Builder
	sb.WriteString("fn(")
	for i, p := range t.Params {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}
	sb.WriteString(") -> ")
	sb.WriteString(t.Result.String())
	return sb.String()
}
