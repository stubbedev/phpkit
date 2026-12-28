package codex_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/caseversion"
	"github.com/stubbedev/phpkit/internal/frozentest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

const (
	errRedeclaredMember = "PHP %s: %s declares %s twice"
	builtinCases        = "builtins.txt"
	builtinsGolden      = "testdata/builtins.golden"
	digestGolden        = "testdata/builtins_digest.golden"
	lineDigest          = "%s %x\n"
	builtinClass        = "class"
	builtinFunction     = "function"
	deprecatedNames     = "../builtins/stubs/deprecated.txt"
	errNoFunction       = "function %s is not in the codebase"
	errBuiltinsDiffer   = "the decoded builtins differ from the scanned ones"
	errBuiltinKind      = "unknown builtin kind %q"
)

func TestBuiltins(t *testing.T) {
	codebases := map[token.Version]*codex.Codebase{}
	var d description
	for _, c := range casefile.Fixed(t, builtinCases, 3) {
		v := caseversion.Read(t, c[0])
		cb, ok := codebases[v]
		if !ok {
			cb = codex.New(project.New(nil, v), v)
			codebases[v] = cb
		}
		switch kind, name := c[1], c[2]; kind {
		case builtinClass:
			k, ok := cb.Class(name)
			if !ok {
				t.Fatalf(errNoClass, name)
			}
			d.class(k.Decl())
		case builtinFunction:
			fn, ok := cb.Function(name)
			if !ok {
				t.Fatalf(errNoFunction, name)
			}
			d.member(token.TextNone, lineFunction, fn)
		default:
			t.Fatalf(errBuiltinKind, kind)
		}
	}
	golden.Check(t, builtinsGolden, strings.Join(d, token.TextNewline)+token.TextNewline)
}

func TestBuiltinsDigest(t *testing.T) {
	var b strings.Builder
	for v := token.PHP74; v <= token.Latest; v++ {
		decls := describeDecls(codex.Builtins(v))
		fmt.Fprintf(&b, lineDigest, v, sha256.Sum256([]byte(strings.Join(decls, token.TextNewline))))
	}
	golden.Check(t, digestGolden, b.String())
}

// TestDeprecatedSince keeps the builtins a later PHP deprecates up to date.
func TestDeprecatedSince(t *testing.T) {
	var lines []string
	before := map[string]bool{}
	for v := token.PHP74; v <= token.Latest; v++ {
		now := map[string]bool{}
		add := func(kind, name string, doc codex.DocFlags) {
			symbol := builtins.DeprecatedSymbol(kind, name, v)
			key := strings.TrimSuffix(symbol, v.String()+token.TextNewline)
			now[key] = doc&codex.Deprecated != 0
			if was, had := before[key]; had && !was && now[key] {
				lines = append(lines, symbol)
			}
		}
		f := codex.Builtins(v)
		for fn := range f.Functions() {
			add(builtins.KindFunction, fn.Name(), fn.Doc())
		}
		for k := range f.Constants() {
			add(builtins.KindConstant, k.Name(), k.Doc())
		}
		for class := range f.Classes() {
			add(builtins.KindClass, class.Name(), class.Doc())
			for m := range class.Members(codex.Unnoted{}) {
				add(m.Kind().String(), class.Name()+token.TextDoubleColon+m.Name(), m.Doc())
			}
		}
		before = now
	}
	slices.Sort(lines)
	golden.Check(t, deprecatedNames, strings.Join(lines, token.TextNone))
}

func TestDecodedBuiltinsServeACodebase(t *testing.T) {
	var buf bytes.Buffer
	if err := codex.EncodeBuiltins(&buf, token.Latest); err != nil {
		t.Fatal(err)
	}
	data := frozentest.Copy(t, buf.Bytes())
	if _, err := codex.DecodeBuiltins(data, token.PHP80); !errors.Is(err, codex.ErrStale) {
		t.Errorf(errDecodeRejects, caseOtherVersion, err, codex.ErrStale)
	}
	decoded, err := codex.DecodeBuiltins(data, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(describeDecls(decoded), describeDecls(codex.Builtins(token.Latest))) {
		t.Error(errBuiltinsDiffer)
	}
	cb := codex.NewWithBuiltins(project.NewWithBuiltins(nil, builtins.Table(token.Latest)), decoded)
	if k, ok := cb.Class(token.TextStringable); !ok || !cb.Builtin(decoded) || cb.Version() != token.Latest {
		t.Errorf(errNoClass, k.Name())
	}
}

func TestBuiltinsDeclareEachMemberOnce(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		for c := range codex.Builtins(v).Classes() {
			members := slices.Collect(c.Members(codex.Unnoted{}))
			for i, m := range members {
				if slices.ContainsFunc(members[:i], func(have codex.Member) bool {
					return have.Kind() == m.Kind() && m.Kind().CompareName(have.Name(), m.Name()) == 0
				}) {
					t.Errorf(errRedeclaredMember, v, c.Name(), m.Name())
				}
			}
		}
	}
}

const (
	walkAllocRuns = 3
	errWalkAllocs = "walking a file allocates %v times"
)

func TestWalkDoesNotAllocate(t *testing.T) {
	f := codex.Builtins(token.Latest)
	params := 0
	got := testing.AllocsPerRun(walkAllocRuns, func() {
		for c := range f.Classes() {
			for m := range c.Members(codex.Unnoted{}) {
				for range m.Params() {
					params++
				}
			}
		}
	})
	if got != 0 || params == 0 {
		t.Errorf(errWalkAllocs, got)
	}
}
