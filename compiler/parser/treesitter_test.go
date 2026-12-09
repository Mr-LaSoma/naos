package parser

// Runs `tree-sitter test` inside compiler/tree-sitter/ to verify that
// the grammar still passes every corpus case. The test is skipped when:
//   - go test is run with -short
//   - the tree-sitter CLI is not in PATH
//
// Install the CLI with:
//
//     npm i -g tree-sitter-cli

import (
	"os/exec"
	"testing"
)

func TestTreeSitterCorpus(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping tree-sitter CLI test in -short mode")
	}

	tsBin, err := exec.LookPath("tree-sitter")
	if err != nil {
		t.Skip("tree-sitter CLI not found in PATH; install with `npm i -g tree-sitter-cli`")
	}

	cmd := exec.Command(tsBin, "test")
	cmd.Dir = "../tree-sitter"

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tree-sitter test failed:\n%s\n\nerror: %v", out, err)
	}
	t.Logf("tree-sitter test output:\n%s", out)
}
