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
func (d *ConstDeclaration) String() string {
	return fmt.Sprintf(
		"const %s: %s = %s;",
		d.Name, d.Type.String(), d.Value.String(),
	)
}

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
