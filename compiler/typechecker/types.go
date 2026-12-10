package typechecker

import (
	"fmt"
	"math/big"
	"strings"
)

// Type is a semantic type (what the typechecker reasons about), as opposed
// to ast.Type, which is just the syntax the user wrote.
//
// To add a new kind of type (array, struct, ...) create a new struct
// implementing Type and extend Identical, UnderlyingBasic, and (if it
// interacts with conversions) Convertible.
type Type interface {
	String() string
}

// Kind classifies the basic types.
type Kind int

const (
	KindInvalid Kind = iota
	KindVoid
	KindBool
	KindInt
	KindUint
	KindFloat
)

// PlatformBits is the width assumed for the "int" and "uint" types.
const PlatformBits = 64

// Basic is a builtin type. Every builtin is a singleton, so two basic
// types are the same type if and only if the pointers are equal
// (note: "int" and "i64" are two different types).
type Basic struct {
	Name string
	Kind Kind
	Bits int
}

func (b *Basic) String() string  { return b.Name }
func (b *Basic) IsInteger() bool { return b.Kind == KindInt || b.Kind == KindUint }
func (b *Basic) IsFloat() bool   { return b.Kind == KindFloat }
func (b *Basic) IsNumeric() bool { return b.IsInteger() || b.IsFloat() }

// IntRange returns the inclusive [min, max] range of an integer type,
// or nil, nil if the type is not an integer.
func (b *Basic) IntRange() (min, max *big.Int) {
	one := big.NewInt(1)
	switch b.Kind {
	case KindUint:
		max = new(big.Int).Sub(new(big.Int).Lsh(one, uint(b.Bits)), one)
		return big.NewInt(0), max
	case KindInt:
		half := new(big.Int).Lsh(one, uint(b.Bits-1))
		return new(big.Int).Neg(half), new(big.Int).Sub(half, one)
	}
	return nil, nil
}

var (
	// Invalid is the type of anything that already produced an error.
	// Every check involving Invalid is silent, to avoid error cascades.
	Invalid = &Basic{"invalid", KindInvalid, 0}

	Void = &Basic{"void", KindVoid, 0}
	Bool = &Basic{"bool", KindBool, 1}

	I8   = &Basic{"i8", KindInt, 8}
	I16  = &Basic{"i16", KindInt, 16}
	I32  = &Basic{"i32", KindInt, 32}
	I64  = &Basic{"i64", KindInt, 64}
	I128 = &Basic{"i128", KindInt, 128}
	Int  = &Basic{"int", KindInt, PlatformBits}

	U8   = &Basic{"u8", KindUint, 8}
	U16  = &Basic{"u16", KindUint, 16}
	U32  = &Basic{"u32", KindUint, 32}
	U64  = &Basic{"u64", KindUint, 64}
	U128 = &Basic{"u128", KindUint, 128}
	Uint = &Basic{"uint", KindUint, PlatformBits}

	F16 = &Basic{"f16", KindFloat, 16}
	F32 = &Basic{"f32", KindFloat, 32}
	F64 = &Basic{"f64", KindFloat, 64}
)

// BuiltinTypes maps the name used in the source code to the semantic type.
// Must stay in sync with builtin_type in grammar/types.js.
var BuiltinTypes = func() map[string]*Basic {
	m := map[string]*Basic{}
	for _, b := range []*Basic{
		Void, Bool,
		I8, I16, I32, I64, I128, Int,
		U8, U16, U32, U64, U128, Uint,
		F16, F32, F64,
	} {
		m[b.Name] = b
	}
	return m
}()

// Pointer is the type of a pointer, written as "*T" in the source.
// The inner type can be any type, including another Pointer.
type Pointer struct {
	Inner Type
	Const bool
}

func (p *Pointer) String() string {
	if p.Const {
		return "*const " + p.Inner.String()
	}
	return "*" + p.Inner.String()
}

// ArrayPtr is the type of an array pointer, written as "[*]T" in the
// source. It is a distinct type from both "*T" (no arithmetic allowed)
// and "*[N]T" (a pointer to a sized array; taking the address of an
// [N]T gives *[N]T, not [*]T).
type ArrayPtr struct {
	Elem  Type
	Const bool
}

func (a *ArrayPtr) String() string {
	if a.Const {
		return "[*]const " + a.Elem.String()
	}
	return "[*]" + a.Elem.String()
}

