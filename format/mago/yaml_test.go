package mago

import (
	"errors"
	"os"
	"testing"
)

const (
	aliasesFile = "testdata/aliases.yaml"
	errAliases  = "aliases of aliases give %v"
)

// TestAliasesEnd has a file of a few lines that stands for billions of values.
func TestAliasesEnd(t *testing.T) {
	data, err := os.ReadFile(aliasesFile)
	if err != nil {
		t.Fatal(err)
	}
	var tree map[string]any
	if err := unmarshalYAML(data, &tree); !errors.Is(err, ErrYAML) {
		t.Errorf(errAliases, err)
	}
}
