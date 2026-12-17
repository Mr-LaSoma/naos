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
	embeddedNode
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

// +--------------------+
// | Types declarations |
// +--------------------+

// TypeDeclaration is the AST [Declaration] used to
// handle type declarations.
//
// NOTE: this handles both alias and new types declarations
type TypeDeclaration struct {
	embeddedNode
	Name  string
	Type  Type
	Alias bool
}

func (td *TypeDeclaration) Declaration() {}
func (td *TypeDeclaration) TSName() string {
	if td.Alias {
		return "declaration_alias_type"
	}
	return "declaration_new_type"
}

func (td *TypeDeclaration) String() string {
	op := "<="
	if td.Alias {
		op = "<-"
	}
	return fmt.Sprintf("type %s %s %v;", td.Name, op, td.Type)
}

// +------------------------+
// | Functions declarations |
// +------------------------+

// FunctionParameter is the AST basic [Node] that is used
// for any named function parameter.
//
// NOTE: this should handle only parameters with names.
type FunctionParameter struct {
	embeddedNode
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
	embeddedNode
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

// ExternDeclaration is the AST [Declaration] to define
// an function defined in an external file ('CName').
type ExternDeclaration struct {
	embeddedNode
	EName      string
	Name       string
	Parameters []*FunctionParameter
	ReturnType Type
}

func (ed *ExternDeclaration) Declaration()   {}
func (ed *ExternDeclaration) TSName() string { return "declaration_extern_function" }
func (ed *ExternDeclaration) String() string {
	var sb strings.Builder
	for i, p := range ed.Parameters {
		if i != 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(p.String())
	}
	ename := ""
	if ed.EName != "" {
		ename = fmt.Sprintf("%q ", ed.EName)
	}
	return fmt.Sprintf(
		"extern %sfn %s(%s) -> %s;",
		ename, ed.Name, sb.String(), ed.ReturnType.String(),
	)
}

// +----------------------+
// | Linking declarations |
// +----------------------+

// LinkDeclType separates the different [LinkDeclaration]s
// in different usage and utilities, this is used to unite
// the different [Declaration]s.
type LinkDeclType int

const (
	LinkFile LinkDeclType = iota
	LinkFileForce
	LinkPath
	LinkFlags
)

// LinkDeclaration is the AST [Declaration] used
// to handle all of different link declarations and instructions
// inside the code.
type LinkDeclaration struct {
	embeddedNode
	Kind  LinkDeclType
	File  string
	Path  string
	Flags []string
}

func (ld *LinkDeclaration) Declaration() {}
func (ld *LinkDeclaration) TSName() string {
	switch ld.Kind {
	case LinkFile:
		return "declaration_link_file_directive"
	case LinkFileForce:
		return "declaration_link_force_file_directive"
	case LinkPath:
		return "declaration_link_path_directive"
	case LinkFlags:
		return "declaration_link_flags_directive"
	}
	panic("invalid link declaration")
}

func (ld *LinkDeclaration) String() string {
	switch ld.Kind {
	case LinkFile:
		return fmt.Sprintf("link %q;", ld.File)
	case LinkFileForce:
		return fmt.Sprintf("link file %q;", ld.File)
	case LinkPath:
		return fmt.Sprintf("link path %q;", ld.Path)
	case LinkFlags:
		var sb strings.Builder
		sb.WriteString("link flag [")
		for i, f := range ld.Flags {
			if i != 0 {
				sb.WriteString(", ")
			}
			fmt.Fprintf(&sb, "%q", f)
		}
		sb.WriteString("];")
		return sb.String()
	}
	panic("invalid link declaration")
}
