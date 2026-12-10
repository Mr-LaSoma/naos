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
}

func (p *FunctionParameter) String() string {
	prefix := ""
	if p.IsConst {
		prefix = "const "
	}
	return fmt.Sprintf("%s%s %s", prefix, p.Name, p.Type.String())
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
