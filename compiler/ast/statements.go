package ast

import (
	"fmt"
	"strings"
)

// BodyBlock contains all the statements of a function, loop or if.
type BodyBlock struct {
	Meta
	Statements []Statement
}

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

// ReturnStatement is a "return" statement.
type ReturnStatement struct {
	Meta
	Expression Expression // may be nil
}

func (s *ReturnStatement) Statement() {}
func (s *ReturnStatement) String() string {
	exprstr := ""
	if s.Expression != nil {
		exprstr = s.Expression.String()
	}
	return fmt.Sprintf("return %s;", exprstr)
}

// AssignmentStatement is an assignment "x <- value;".
type AssignmentStatement struct {
	Meta
	Target Expression
	Value  Expression
}

func (s *AssignmentStatement) Statement() {}
func (s *AssignmentStatement) String() string {
	return fmt.Sprintf("%s <- %s;", s.Target.String(), s.Value.String())
}
