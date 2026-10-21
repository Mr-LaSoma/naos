package ast

import (
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

type BodyBlock struct {
	Statements []Statement
	Span_      diag.Span
}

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
