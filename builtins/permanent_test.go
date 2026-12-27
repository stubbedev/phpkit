package builtins_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
)

const (
	permanentNames  = "stubs/permanent.txt"
	deprecatedNames = "stubs/deprecated.txt"
	unknownSuffix   = "_"
	errDeprecated   = "%s: found %t since %s, with a letter more %t"
	errPermanent    = "%s: found %t, with a letter more %t"
)

func TestDeprecatedNamesAreFound(t *testing.T) {
	text, err := os.ReadFile(deprecatedNames)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(text)) {
		entry := strings.Fields(line)
		kind, name, want := entry[0], entry[1], entry[2]
		since, found := builtins.DeprecatedSince(kind, name)
		_, longer := builtins.DeprecatedSince(kind, name+unknownSuffix)
		if !found || since.String() != want || longer {
			t.Errorf(errDeprecated, strings.TrimSpace(line), found, since, longer)
		}
	}
}

func TestPermanentNamesAreFound(t *testing.T) {
	text, err := os.ReadFile(permanentNames)
	if err != nil {
		t.Fatal(err)
	}
	permanent := map[string]func(string) bool{
		builtins.KindClass: builtins.PermanentClass, builtins.KindFunction: builtins.PermanentFunction, builtins.KindConstant: builtins.PermanentConstant,
	}
	for line := range strings.Lines(string(text)) {
		entry := strings.Fields(line)
		kind, name := entry[0], entry[1]
		found, longer := permanent[kind](name), permanent[kind](name+unknownSuffix)
		if !found || longer {
			t.Errorf(errPermanent, strings.TrimSpace(line), found, longer)
		}
	}
}
