package ast

import (
	"fmt"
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
		"var %s: %s = %s;",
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
		"const %s: %s = %s;",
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
	op := "::"
	if d.Alias {
		op = "="
	}
	return fmt.Sprintf("type %s %s %s;", d.Name, op, d.Type.String())
}

// FunctionParameter is the AST Node for function
// parameters, this could be used as a simple struct,
// but we decided to implement the Node interface anyway
type FunctionParameter struct {
	Name  string
	Type  Type
	Span_ diag.Span
}

// implementations

func (p *FunctionParameter) Span() diag.Span { return p.Span_ }

func (p *FunctionParameter) String() string {
	return fmt.Sprintf("%s: %s", p.Name, p.Type.String())
}

// FunctionDeclaration is the AST Declaration used for
// function declaration in Naos, in tree-sitter the grammar is
// "function_declaration"
//
// NOTE: function can or can not have a body for the @builtin
// instruction that will be implemented later
type FunctionDeclaration struct {
	Name       string
	Parameters []*FunctionParameter
	ReturnType Type
	Body       *BodyBlock
	Span_      diag.Span
}

// implementations

func (d *FunctionDeclaration) Span() diag.Span { return d.Span_ }
func (d *FunctionDeclaration) Declaration()    {}
func (d *FunctionDeclaration) String() string {
	var sb strings.Builder
	for i, p := range d.Parameters {
		if i != len(d.Parameters) {
			sb.WriteString("; ")
		}
		sb.WriteString(p.String())
	}

	bodyStr := "---"
	if d.Body != nil {
		bodyStr = d.Body.String()
	}

	return fmt.Sprintf(
		"fn %s(%s) -> %s %s",
		d.Name, sb.String(),
		d.ReturnType.String(), bodyStr,
	)
}
