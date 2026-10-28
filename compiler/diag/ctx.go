package diag

import (
	ts "github.com/tree-sitter/go-tree-sitter"
)

// Ctx is the shared state passed around during a compilation pass.
//
// It bundles the source being analyzed together with the list of
// diagnostics produced so far. This avoids threading `src` and `errs`
// through every function signature, and it guarantees that every
// diagnostic is always attached to the correct source.
//
// A Ctx is intended to be created once per file (or per pass) and
// passed by pointer, so that Add calls accumulate in the same list.
type Ctx struct {
	Src  *Source
	Errs CompilerErrorList
}

// addSpan is the single place where a diagnostic is built and recorded.
//
// Every public *f method funnels through here, so changes to how
// diagnostics are constructed (new fields, severity defaults, source
// attachment) only need to happen once.
func (c *Ctx) addSpan(sev Severity, kind ErrorKind, span Span, format string, args ...any) *CompilerError {
	e := NewError(kind, span, c.Src.Name, format, args...)
	e.Severity = sev
	e.Source = c.Src
	c.Errs.Add(e)
	return e
}

// add is the method used to contruct errors from a tree-sitter Node
func (c *Ctx) add(sev Severity, kind ErrorKind, n *ts.Node, format string, args ...any) *CompilerError {
	return c.addSpan(sev, kind, SpanFromNode(n, c.Src), format, args...)
}

// Errorf records a fatal diagnostic of the given kind at the position
// of node n.
//
// The message is formatted with fmt.Sprintf, so callers use the usual
// printf-style format string and arguments:
//
//	ctx.Errorf(KindSemantic, n, "undefined variable %q", name)
//
// The source is attached automatically, so Render() will produce a
// snippet with a caret without any extra work from the caller.
func (c *Ctx) Errorf(kind ErrorKind, n *ts.Node, format string, args ...any) *CompilerError {
	return c.add(SeverityError, kind, n, format, args...)
}

// Warnf records a non-fatal diagnostic of the given kind at the
// position of node n.
//
// Use it for issues that should be surfaced to the user but that
// should not stop the compilation.
func (c *Ctx) Warnf(kind ErrorKind, n *ts.Node, format string, args ...any) *CompilerError {
	return c.add(SeverityWarning, kind, n, format, args...)
}

// Notef records a note diagnostic of the given kind at the position
// of node n.
//
// Use it for additional context that helps the user understand another
// diagnostic (e.g. "declared here", "previous definition was here").
// Notes never stop the compilation on their own.
func (c *Ctx) Notef(kind ErrorKind, n *ts.Node, format string, args ...any) *CompilerError {
	return c.add(SeverityNote, kind, n, format, args...)
}

// ErrorfAt is like Errorf but takes an already computed Span instead
// of a tree-sitter node. It is what the passes that run on the AST
// (typechecker, ...) use, since AST nodes only carry a Span.
func (c *Ctx) ErrorfAt(kind ErrorKind, span Span, format string, args ...any) *CompilerError {
	return c.addSpan(SeverityError, kind, span, format, args...)
}

// WarnfAt is like Warnf but takes a Span.
func (c *Ctx) WarnfAt(kind ErrorKind, span Span, format string, args ...any) *CompilerError {
	return c.addSpan(SeverityWarning, kind, span, format, args...)
}

// NotefAt is like Notef but takes a Span.
func (c *Ctx) NotefAt(kind ErrorKind, span Span, format string, args ...any) *CompilerError {
	return c.addSpan(SeverityNote, kind, span, format, args...)
}