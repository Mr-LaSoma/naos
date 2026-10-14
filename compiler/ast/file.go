package ast

import "github.com/Mr-LaSoma/naos-scuola/diag"

// File is the AST root, this contains information about the file
// and the declarations in it.
// NOTE: this will be passed to the typechecker to get a TypedFile
type File struct {
	Path         string
	Declarations []Declaration
	Span         diag.Span
}
