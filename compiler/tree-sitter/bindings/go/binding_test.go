package tree_sitter_naos_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_naos "github.com/tree-sitter/tree-sitter-naos/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_naos.Language())
	if language == nil {
		t.Errorf("Error loading Naos grammar")
	}
}
