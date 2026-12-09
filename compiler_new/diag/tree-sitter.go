package diag

import (
	ts "github.com/tree-sitter/go-tree-sitter"
)

// SpanFromNode converts a tree-sitter node into a Span expressed in
// 1-based line/column coordinates, with columns measured in runes.
//
// Tree-sitter reports positions as (row, column) pairs where the column
// is a **byte** offset from the start of the line, and both values are
// 0-based. This helper bridges the two conventions once, at the
// boundary, so the rest of the compiler only ever deals with
// user-facing rune coordinates.
func SpanFromNode(n *ts.Node, src *Source) Span {
	sp := n.StartPosition()
	ep := n.EndPosition()
	return Span{
		Start: Position{
			Line:   int(sp.Row) + 1,
			Column: src.columnAt(int(sp.Row)+1, int(sp.Column)),
		},
		End: Position{
			Line:   int(ep.Row) + 1,
			Column: src.columnAt(int(ep.Row)+1, int(ep.Column)),
		},
	}
}

// CollectTreeSitterErrors walks the syntax tree rooted at n and appends
// every syntax diagnostic it finds to dst, returning the updated list.
//
// Golden rule: do NOT descend into the children of an ERROR node.
// Once tree-sitter has marked a subtree as ERROR, everything inside it
// is already known to be malformed; recursing would produce a cascade
// of redundant diagnostics for a single real mistake.
//
// MISSING nodes are handled separately because they are zero-width:
// they mark a token that was *expected* but absent (e.g. a missing ';').
// Their span is widened by one rune so the caret stays visible.
func CollectTreeSitterErrors(n *ts.Node, src *Source, dst CompilerErrorList) CompilerErrorList {
	if n == nil {
		return dst
	}

	// Case 1: a token the grammar expected but that the source lacks.
	// Tree-sitter synthesises a zero-width node for it, so we must
	// widen the span ourselves to get a visible caret.
	if n.IsMissing() {
		span := SpanFromNode(n, src)
		if span.End == span.Start {
			span.End.Column = span.Start.Column + 1
		}
		e := NewError(KindTreeSitterMissing, span, src.Name, "missing %s", n.Kind())
		e.Source = src
		dst.Add(e)
		return dst
	}

	// Case 2: an unrecoverable syntax error. Report the outermost
	// ERROR only and stop recursing: any child of this node would
	// just echo the same mistake in a more confusing way.
	if n.IsError() {
		span := SpanFromNode(n, src)
		snippet := string(n.Utf8Text(src.Bytes()))
		if len(snippet) > 40 {
			snippet = snippet[:40] + "…"
		}
		e := NewError(KindTreeSitterGeneric, span, src.Name, "unexpected %q", snippet)
		e.Source = src
		dst.Add(e)
		return dst
	}

	// Case 3: a regular node. Recurse into its children to look for
	// nested ERROR or MISSING nodes further down the tree.
	for i := uint(0); i < n.ChildCount(); i++ {
		dst = CollectTreeSitterErrors(n.Child(i), src, dst)
	}
	return dst
}
