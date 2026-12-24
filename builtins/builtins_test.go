package builtins_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/caseversion"
	"github.com/stubbedev/phpkit/internal/frozentest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	tableCases        = "tables.txt"
	hostConstantCases = "host_constants.txt"
	laterConstants    = "later_constants.txt"
	laterClasses      = "later_classes.txt"
	tableClasses      = "classes"
	tableFunctions    = "functions"
	tableConstants    = "constants"
	coreExtension     = "Core"
	releaseSeparator  = "."
	allErrors         = "E_ALL"
	logUser           = "LOG_USER"
	errStubError      = "PHP %s: %v"
	errHas            = "PHP %s has %s %s: %t, want %t"
	errRelease        = "PHP %s stubs come from PHP %s with %q"
	errTable          = "unknown table %q"
	errHostConstant   = "%s = %v, which differs between hosts"
	errConstantAt     = "PHP %s: %s has a value now: %t, later: %t, want it from PHP %s"
	errClassAt        = "PHP %s: %s comes later: %t, want it from PHP %s"
	errAllErrors      = "E_ALL = %v"
	errKeyword        = "PHP %s: %s is a language construct, not a function"
	errRedeclared     = "PHP %s: the extension stubs declare %s, which Reflection declares"
	errInspectCalls   = "PHP %s: Inspect called its function %d times"
	errDecodedTable   = "PHP %s: the %s of the decoded table differ from those of Table"
	errOtherVersion   = "decoding the table of PHP %s for %s: %v, want %v"
	errInspectTable   = "PHP %s: the %s of the inspected tree differ from those of Table"
)

var tables = map[string]func(*symbols.Table) []string{
	tableClasses:   classes,
	tableFunctions: functions,
	tableConstants: constants,
}

func TestStubsParseCleanly(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		tree, err := parser.Parse(builtins.Source(v), builtins.Syntax)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tree.Errors {
			t.Errorf(errStubError, v, e)
		}
		if err := tree.Close(); err != nil {
			t.Error(err)
		}
	}
}

func namesOf[S interface{ Name() string }](seq func(func(S) bool)) []string {
	var out []string
	for s := range seq {
		out = append(out, s.Name())
	}
	return out
}

func TestTables(t *testing.T) {
	for _, c := range casefile.Fixed(t, tableCases, 5) {
		what, name, from, to := c[0], c[2], caseversion.Read(t, c[3]), caseversion.Read(t, c[4])
		have, ok := tables[c[1]]
		if !ok {
			t.Fatalf(errTable, c[1])
		}
		for v := token.PHP74; v <= token.Latest; v++ {
			want := v >= from && v <= to
			if got := slices.Contains(have(builtins.Table(v)), name); got != want {
				t.Errorf(errHas, v, what, name, got, want)
			}
		}
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		if !slices.Contains(builtins.Extensions(v), coreExtension) || !strings.HasPrefix(builtins.Release(v), v.String()+releaseSeparator) {
			t.Errorf(errRelease, v, builtins.Release(v), builtins.Extensions(v))
		}
	}
}

func TestInspectSeesTheTreeOfTable(t *testing.T) {
	for _, v := range []token.Version{token.PHP74, token.Latest} {
		calls := 0
		builtins.Inspect(v, func(tree *ast.File, src string, resolved *names.Table) {
			calls++
			got := symbols.Build(tree, src, resolved)
			for what, list := range tables {
				if !slices.Equal(list(got), list(builtins.Table(v))) {
					t.Errorf(errInspectTable, v, what)
				}
			}
		})
		if calls != 1 {
			t.Errorf(errInspectCalls, v, calls)
		}
	}
}

func TestDecodedTableIsTheOneEncoded(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		var buf bytes.Buffer
		if err := builtins.EncodeTable(&buf, v); err != nil {
			t.Fatal(err)
		}
		data := frozentest.Copy(t, buf.Bytes())
		decoded, err := builtins.DecodeTable(data, v)
		if err != nil {
			t.Fatal(err)
		}
		for what, list := range tables {
			if decoded.Version() != v || !slices.Equal(list(decoded), list(builtins.Table(v))) {
				t.Errorf(errDecodedTable, v, what)
			}
		}
		if other := v - 1; v > token.PHP74 {
			if _, err := builtins.DecodeTable(data, other); !errors.Is(err, symbols.ErrStale) {
				t.Errorf(errOtherVersion, v, other, err, symbols.ErrStale)
			}
		}
	}
}

func TestHostConstantsHaveNoValue(t *testing.T) {
	hostConstants := casefile.Strings(t, hostConstantCases)
	for c := range builtins.Table(token.Latest).Constants() {
		switch {
		case slices.Contains(hostConstants, c.Name()):
			if len(c.Parts()) != 1 || c.Parts()[0].Text != builtins.UnknownDefault {
				t.Errorf(errHostConstant, c.Name(), c.Parts())
			}
		case c.Name() == allErrors:
			if len(c.Parts()) != 1 || c.Parts()[0].Text == builtins.UnknownDefault {
				t.Errorf(errAllErrors, c.Parts())
			}
		}
	}
}

func TestLaterConstant(t *testing.T) {
	for _, c := range casefile.Fixed(t, laterConstants, 2) {
		name, from := c[0], caseversion.Read(t, c[1])
		for v := token.PHP74; v <= token.Latest; v++ {
			_, now := builtins.Constant(v, name)
			_, later := builtins.LaterConstant(v, name)
			if now != (v >= from) || later == now {
				t.Errorf(errConstantAt, v, name, now, later, from)
			}
		}
	}
}

func TestLaterClass(t *testing.T) {
	for _, c := range casefile.Fixed(t, laterClasses, 2) {
		name, from := c[0], caseversion.Read(t, c[1])
		for v := token.PHP74; v <= token.Latest; v++ {
			if later := builtins.LaterClass(v, name); later != (v < from) {
				t.Errorf(errClassAt, v, name, later, from)
			}
		}
	}
}

func TestKeywordsAreNotFunctions(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, keyword := range []string{token.TextExit, token.TextDie} {
			if slices.Contains(functions(builtins.Table(v)), keyword) {
				t.Errorf(errKeyword, v, keyword)
			}
		}
	}
}

func TestExtensionsDeclareOnlyWhatReflectionLacks(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		reflection := builtins.Reflection(v)
		own, err := symbols.Parse(reflection, builtins.Syntax)
		if err != nil {
			t.Fatal(err)
		}
		declared := map[string]bool{}
		for _, name := range slices.Concat(classes(own), functions(own), constants(own)) {
			declared[strings.ToLower(name)] = true
		}
		all := builtins.Table(v)
		for _, s := range slices.Concat(extensionNames(all.Classes(), reflection), extensionNames(all.Functions(), reflection), extensionNames(all.Constants(), reflection)) {
			if declared[strings.ToLower(s)] {
				t.Errorf(errRedeclared, v, s)
			}
		}
	}
}

func extensionNames[S interface {
	Name() string
	Span() ast.Span
}](seq func(func(S) bool), reflection string) []string {
	var out []string
	for s := range seq {
		if int(s.Span().Start) >= len(reflection) {
			out = append(out, s.Name())
		}
	}
	return out
}

func classes(t *symbols.Table) []string   { return namesOf(t.Classes()) }
func functions(t *symbols.Table) []string { return namesOf(t.Functions()) }
func constants(t *symbols.Table) []string { return namesOf(t.Constants()) }
