package astv2

import "strings"

// BlockStatement is the AST [Statement] that contains all
// other statements inside of a function.
type BlockStatement struct {
	EmbeddedNode
	Statements []Statement
}

func (bs *BlockStatement) Statement()     {}
func (bs *BlockStatement) TSName() string { return "statement_block" }
func (bs *BlockStatement) String() string {
	var sb strings.Builder
	sb.WriteString("{\n")
	for i, s := range bs.Statements {
		sb.WriteRune('\t')
		if i != 0 {
			sb.WriteRune(';')
		}
		sb.WriteString(s.String())
		sb.WriteRune('\n')
	}
	sb.WriteString("}\n")
	return sb.String()
}
