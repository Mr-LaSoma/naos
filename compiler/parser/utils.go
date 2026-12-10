package parser

import (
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
