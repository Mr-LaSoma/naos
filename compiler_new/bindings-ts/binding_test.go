package bindingsts

import (
	"testing"
)

func TestCanLoadGrammar(t *testing.T) {
	language := Naos()
	if language == nil {
		t.Errorf("Error loading Naos grammar")
	}
}