// Array is the type of a sized array, written as "[N]T" in the source.
// The array owns its storage inline.
type Array struct {
	Len  int
	Elem Type
}

func (a *Array) String() string {
	return fmt.Sprintf("[%d]%v", a.Len, a.Elem)
}

// NamedType is a user-defined type created with "type B <= T" (new type).
// It is a distinct type from its base T: a value of type B is not
// interchangeable with a value of type T without an explicit conversion.
//
// NOTE: an alias ("type A <- T") does NOT create a NamedType: the symbol
// of A points directly to the resolved type of T, so A and T are the
// same type.
type NamedType struct {
	Name string
	Base Type
}

func (n *NamedType) String() string { return n.Name }

// Signature is the type of a function. It is already a Type so that
// function values / function pointers can be added later for free.
type Signature struct {
	Params []Type
	Result Type
}

func (s *Signature) String() string {
	var sb strings.Builder
	sb.WriteString("fn(")
	for i, p := range s.Params {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}
	sb.WriteString(") -> ")
	sb.WriteString(s.Result.String())
	return sb.String()
}

// Identical reports whether two types are the same type.
func Identical(a, b Type) bool {
	if a == b {
		return true
	}

	switch x := a.(type) {
	case *Signature:
		y, ok := b.(*Signature)
		if !ok || len(x.Params) != len(y.Params) {
			return false
		}
		for i := range x.Params {
			if !Identical(x.Params[i], y.Params[i]) {
				return false
			}
		}
		return Identical(x.Result, y.Result)

	case *Pointer:
		y, ok := b.(*Pointer)
		return ok && x.Const == y.Const && Identical(x.Inner, y.Inner)

	case *ArrayPtr:
		y, ok := b.(*ArrayPtr)
		return ok && x.Const == y.Const && Identical(x.Elem, y.Elem)

	case *Array:
		y, ok := b.(*Array)
		return ok && x.Len == y.Len && Identical(x.Elem, y.Elem)

	case *NamedType:
		y, ok := b.(*NamedType)
		return ok && x.Name == y.Name
	}

	return false
}

// Assignable reports whether a value of type got can be stored where
// type want is expected. Today it is plain identity: this is the single
// place to touch if implicit conversions are ever introduced.
func Assignable(got, want Type) bool {
	if Identical(got, want) {
		return true
	}

	switch g := got.(type) {
	case *Pointer:
		w, ok := want.(*Pointer)
		if !ok || g.Const || !w.Const {
			return false
		}
		return Identical(g.Inner, w.Inner)

	case *ArrayPtr:
		w, ok := want.(*ArrayPtr)
		if !ok || g.Const || !w.Const {
			return false
		}
		return Identical(g.Elem, w.Elem)
	}

	return false
}

// Convertible reports whether a value of type from can be explicitly
// converted to type to with the "T(x)" syntax.
//
// The conversion rules are:
//   - numeric <-> numeric  (e.g. i32 -> i64, f64 -> i32)
//   - bool    -> numeric   (true becomes 1, false becomes 0)
//   - numeric -> bool      (0 becomes false, nonzero becomes true)
//   - bool    -> bool      (identity)
//   - void is never convertible
//   - Invalid propagates (any error was already reported, so we
//     return true to suppress follow-up errors)
//
// Conversions involving pointers, function types, or structs are not
// supported yet. When they are added, extend this function and
// codegen.convertValue together.
func Convertible(from, to Type) bool {
	if from == Invalid || to == Invalid {
		return true
	}

	if from == Void || to == Void {
		return false
	}

	f := UnderlyingBasic(from)
	t := UnderlyingBasic(to)
	if f == nil || t == nil {
		return false
	}

	if f.IsNumeric() && t.IsNumeric() {
		return true
	}
	if f.Kind == KindBool && t.IsNumeric() {
		return true
	}
	if f.IsNumeric() && t.Kind == KindBool {
		return true
	}
	if f.Kind == KindBool && t.Kind == KindBool {
		return true
	}

	return false
}

// UnderlyingBasic unwraps any chain of NamedTypes and returns the
// innermost *Basic, or nil if the type is not (eventually) a Basic.
// This is what makes a NamedType inherit the operators of its base.
func UnderlyingBasic(t Type) *Basic {
	for {
		switch x := t.(type) {
		case *Basic:
			return x
		case *NamedType:
			t = x.Base
		default:
			return nil
		}
	}
}
