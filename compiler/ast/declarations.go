package ast

import (
	"fmt"
	"strings"
)

// VarDeclaration is the AST node for a variable declaration.
type VarDeclaration struct {
	Meta
	Name  string
	Type  Type
	Value Expression
}

func (d *VarDeclaration) Declaration() {}
func (d *VarDeclaration) Statement()   {}
func (d *VarDeclaration) String() string {
	return fmt.Sprintf("var %s %s = %s;", d.Name, d.Type.String(), d.Value.String())
}

// ConstDeclaration is the AST node for a constant declaration.
type ConstDeclaration struct {
	Meta
	Name  string
	Type  Type
	Value Expression
}

func (d *ConstDeclaration) Declaration() {}
func (d *ConstDeclaration) Statement()   {}
func (d *ConstDeclaration) String() string {
	return fmt.Sprintf("const %s %s = %s;", d.Name, d.Type.String(), d.Value.String())
}

// TypeDeclaration is the AST node for a type declaration.
//
// The two forms are:
//   - Alias   ("type A <- T"): A is another name for T (same type).
//   - NewType ("type B <= T"): B is a distinct type built on T.
type TypeDeclaration struct {
	Meta
	Name  string
	Type  Type
	Alias bool // true for "<-", false for "<="
}

func (d *TypeDeclaration) Declaration() {}
func (d *TypeDeclaration) String() string {
	op := "<="
	if d.Alias {
		op = "<-"
	}
	return fmt.Sprintf("type %s %s %s;", d.Name, op, d.Type.String())
}

// FunctionParameter is the AST node for a function parameter.
type FunctionParameter struct {
	Meta
	Name    string
	Type    Type
	IsConst bool
	Default Expression
}

func (p *FunctionParameter) String() string {
	prefix := ""
	if p.IsConst {
		prefix = "const "
	}

	def := ""
	if p.Default != nil {
		def = " <- " + p.Default.String()
	}
	return fmt.Sprintf("%s%s %s%s", prefix, p.Name, p.Type.String(), def)
}

// FunctionDeclaration is the AST node for a function declaration.
//
// Every function has a body: annotations (which used to enable the
// bodyless form) have been removed from the language.
type FunctionDeclaration struct {
	Meta
	Name       string
	Parameters []*FunctionParameter
	ReturnType Type
	Body       *BodyBlock
}

func (d *FunctionDeclaration) Declaration() {}
func (d *FunctionDeclaration) String() string {
	var sb strings.Builder
	for i, p := range d.Parameters {
		if i != 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(p.String())
	}

	bodyStr := "<no body>"
	if d.Body != nil {
		bodyStr = d.Body.String()
	}

	return fmt.Sprintf(
		"fn %s(%s) -> %s %s",
		d.Name, sb.String(),
		d.ReturnType.String(), bodyStr,
	)
}

// ExternDeclaration is the AST node for an extern function declaration.
//
// It has no body: the function is only declared in LLVM and its
// implementation comes from a C object / library that must be linked
// with a `link` directive.
//
// CName is optional: when empty, Name is used as the LLVM/C symbol.
type ExternDeclaration struct {
	Meta
	CName      string
	Name       string
	Parameters []*FunctionParameter
	ReturnType Type
}

func (d *ExternDeclaration) Declaration() {}
func (d *ExternDeclaration) String() string {
	var sb strings.Builder
	for i, p := range d.Parameters {
		if i != 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(p.String())
	}
	cname := ""
	if d.CName != "" {
		cname = fmt.Sprintf("%q ", d.CName)
	}
	return fmt.Sprintf(
		"extern %sfn %s(%s) -> %s;",
		cname, d.Name, sb.String(), d.ReturnType.String(),
	)
}

type LinkKind int

const (
	// LinkFile is `link "file.ext";`: the path must have a supported
	// extension (validated by the parser).
	LinkFile LinkKind = iota

	// LinkFileForced is `link file "path";`: no extension check, the
	// path is passed to the linker as-is.
	LinkFileForced

	// LinkPath is `link path "dir";`: adds a library search directory
	// (clang -L<dir>).
	LinkPath

	// LinkFlags is `link flag ["f1", "f2"];`: passes flags to the
	// linker driver (clang).
	LinkFlags
)

// LinkDeclaration is the AST node for a link directive.
//
// Only the field matching Kind is meaningful:
//
//	LinkFile, LinkFileForced -> File
//	LinkPath                 -> Path
//	LinkFlags                -> Flags
type LinkDeclaration struct {
	Meta
	Kind  LinkKind
	File  string
	Path  string
	Flags []string
}

func (d *LinkDeclaration) Declaration() {}

func (d *LinkDeclaration) String() string {
	switch d.Kind {
	case LinkFile:
		return fmt.Sprintf("link %q;", d.File)
	case LinkFileForced:
		return fmt.Sprintf("link file %q;", d.File)
	case LinkPath:
		return fmt.Sprintf("link path %q;", d.Path)
	case LinkFlags:
		var sb strings.Builder
		sb.WriteString("link flag [")
		for i, f := range d.Flags {
			if i != 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(fmt.Sprintf("%q", f))
		}
		sb.WriteString("];")
		return sb.String()
	}
	return "link <unknown>;"
}
