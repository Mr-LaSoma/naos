package ast

import (
	"fmt"
	"sort"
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
	return fmt.Sprintf("var %s %s <- %s;", d.Name, d.Type.String(), d.Value.String())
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
	return fmt.Sprintf("const %s %s <- %s;", d.Name, d.Type.String(), d.Value.String())
}

// TypeDeclaration is the AST node for a type declaration.
//
// The two forms are:
//   - Alias  ("type A <= T"): A is another name for T (same type).
//   - NewType ("type B <- T"): B is a distinct type built on T.
type TypeDeclaration struct {
	Meta
	Name  string
	Type  Type
	Alias bool // true for "<=", false for "<-"
}

func (d *TypeDeclaration) Declaration() {}
func (d *TypeDeclaration) String() string {
	op := "<-"
	if d.Alias {
		op = "<="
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
// A function may or may not have a body: the bodyless form is used by
// annotations such as @extern.
type FunctionDeclaration struct {
	Meta
	Name        string
	Parameters  []*FunctionParameter
	ReturnType  Type
	Body        *BodyBlock
	Annotations []*Annotation
}

func (d *FunctionDeclaration) Declaration() {}
func (d *FunctionDeclaration) String() string {
	var sbA strings.Builder
	for _, ann := range d.Annotations {
		sbA.WriteString(ann.String())
		sbA.WriteString("\n")
	}

	var sb strings.Builder
	for i, p := range d.Parameters {
		if i != 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(p.String())
	}

	bodyStr := "---"
	if d.Body != nil {
		bodyStr = d.Body.String()
	}

	return fmt.Sprintf(
		"%sfn %s(%s) -> %s %s",
		sbA.String(), d.Name, sb.String(),
		d.ReturnType.String(), bodyStr,
	)
}

// Annotation is a metadata annotation applied to a function,
// written with "@" before it (e.g. "@inline", "@extern(file = \"f.c\")").
type Annotation struct {
	Meta
	Name string
	Args map[string]string
}

func (a *Annotation) String() string {
	if len(a.Args) == 0 {
		return "@" + a.Name
	}
	keys := make([]string, 0, len(a.Args))
	for k := range a.Args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s = %q", k, a.Args[k]))
	}
	return "@" + a.Name + "(" + strings.Join(parts, ", ") + ")"
}
