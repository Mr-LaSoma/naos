package ast

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// VarDeclaration is the AST Declaration for variable declaration.
// in the tree-sitter grammar is called "var_declaration".
type VarDeclaration struct {
	Name  string
	Type  Type
	Value Expression
	Span_ diag.Span
}

// implementations

func (d *VarDeclaration) Span() diag.Span { return d.Span_ }
func (d *VarDeclaration) Declaration()    {}
func (d *VarDeclaration) Statement()      {} // this should implement statement interface to be used inside a body
func (d *VarDeclaration) String() string {
	return fmt.Sprintf(
		"var %s %s = %s;",
		d.Name, d.Type.String(), d.Value.String(),
	)
}

// ConstDeclaration is the AST Declaration for const declaration.
// in the tree-sitter grammar is called "const_declaration"
type ConstDeclaration struct {
	Name  string
	Type  Type
	Value Expression
	Span_ diag.Span
}

// implementations

func (d *ConstDeclaration) Span() diag.Span { return d.Span_ }
func (d *ConstDeclaration) Declaration()    {}
func (d *ConstDeclaration) Statement()      {} // this should implement statement interface to be used inside a body
func (d *ConstDeclaration) String() string {
	return fmt.Sprintf(
		"const %s %s = %s;",
		d.Name, d.Type.String(), d.Value.String(),
	)
}

// TypeDeclaration is the AST Declaration for a type declaration.
// in the tree-sitter grammar is called "type_declaration".
//
// There are two forms:
//   - Alias:   `type A = T;`  A is another name for T (same type)
//   - NewType: `type B :: T;` B is a distinct type built on T
type TypeDeclaration struct {
	Name  string
	Type  Type
	Alias bool // true for `=`, false for `::`
	Span_ diag.Span
}

// implementations

func (d *TypeDeclaration) Span() diag.Span { return d.Span_ }
func (d *TypeDeclaration) Declaration()    {}
func (d *TypeDeclaration) String() string {
	op := "<="
	if d.Alias {
		op = "<-"
	}
	return fmt.Sprintf("type %s %s %s;", d.Name, op, d.Type.String())
}

// FunctionParameter is the AST Node for function
// parameters, this could be used as a simple struct,
// but we decided to implement the Node interface anyway
type FunctionParameter struct {
	Name    string
	Type    Type
	IsConst bool
	Span_   diag.Span
}

// implementations

func (p *FunctionParameter) Span() diag.Span { return p.Span_ }

func (p *FunctionParameter) String() string {
	prefix := ""
	if p.IsConst {
		prefix = "const "
	}
	return fmt.Sprintf("%s%s %s", prefix, p.Name, p.Type.String())
}

// FunctionDeclaration is the AST Declaration used for
// function declaration in Naos, in tree-sitter the grammar is
// "function_declaration"
//
// NOTE: function can or can not have a body for the @builtin
// instruction that will be implemented later
type FunctionDeclaration struct {
	Name        string
	Parameters  []*FunctionParameter
	ReturnType  Type
	Body        *BodyBlock
	Annotations []*Annotation
	Span_       diag.Span
}

// implementations

func (d *FunctionDeclaration) Span() diag.Span { return d.Span_ }
func (d *FunctionDeclaration) Declaration()    {}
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
	Name  string
	Args  map[string]string
	Span_ diag.Span
}

func (a *Annotation) Span() diag.Span { return a.Span_ }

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
