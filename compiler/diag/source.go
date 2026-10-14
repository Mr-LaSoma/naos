package diag

import (
	"strings"
	"unicode/utf8"
)

// Source is a read-only view over a file's content.
//
// It keeps both the raw bytes (needed by tree-sitter, which works in bytes)
// and the split lines (needed for pretty rendering with carets).
// All positions exposed to the user are 1-based (line and column), in runes.
type Source struct {
	Name string

	// bytes is the normalized content (\r\n -> \n) used by tree-sitter.
	bytes []byte

	// lines is bytes split on '\n'. lines[i] is line i+1.
	lines []string

	// lineStarts[i] is the byte offset where line i+1 begins.
	// Currently unused but handy for future byte<->position lookups.
	lineStarts []int
}

// NewSource normalizes line endings and splits the content into lines.
// Normalizing here means the rest of the code never has to deal with \r\n.
func NewSource(name, content string) *Source {
	b := []byte(strings.ReplaceAll(content, "\r\n", "\n"))
	s := &Source{
		Name:  name,
		bytes: b,
		lines: strings.Split(string(b), "\n"),
	}

	// Precompute byte offsets of each line start.
	s.lineStarts = make([]int, len(s.lines))
	off := 0
	for i, l := range s.lines {
		s.lineStarts[i] = off
		off += len(l) + 1 // +1 accounts for the '\n' separator
	}
	return s
}

// Bytes returns the normalized content. Required by node.Content().
func (s *Source) Bytes() []byte { return s.bytes }

// Line returns the text of line n (1-based).
// The bool is false if n is out of range.
func (s *Source) Line(n int) (string, bool) {
	if n < 1 || n > len(s.lines) {
		return "", false
	}
	return s.lines[n-1], true
}

// columnAt converts a byte-based column (0-based, as tree-sitter reports it)
// into a rune-based column (1-based, as users see it).
//
// This is the fix for the classic "caret is off by N chars on UTF-8" bug:
// tree-sitter counts bytes, humans count characters.
func (s *Source) columnAt(line, byteCol int) int {
	if line < 1 || line > len(s.lines) {
		return byteCol + 1
	}
	lineStr := s.lines[line-1]
	if byteCol > len(lineStr) {
		byteCol = len(lineStr)
	}
	return utf8.RuneCountInString(lineStr[:byteCol]) + 1
}
