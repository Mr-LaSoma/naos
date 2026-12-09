package parser

import (
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// isComment reports whether n is a comment node. Comments are declared
// as tree-sitter "extras": they are lexed (so highlights.scm can color
// them) and appear in the parse tree, but they carry no semantic
// meaning and every loop that iterates children must skip them.
func isComment(n *ts.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "line_comment", "block_comment":
		return true
	}
	return false
}

// nonCommentChildren returns n's children, skipping comments.
func nonCommentChildren(n *ts.Node) []*ts.Node {
	var out []*ts.Node
	for i := uint(0); i < n.ChildCount(); i++ {
		c := n.Child(i)
		if c == nil || isComment(c) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// nonCommentNamedChildren returns n's named children, skipping comments.
func nonCommentNamedChildren(n *ts.Node) []*ts.Node {
	var out []*ts.Node
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if c == nil || isComment(c) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// unquote strips the surrounding double quotes from a string_literal
// token and decodes the standard escapes (\" \\ \n \t \r \0).
func unquote(s string) string {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return s
	}
	inner := s[1 : len(s)-1]
	if !strings.Contains(inner, "\\") {
		return inner
	}
	var b strings.Builder
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' && i+1 < len(inner) {
			switch inner[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '0':
				b.WriteByte(0)
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			default:
				b.WriteByte('\\')
				b.WriteByte(inner[i+1])
			}
			i++
			continue
		}
		b.WriteByte(inner[i])
	}
	return b.String()
}
