package parserv2

import ts "github.com/tree-sitter/go-tree-sitter"

// isComment reports whether the given [go-tree-sitter.Node] is
// a language comment.
func isComment(n *ts.Node) bool {
	if n == nil {
		return false
	}

	switch n.Kind() {
	case "comment_block", "comment_line":
		return true
	}
	return false
}

// nonCommentChildrens returns given [go-tree-sitter.Node]
// childrens skipping comments.
func nonCommentChildrens(n *ts.Node) []*ts.Node {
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

// nonCommentNamedChildrens returns given [go-tree-sitter.Node]
// named childrens skipping comments.
func nonCommentNamedChildrens(n *ts.Node) []*ts.Node {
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
