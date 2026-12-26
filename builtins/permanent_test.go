package builtins_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/token"
)

const (
	permanentNames = "stubs/permanent.txt"
	kindConstant   = "constant"
	unknownSuffix  = "_"
	errPermanent   = "%s: found %t, with a letter more %t"
)

func TestPermanentNamesAreFound(t *testing.T) {
	text, err := os.ReadFile(permanentNames)
	if err != nil {
		t.Fatal(err)
	}
	permanent := map[string]func(string) bool{
		token.TextClass: builtins.PermanentClass, token.TextFunction: builtins.PermanentFunction, kindConstant: builtins.PermanentConstant,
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
