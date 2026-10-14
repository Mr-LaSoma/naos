package diag

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// +-----------------+
// | Kind & Severity |
// +-----------------+

// ErrorKind identifies which stage of the compilation pipeline
// produced a given error. It is used for filtering, grouping and
// for deciding how the error should be presented to the user.
type ErrorKind int

const (
	// KindTreeSitterGeneric is used when a tree-sitter node reports
	// true from Node.IsError(): the parser encountered something it
	// could not match against the grammar.
	KindTreeSitterGeneric ErrorKind = iota

	// KindTreeSitterMissing is used when a tree-sitter node reports
	// true from Node.IsMissing(): the parser had to synthesize a
	// zero-width node to keep the tree valid (e.g. a missing ';').
	KindTreeSitterMissing

	// KindInternal is used on generic unexpected errors
	// mostly when you expect a pointer to be something
	// but you get a nil ptr
	KindInternal

	// KindSementic is used on generic semantic errors
	// mostly when you get an invalid expression from tree-sitter ast
	KindSemantic

	// KindUnknown is used when you get unexpected errors
	// or some errors you thought they are impossible
	KindUnknown

	// KindSyntax is used on syntax errors, like field
	// missing and non logic errors
	KindSyntax
)

// kindNames maps each ErrorKind to a short, human-readable label.
// A map (instead of a slice) is used so that adding a new kind
// in the middle of the const block cannot silently break the lookup.
var kindNames = map[ErrorKind]string{
	KindTreeSitterGeneric: "tree-sitter generic",
	KindTreeSitterMissing: "tree-sitter missing",
	KindInternal:          "internal",
	KindSemantic:          "semantic",
	KindUnknown:           "unknown",
}

// String implements fmt.Stringer for ErrorKind.
// It never panics: unknown kinds fall back to "unknown".
func (k ErrorKind) String() string {
	if s, ok := kindNames[k]; ok {
		return s
	}
	return "unknown"
}

// Severity classifies how serious a diagnostic is.
// It is independent from ErrorKind: a semantic error can be a warning,
// and a tree-sitter issue can be a note, depending on the context.
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityNote
)

// String implements fmt.Stringer for Severity.
func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	case SeverityNote:
		return "note"
	}
	return "unknown"
}

// +-----------------+
// | Position & Span |
// +-----------------+

// Position is a single point inside a source file.
// Both Line and Column are 1-based, and Column is measured in runes
// (not bytes) so that it matches what the user sees in an editor.
type Position struct {
	Line   int
	Column int
}

// Span is a half-open range [Start, End) inside a source file.
// An End equal to the zero value means the span is point-like
// (a single position) rather than a range.
type Span struct {
	Start Position
	End   Position
}

// +---------------+
// | CompilerError |
// +---------------+

// CompilerError is a single diagnostic produced by the compiler.
// It carries both machine-readable data (Kind, Severity, Span) and
// user-facing data (Msg, Source) so the same value can be logged,
// serialized to JSON, or rendered with a caret for the terminal.
type CompilerError struct {
	Kind     ErrorKind // which stage produced the error
	Severity Severity  // how serious the diagnostic is
	Span     Span      // where the error is, in 1-based rune coordinates
	File     string    // path of the file the error belongs to
	Msg      string    // short, one-line description
	Source   *Source   // optional: enables the caret rendering in Render
	Err      error     // optional: underlying cause, for errors.Is/As
}

// Error implements the builtin error interface.
//
// The output is intentionally short and stable so that it can be
// parsed by tools (linters, IDEs, CI). Its format is:
//
//	"[severity] file:line:col: msg"
//
// For a rich, human-oriented representation (with a code snippet and
// a caret), use Render instead.
func (e *CompilerError) Error() string {
	pos := ""
	if e.File != "" {
		pos = e.File
		if e.Span.Start.Line > 0 {
			pos = fmt.Sprintf("%s:%d:%d", pos, e.Span.Start.Line, e.Span.Start.Column)
		}
		pos += ": "
	}
	return fmt.Sprintf("%s%s: %s", pos, e.Severity, e.Msg)
}

// Unwrap exposes the underlying error so that errors.Is and errors.As
// can inspect it even when the diagnostic has been wrapped in a
// CompilerError (e.g. an os.ErrNotExist behind a KindIO error).
func (e *CompilerError) Unwrap() error { return e.Err }

// caretPrefix returns a string with the same visual width as the first
// col-1 runes of line. Tabs are kept as tabs so the terminal expands them
// the same way it does in the source line; every other rune becomes a space.
func caretPrefix(line string, col int) string {
	var b strings.Builder
	i := 0
	for _, r := range line {
		if i >= col-1 {
			break
		}
		if r == '\t' {
			b.WriteRune('\t')
		} else {
			b.WriteRune(' ')
		}
		i++
	}
	return b.String()
}

