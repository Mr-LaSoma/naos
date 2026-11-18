package ast

import (
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// CheckedFile is the Checked AST root, this contains information about the file
// and the declarations in it.
// NOTE: this already checked by the Typechecker, so this can be converted into a LLVM Ir
type CheckedFile struct {
	Path         string
	Declarations []Declaration
	Span         diag.Span
}

func (f *CheckedFile) String() string {
	var sb strings.Builder
	for i, d := range f.Declarations {
		sb.WriteString(d.String())
		if i != len(f.Declarations)-1 {
			sb.WriteRune('\n')
		}
	}
	return sb.String()
}
