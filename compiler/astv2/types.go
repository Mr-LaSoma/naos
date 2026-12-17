package astv2

import (
	"fmt"
	"strings"
)

// +----------------+
// | Builtins types |
// +----------------+

// BasicType is the AST [Type] used to
// handle all the builtin types inside the Naos language.
type BasicType struct {
	embeddedNode
	Name string
}

func (bt *BasicType) Type()          {}
func (bt *BasicType) TSName() string { return "type_builtin" }
func (bt *BasicType) String() string { return "@builtin-" + bt.Name }

// +----------------+
// | Inferred types |
// +----------------+

// InferredType is the AST [Type] used to
// handle when a declaration doesn't specify his wanted type,
// so the compiler should inferr it.
type InferredType struct{ embeddedNode }

func (it *InferredType) Type()          {}
func (it *InferredType) TSName() string { return "<none>" }
func (it *InferredType) String() string { return "@inferred" }

// +----------------+
// | Pointers types |
// +----------------+

// PointerType is the AST [Type] used to handle
// simply c like pointers.
type PointerType struct {
	embeddedNode
	ElementType Type
	Const       bool
}

func (pt *PointerType) Type()          {}
func (pt *PointerType) TSName() string { return "type_pointer" }
func (pt *PointerType) String() string {
	if pt.Const {
		return "*const " + pt.ElementType.String()
	}
	return "*" + pt.ElementType.String()
}

// ArrPointerType is the AST [Type] used to handle
// arrpointers.
//
// NOTE: arrpointers are like pointer types but they supports
// pointer arithmetics.
type ArrPointerType struct {
	embeddedNode
	ElementsType Type
	Const        bool
}

func (apt *ArrPointerType) Type()          {}
func (apt *ArrPointerType) TSName() string { return "type_arrpointer" }
func (apt *ArrPointerType) String() string {
	if apt.Const {
		return "[*]const " + apt.ElementsType.String()
	}
	return "[*]" + apt.ElementsType.String()
}

// +--------------+
// | Arrays types |
// +--------------+

// ArrayType is the AST [Type] is used to handle
// sized array types.
//
// NOTE: size of the array must be known at comptime.
type ArrayType struct {
	embeddedNode
	ElementsType Type
	Length       int
}

func (at *ArrayType) Type()          {}
func (at *ArrayType) TSName() string { return "type_array" }
func (at *ArrayType) String() string {
	return fmt.Sprintf("[%d]%v", at.Length, at.ElementsType)
}

// +--------------+
// | Custom types |
// +--------------+

// NamedType is the AST [Type] used to handle
// user created types inside the Language.
//
// NOTE: this handles both alias and new types.
type NamedType struct {
	embeddedNode
	Name string
}

func (nt *NamedType) Type()          {}
func (nt *NamedType) TSName() string { return "literal_identifier" }
func (nt *NamedType) String() string { return nt.Name }

// +----------------+
// | Function types |
// +----------------+

// FunctionType is the AST [Type] used to handle
// function pointers types.
//
// NOTE: this doesn't use the pointer c like syntax.
type FunctionType struct {
	embeddedNode
	ParametersTypes []Type
	ResultType      Type
}

func (ft *FunctionType) Type()          {}
func (ft *FunctionType) TSName() string { return "type_function" }
func (ft *FunctionType) String() string {
	var sb strings.Builder
	sb.WriteString("fn(")
	for i, p := range ft.ParametersTypes {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}
	sb.WriteString(") -> ")
	sb.WriteString(ft.ResultType.String())
	return sb.String()
}
