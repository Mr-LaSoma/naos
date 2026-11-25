package diag

import (
	"os"
	"strings"

	"golang.org/x/term"
)

// ANSI escape codes. Constants so i don't have to spell the
// raw strings in the rest of the package
const (
	ansiReset = "\x1b[0m"
	ansiBold  = "\x1b[1m"
	ansiDim   = "\x1b[2m"

	ansiRed     = "\x1b[31m"
	ansiYellow  = "\x1b[33m"
	ansiBlue    = "\x1b[34m"
	ansiCyan    = "\x1b[36m"
	ansiMagenta = "\x1b[35m"
)

// ColorMode controls whether the Render function emits ANSI colors
type ColorMode int

const (
	// ColorAuto enables colors when the stdout is a TTY (and NO_COLOR is unset)
	ColorAuto ColorMode = iota
	// ColorAlways forces colors on
	ColorAlways
	// ColorNever forces colors off
	ColorNever
)

// colorEnabled reports whether ANSI escape should be emitted,
// based on the mode and on the environment
func colorEnabled(mode ColorMode) bool {
	switch mode {
	case ColorAlways:
		return true
	case ColorNever:
		return false
	}

	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}

	return term.IsTerminal(int(os.Stdout.Fd()))
}

// ModeFromString returns the corrisponding ColorMode
// from the given string, returns always ColorAuto if string
// is invalid.
func ModeFromString(mode string) ColorMode {
	switch strings.ToLower(mode) {
	case "always":
		return ColorAlways
	case "never":
		return ColorNever
	}
	return ColorAuto
}

// paint wraps a given string 's' in the given ANSI codes, or returns it
// untouched if colors are disabled
func paint(enable bool, codes []string, s string) string {
	if !enable || len(codes) == 0 {
		return s
	}

	out := ""
	for _, c := range codes {
		out += c
	}
	return out + s + ansiReset
}

// severityColor maps a Severity to the ANSI codes used for its label
func severityColor(s Severity) []string {
	switch s {
	case SeverityError:
		return []string{ansiBold, ansiRed}
	case SeverityWarning:
		return []string{ansiBold, ansiYellow}
	case SeverityNote:
		return []string{ansiBold, ansiCyan}
	}
	return []string{ansiBold}
}
