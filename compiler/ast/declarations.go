package ast

import (
	"fmt"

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
