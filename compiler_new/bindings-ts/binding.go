package bindingsts

// #cgo CFLAGS: -std=c11 -fPIC
// #include "../tree-sitter/src/parser.c"
// #if __has_include("../tree-sitter/src/scanner.c")
// #include "../tree-sitter/src/scanner.c"
// #endif
import "C"

import (
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Get the tree-sitter naos language
func Naos() *ts.Language {
	return ts.NewLanguage(unsafe.Pointer(C.tree_sitter_naos()))
}
