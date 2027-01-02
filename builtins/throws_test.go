package builtins_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
)

const (
	throwsNames  = "stubs/throws.txt"
	throwsScript = "testdata/throws.php"
	thrownByAll  = "any"
	warnsOfSome  = "warns"
	neverWarns   = "silent"
	errThrows    = "%s: %v, %t"
)

func TestThrownByFindsWhatIsListed(t *testing.T) {
	text, err := os.ReadFile(throwsNames)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(text)) {
		fields := strings.Fields(line)
		thrown, found := builtins.ThrownBy(strings.ToUpper(fields[0]))
		if _, longer := builtins.ThrownBy(fields[0] + unknownSuffix); !found || longer || thrown.RunsNone != (fields[1] == thrownByAll) || thrown.Quiet != (fields[2] != warnsOfSome) || thrown.Silent != (fields[2] == neverWarns) || (len(thrown.Classes) > 0) != (len(fields) > 3) {
			t.Errorf(errThrows, fields[0], thrown, found)
		}
	}
}

// TestThrowsAreThoseOfPHP calls the functions of the PHP of the image with many arguments, in a
// directory of its own, as some of them write files.
func TestThrowsAreThoseOfPHP(t *testing.T) {
	php := phpref.ImagePHP(t)
	script, err := filepath.Abs(throwsScript)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(php.Command[0], append(php.Command[1:len(php.Command):len(php.Command)], script)...)
	cmd.Dir = t.TempDir()
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	golden.Check(t, throwsNames, string(out))
}