// Render returns a multi-line, human-oriented representation of the
// diagnostic, including the offending source line and a caret that
// underlines the span.
//
// If mode enables colors (see ColorMode), the severity label, the
// location arrow and the caret are tinted; the source line itself is
// left untouched so it stays readable on any background.
func (e *CompilerError) Render(mode ColorMode) string {
	on := colorEnabled(mode)
	var b strings.Builder

	// Header: "severity: message"
	sev := paint(on, severityColor(e.Severity), e.Severity.String())
	fmt.Fprintf(&b, "%s: %s\n", sev, e.Msg)

	if e.File != "" {
		arrow := paint(on, []string{ansiDim}, "-->")
		loc := paint(on, []string{ansiBold}, fmt.Sprintf(
			"%s:%d:%d", e.File, e.Span.Start.Line, e.Span.Start.Column,
		))
		fmt.Fprintf(&b, "  %s %s\n", arrow, loc)
	}

	if e.Source != nil && e.Span.Start.Line > 0 {
		if line, ok := e.Source.Line(e.Span.Start.Line); ok {
			gutter := fmt.Sprintf("%d", e.Span.Start.Line)
			pad := strings.Repeat(" ", len(gutter))

			// "   |" is dimmed so it visually recedes.
			pipe := paint(on, []string{ansiDim}, "|")

			fmt.Fprintf(&b, "%s %s\n", pad, pipe)
			fmt.Fprintf(&b, "%s %s %s\n", paint(on, []string{ansiDim}, gutter), pipe, line)

			col := e.Span.Start.Column
			if col < 1 {
				col = 1
			}
			width := 1
			if e.Span.End.Line == e.Span.Start.Line && e.Span.End.Column > e.Span.Start.Column {
				width = e.Span.End.Column - e.Span.Start.Column
			}
			caret := paint(on, severityColor(e.Severity),
				strings.Repeat("^", width))
			prefix := caretPrefix(line, col)
			fmt.Fprintf(&b, "%s %s %s%s\n",
				pad, pipe, prefix, caret,
			)
		}
	}

	if e.Err != nil {
		cause := paint(on, []string{ansiDim}, "caused by:")
		fmt.Fprintf(&b, "  %s %v\n", cause, e.Err)
	}
	return b.String()
}

// +--------------+
// | Constructors |
// +--------------+

// NewError builds a CompilerError with SeverityError.
// The message is formatted with fmt.Sprintf, so callers can pass
// a printf-style format string and its arguments.
func NewError(kind ErrorKind, span Span, file, format string, args ...any) *CompilerError {
	return &CompilerError{
		Kind:     kind,
		Severity: SeverityError,
		Span:     span,
		File:     file,
		Msg:      fmt.Sprintf(format, args...),
	}
}

// Wrap builds a CompilerError that also carries an underlying error,
// preserving it for errors.Is / errors.As while still presenting a
// user-friendly message.
func Wrap(err error, kind ErrorKind, span Span, file, format string, args ...any) *CompilerError {
	return &CompilerError{
		Kind:     kind,
		Severity: SeverityError,
		Span:     span,
		File:     file,
		Msg:      fmt.Sprintf(format, args...),
		Err:      err,
	}
}

// WrapMsg builds a CompilerError from an already-formatted message.
// Unlike Wrap, it does not interpret the message as a format string,
// so it is safe to pass arbitrary user-facing text.
func WrapMsg(err error, kind ErrorKind, span Span, file, msg string) *CompilerError {
	return &CompilerError{
		Kind:     kind,
		Severity: SeverityError,
		Span:     span,
		File:     file,
		Msg:      msg,
		Err:      err,
	}
}

// +-------------------+
// | CompilerErrorList |
// +-------------------+

// CompilerErrorList is a slice of diagnostics collected during a pass.
// It implements error so a compilation pass can report several issues
// at once instead of stopping at the first one. A nil/empty list is
// considered "no error" by AsError.
type CompilerErrorList []*CompilerError

// Add appends a diagnostic to the list.
// It takes a pointer receiver so the slice can grow in place.
func (l *CompilerErrorList) Add(err *CompilerError) { *l = append(*l, err) }

// Error implements the builtin error interface by joining every
// diagnostic's short representation, one per line.
func (l CompilerErrorList) Error() string {
	var b strings.Builder
	for i, e := range l {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(e.Error())
	}
	return b.String()
}

// AsError returns the list itself as an error, or nil when empty.
// This is the idiomatic way for a pass to return either "no errors"
// or "here are all the errors I found".
func (l CompilerErrorList) AsError() error {
	if len(l) == 0 {
		return nil
	}
	return l
}

// Is reports whether any diagnostic in the list matches target,
// allowing errors.Is(err, someSentinel) to work on a whole list.
func (l CompilerErrorList) Is(target error) bool {
	for _, e := range l {
		if errors.Is(e, target) {
			return true
		}
	}
	return false
}

// Sort orders the list in place so that the most severe diagnostic
// come first. Ties are broken by severity, then file, then line and then column.
func (l CompilerErrorList) Sort() {
	sort.SliceStable(l, func(i, j int) bool {
		a, b := l[i], l[j]

		if ra, rb := int(a.Severity), int(b.Severity); ra != rb {
			return ra > rb
		}
		if a.File != b.File {
			return a.File > b.File
		}
		if a.Span.Start.Line != b.Span.Start.Line {
			return a.Span.Start.Line > b.Span.Start.Line
		}
		return a.Span.Start.Column > b.Span.Start.Column
	})
}
