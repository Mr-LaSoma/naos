package ast

import (
	"fmt"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// BodyBlock is the AST node that contains all type of
// statements inside both function, for loops and ifs.
type BodyBlock struct {
	Statements []Statement
	Span_      diag.Span
}

// implementation

func (b *BodyBlock) Span() diag.Span { return b.Span_ }

func (b *BodyBlock) String() string {
	var sb strings.Builder
	sb.WriteByte('{')
	sb.WriteByte('\n')

	for _, s := range b.Statements {
		sb.WriteByte('\t')
		sb.WriteString(s.String())
		sb.WriteByte('\n')
	}

	sb.WriteByte('}')
	sb.WriteByte('\n')
	return sb.String()
}

// ReturnStatement is the AST Statement for "return_statement"
type ReturnStatement struct {
	Expression Expression
	Span_      diag.Span
}

// implementation

func (s *ReturnStatement) Span() diag.Span { return s.Span_ }
func (s *ReturnStatement) Statement()      {}
func (s *ReturnStatement) String() string {
	exprstr := ""
	if s.Expression != nil {
		exprstr = s.Expression.String()
	}
	return fmt.Sprintf("return %s;", exprstr)
}
