package builtins_test

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	effectlessNames  = "stubs/effectless.txt"
	stubPattern      = "*.stub.php"
	sourceRoot       = "."
	stubSuffix       = ".stub.php"
	stubsOfTests     = "zend_test"
	compiledFunction = `(?m)/\*\*((?:[^*]|\*+[^*/])*)\*+/\s*(?:#\[.*\]\s*)*^function (\w+)\(`
	evaluatedTag     = "@compile-time-eval"
	aliasOf          = `@alias (\w+)`
	errEffectless    = "%s: found %t, with a letter more %t"
)

func TestEffectlessNamesAreFound(t *testing.T) {
	text, err := os.ReadFile(effectlessNames)
	if err != nil {
		t.Fatal(err)
	}
	for name := range strings.FieldsSeq(string(text)) {
		found, longer := builtins.Effectless(strings.ToUpper(name)), builtins.Effectless(name+unknownSuffix)
		if !found || longer {
			t.Errorf(errEffectless, name, found, longer)
		}
	}
}

// TestEffectlessNamesAreThoseOfPHP compares the list with the functions that PHP's source
// marks as ones to evaluate while compiling, and their aliases.
func TestEffectlessNamesAreThoseOfPHP(t *testing.T) {
	root := os.DirFS(phpref.SourceFiles(t, stubPattern))
	declared, alias := regexp.MustCompile(compiledFunction), regexp.MustCompile(aliasOf)
	evaluated, aliases := map[string]bool{}, map[string]string{}
	err := fs.WalkDir(root, sourceRoot, func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, stubSuffix) || strings.Contains(path, stubsOfTests) {
			return err
		}
		text, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		for _, m := range declared.FindAllStringSubmatch(string(text), -1) {
			name := token.ToLowerASCII(m[2])
			if strings.Contains(m[1], evaluatedTag) {
				evaluated[name] = true
			}
			if of := alias.FindStringSubmatch(m[1]); of != nil {
				aliases[name] = token.ToLowerASCII(of[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range evaluated {
		names = append(names, name+token.TextNewline)
	}
	for name, of := range aliases {
		if evaluated[of] && !evaluated[name] {
			names = append(names, name+token.TextNewline)
		}
	}
	slices.Sort(names)
	golden.Check(t, effectlessNames, strings.Join(names, token.TextNone))
}
