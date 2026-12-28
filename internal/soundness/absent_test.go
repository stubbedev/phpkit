package soundness

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	absentScript    = "testdata/absent.php"
	permanentScript = "testdata/permanent.php"
	permanentGolden = "../../builtins/stubs/permanent.txt"
	errPermanent    = "asking %v for the names it always has: %v"
	absentGolden    = "testdata/absent.txt"
	absentFunction  = "function"
	absentClass     = "class"
	absentMethod    = "method"
	absentConstant  = "constant"
	symbolLine      = "%s\t%s\n"
	errAbsent       = "asking %v for the builtins it lacks: %v"
)

// TestEveryBuiltinIsPresent lists what the stubs declare and PHP lacks, so that
// an extension missing from the image shows up instead of leaving its builtins
// unchecked.
func TestEveryBuiltinIsPresent(t *testing.T) {
	php := phpref.ImagePHP(t)
	args := append(slices.Clone(php.Command[1:]), iniFlag, iniPath, settingFlag, disabledSetting(t), absentScript)
	cmd := exec.Command(php.Command[0], args...)
	cmd.Stdin = strings.NewReader(builtinSymbols(t, php.Version))
	absent, err := cmd.Output()
	if err != nil {
		t.Fatalf(errAbsent, php.Command, err)
	}
	golden.Check(t, absentGolden, string(absent))
}

// TestPermanentBuiltins keeps the names that no build of PHP lacks up to date.
func TestPermanentBuiltins(t *testing.T) {
	php := phpref.ImagePHP(t)
	names, err := exec.Command(php.Command[0], append(slices.Clone(php.Command[1:]), permanentScript)...).Output()
	if err != nil {
		t.Fatalf(errPermanent, php.Command, err)
	}
	golden.Check(t, permanentGolden, string(names))
}

func builtinDeclarations(t *testing.T, cb *codex.Codebase) *codex.File {
	t.Helper()
	closure, ok := cb.Class(token.TextClosure)
	if !ok {
		t.Fatalf(errUnknownClass, token.TextClosure)
	}
	return closure.Decl().File()
}

func builtinSymbols(t *testing.T, version token.Version) string {
	t.Helper()
	var b strings.Builder
	declared := builtinDeclarations(t, codextest.NewBuilder(t, nil, version).Codebase)
	for fn := range declared.Functions() {
		fmt.Fprintf(&b, symbolLine, absentFunction, token.ToLowerASCII(fn.Name()))
	}
	for k := range declared.Constants() {
		fmt.Fprintf(&b, symbolLine, absentConstant, k.Name())
	}
	for k := range declared.Classes() {
		fmt.Fprintf(&b, symbolLine, absentClass, k.Name())
		for m := range k.Members(codex.Unnoted{}) {
			if name := k.Name() + token.TextDoubleColon + m.Name(); m.Origin() == codex.Declared {
				switch m.Kind() {
				case symbols.Method:
					fmt.Fprintf(&b, symbolLine, absentMethod, name)
				case symbols.Constant, symbols.Case:
					fmt.Fprintf(&b, symbolLine, absentConstant, name)
				case symbols.Property:
				}
			}
		}
	}
	return b.String()
}
