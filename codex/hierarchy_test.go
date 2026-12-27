package codex_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	containsCases  = "contains.txt"
	ancestorCases  = "ancestors.txt"
	extendedDir    = "testdata/extended"
	extendedCases  = "extended.txt"
	errExtended    = "Extended(%s) = %t, want %s"
	extendingDir   = "testdata/extending"
	extendingSteps = "extending.txt"
	extendingAsked = "extending/asked.txt"
	errExtending   = "%s %s names %v, want %v"
	errMayExtend   = "Extended(%s) = false where classes are supplied"
	ancestorsDir   = "testdata/ancestors"
	returnStart    = "/** @return "
	returnEnd      = " */"
	yes            = "yes"
	errContains    = "%s contains %s: got %v, want %v"
	errAncestors   = "%s extends %v, want %s"
	errDocType     = "%s: %v"
)

type plainScope struct{}

func (plainScope) Class(name string, _ uint32) string {
	return lexer.TrimLeadingSeparator(name)
}
func (plainScope) Imported(string, uint32) (string, bool) { return token.TextNone, false }
func (plainScope) Template(string) (types.Type, bool)     { return types.Type{}, false }
func (plainScope) Alias(string) (types.Type, bool)        { return types.Type{}, false }
func (plainScope) Self() string                           { return token.TextNone }
func (plainScope) Parent(*types.Arena) (types.Type, bool) { return types.Type{}, false }

func docType(tb testing.TB, a *types.Arena, src string) types.Type {
	tb.Helper()
	comment := returnStart + src + returnEnd
	var d phpdoc.Doc
	d.Parse(comment, ast.Span{End: uint32(len(comment))})
	t, err := a.FromDoc(d.Tags[0].Type, plainScope{})
	if err != nil {
		tb.Fatalf(errDocType, src, err)
	}
	return t
}

func TestContainsThroughTheCodebase(t *testing.T) {
	cb, _ := codebase(t, projectDir)
	checker := types.NewChecker(cb)
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		container, input := docType(t, a, c[0]), docType(t, a, c[1])
		if got, want := checker.Contains(container, input), c[2] == yes; got != want {
			t.Errorf(errContains, container, input, got, want)
		}
	}
}

func TestAncestorsOfAnAliasBeginWithItsClass(t *testing.T) {
	cb, _ := codebase(t, ancestorsDir)
	for _, c := range casefile.Fixed(t, ancestorCases, 2) {
		if got := slices.Collect(cb.Ancestors(c[0])); !slices.Equal(got, strings.Fields(c[1])) {
			t.Errorf(errAncestors, c[0], got, c[1])
		}
	}
}

func TestExtendedBuiltins(t *testing.T) {
	cb, _ := codebase(t, extendedDir)
	for _, c := range casefile.Fixed(t, extendedCases, 2) {
		if got := cb.Extended(c[0]); got != casefile.Bool(t, c[1]) {
			t.Errorf(errExtended, c[0], got, c[1])
		}
	}
}

func TestUpdatesNameTheBuiltinsThatBeginOrCeaseToBeExtended(t *testing.T) {
	w := newWorkspace()
	asked := casefile.Strings(t, extendingAsked)
	for _, step := range casefile.Read(t, extendingSteps) {
		for _, name := range asked {
			w.cb.Class(name)
			w.cb.Extended(name)
		}
		var named []string
		path := filepath.Join(extendingDir, step[1])
		switch step[0] {
		case opSet:
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			named = w.set(t, path, string(src), map[string]bool{})
		case opRemove:
			named = w.remove(path)
		default:
			t.Fatalf(errStep, step[0])
		}
		if want := step[2:]; !slices.Equal(named, want) {
			t.Errorf(errExtending, step[0], step[1], named, want)
		}
	}
}

func TestAnyBuiltinMayBeExtendedWhereClassesAreSupplied(t *testing.T) {
	w := newWorkspace()
	w.cb.SupplyClasses(func(string) (string, string, bool) { return token.TextNone, token.TextNone, false })
	for _, name := range casefile.Strings(t, extendingAsked) {
		if !w.cb.Extended(name) {
			t.Errorf(errMayExtend, name)
		}
	}
}
