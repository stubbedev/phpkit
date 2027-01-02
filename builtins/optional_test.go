package builtins_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	optionalNames = "stubs/optional.txt"
	errOptional   = "%s: optional %t, with a letter more %t"
	errUnlisted   = "%s is optional %t, and declared by extensions alone %t"
)

func TestOptionalFunctionsAreFound(t *testing.T) {
	text, err := os.ReadFile(optionalNames)
	if err != nil {
		t.Fatal(err)
	}
	for name := range strings.FieldsSeq(string(text)) {
		if found, longer := builtins.OptionalFunction(name), builtins.OptionalFunction(name+unknownSuffix); !found || longer {
			t.Errorf(errOptional, name, found, longer)
		}
	}
}

// TestOptionalFunctionsAreUpToDate holds the list against the stubs that it was made from.
func TestOptionalFunctionsAreUpToDate(t *testing.T) {
	reflected := map[string]bool{}
	for v := range token.Latest + 1 {
		own, err := symbols.Parse(builtins.Reflection(v), builtins.Syntax)
		if err != nil {
			t.Fatal(err)
		}
		for f := range own.Functions() {
			reflected[token.ToLowerASCII(f.Name())] = true
		}
	}
	for v := range token.Latest + 1 {
		for f := range builtins.Table(v).Functions() {
			name := token.ToLowerASCII(f.Name())
			if optional := builtins.OptionalFunction(name); optional == reflected[name] {
				t.Errorf(errUnlisted, name, optional, !reflected[name])
			}
		}
	}
}
