package astv2

import (
	"fmt"
	"strings"
)

// +------------------------+
// | Variables declarations |
// +------------------------+

// commonVariableDeclaration is the common struct for any
// type of variable declarations (both var and const).
//
// NOTE: this is used as a base for both declarations
// and statements
//
// NOTE: this already embeds [EmbeddedNode]
type commonVariableDeclaration struct {
	EmbeddedNode
	Name  string
	Type  Type
	Value Expression
}

func (cvd commonVariableDeclaration) String() string {
	return fmt.Sprintf("%s %s <- %s", cvd.Name, cvd.Type, cvd.Value)
}

// VarDeclaration is the AST [Declaration] that is used
// for var top level declaration in the language.
//
// NOTE: this should handle only top level declarations,
// not statements!
type VarDeclaration struct {
	commonVariableDeclaration
}

func (vd *VarDeclaration) Declaration()   {}
func (vd *VarDeclaration) TSName() string { return "declaration_variable" }
func (vd *VarDeclaration) String() string {
	return "var " + vd.commonVariableDeclaration.String()
}

// ConstDeclaration is the AST [Declaration] that is used
// for const top level declaration in the language.
//
// NOTE: this should handle only top level declarations,
// not statements!
type ConstDeclaration struct {
	commonVariableDeclaration
}

func (cd *ConstDeclaration) Declaration()
func (cd *ConstDeclaration) TSName() string { return "declaration_constant" }
func (cd *ConstDeclaration) String() string {
	return "const " + cd.commonVariableDeclaration.String()
}

// +------------------------+
// | Functions declarations |
// +------------------------+

// FunctionParameter is the AST basic [Node] that is used
// for any named function parameter.
//
// NOTE: this should handle only parameters with names.
type FunctionParameter struct {
	EmbeddedNode
	Name         string
	Type         Type
	IsConst      bool
	DefaultValue Expression
}

func (fp *FunctionParameter) TSName() string { return "declaration_named_function_parameter" }
func (fp *FunctionParameter) String() string {
	prefix := ""
	if fp.IsConst {
		prefix = "const "
	}

	def := ""
	if fp.DefaultValue != nil {
		def = " <- " + fp.DefaultValue.String()
	}
	return fmt.Sprintf("%s%s %s%s", prefix, fp.Name, fp.Type, def)
}

// FunctionDeclaration is the AST [Declaration] that is used
// for any top level function declarations.
//
// NOTE: this is not used for inline functions
// literals, just for top level declarations.
type FunctionDeclaration struct {
	EmbeddedNode
	Name       string
	Parameters []*FunctionParameter
	ReturnType Type
	Body       *BlockStatement
}

func (fd *FunctionDeclaration) Declaration()   {}
func (fd *FunctionDeclaration) TSName() string { return "declaration_normal_function" }
func (fd *FunctionDeclaration) String() string {
	var sb strings.Builder
	for i, p := range fd.Parameters {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}

	return fmt.Sprintf(
		"fn %s(%s) -> %s %s",
		fd.Name, sb.String(),
		fd.ReturnType.String(), fd.Body.String(),
	)
}
