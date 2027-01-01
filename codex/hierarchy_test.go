package codex_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	containsCases   = "contains.txt"
	ancestorCases   = "ancestors.txt"
	extendedDir     = "testdata/extended"
	unsetDir        = "testdata/unset"
	unsetCases      = "unset.txt"
	errUnset        = "MayBeUnset(%s) = %t, want %s"
	errAccessed     = "SubclassAccesses(%s) = %t, want %s"
	accessorCases   = "accessors.txt"
	accessorSource  = "accessors.php"
	accessorTimes   = 100
	accessorScale   = 4
	accessorLimit   = 5
	errLooked       = "%d classes look at %d names, %d at %d"
	errLookedAgain  = "asking about %d classes looks at %d names, not at %d"
	extendedCases   = "extended.txt"
	errExtended     = "Extended(%s) = %t, want %s"
	heirsDir        = "testdata/heirs"
	heirsCases      = "heirs.txt"
	errHeirs        = "Heirs(%s) = %d, %t, want %s"
	errHeirsKnown   = "Heirs(%s) is known where classes are supplied"
	subtypesDir     = "testdata/subtypes"
	subtypesCases   = "subtypes.txt"
	noneListed      = "-"
	anonymousListed = "anonymous"
	listSeparator   = ","
	belowDir        = "testdata/below"
	belowCases      = "below.txt"
	errBelow        = "Below(%s) = %s, %t, want %s"
	lineDeclared    = "%s@%s"
	havingCases     = "having.txt"
	errHaving       = "Having(%s) = %s, %t, want %s"
	errSubtypes     = "Subtypes(%s) = %s, %t, want %s"
	errOverrides    = "Overrides(%s, %s) = %s, %t, want %s"
	extendingDir    = "testdata/extending"
	extendingSteps  = "extending.txt"
	extendingAsked  = "extending/asked.txt"
	errExtending    = "%s %s names %v, want %v"
	errMayExtend    = "Extended(%s) = false where classes are supplied"
	ancestorsDir    = "testdata/ancestors"
	returnStart     = "/** @return "
	returnEnd       = " */"
	yes             = "yes"
	errContains     = "%s contains %s: got %v, want %v"
	errAncestors    = "%s extends %v, want %s"
	errDocType      = "%s: %v"
	heldCases       = "heldmembers.txt"
	heldSource      = "heldmembers.php"
	heldTimes       = 100
	heldScale       = 4
	heldLimit       = 5
	errHeld         = "%d heirs hold %d members, %d hold %d"
	aliasedDir      = "testdata/aliasedmembers"
	aliasedCases    = "aliasedmembers.txt"
	errAliased      = "%s has %s as %v, want %v"
	errListed       = "%s lists %s as %v, but finds %v"
	hiddenDir       = "testdata/hiddenmembers"
	hiddenCases     = "hiddenmembers.txt"
	errHidden       = "%s of %s has %s, want %s"
	manyCases       = "manyancestors.txt"
	manyTimes       = 400
	manyLooked      = 4
	errLooks        = "finding %d ancestors looks at %d"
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

// TestAliasedMembers asks for methods that use statements rename, also by way of other traits and
// in classes that hold only what their parents lack.
func TestAliasedMembers(t *testing.T) {
	cb, _ := codebase(t, aliasedDir)
	seen := func(look codex.Lookup) []string {
		return []string{look.Name(), look.Visibility().String(), strconv.FormatBool(look.Final()), look.Declaring().Name() + token.TextDoubleColon + look.Member().Name()}
	}
	for _, c := range casefile.Fixed(t, aliasedCases, 6) {
		k, _ := cb.Class(c[0])
		look, _ := k.Method(c[1])
		if got := seen(look); !slices.Equal(got, c[2:]) {
			t.Errorf(errAliased, c[0], c[1], got, c[2:])
		}
		for listed := range k.Members() {
			if found, _ := k.Member(listed.Member().Kind(), listed.Name()); found != listed {
				t.Errorf(errListed, c[0], listed.Name(), seen(listed), seen(found))
			}
		}
	}
}

// TestHiddenClassInheritsNothingOfItsOwnName has a class that extends one which extends another
// class of the same name.
func TestHiddenClassInheritsNothingOfItsOwnName(t *testing.T) {
	cb, files := codextest.Load(t, hiddenDir)
	for _, c := range casefile.Fixed(t, hiddenCases, 3) {
		for _, f := range files {
			for class := range f.Scan.Classes() {
				if filepath.Base(f.Path) != c[0] || class.Name() != c[1] {
					continue
				}
				var methods []string
				for look := range cb.Declared(class).Members() {
					if look.Member().Kind() == symbols.Method {
						methods = append(methods, look.Name())
					}
				}
				if got := strings.Join(methods, listSeparator); got != c[2] {
					t.Errorf(errHidden, c[1], c[0], got, c[2])
				}
			}
		}
	}
}

func TestUnsetProperties(t *testing.T) {
	cb, _ := codebase(t, unsetDir)
	for _, c := range casefile.Fixed(t, unsetCases, 4) {
		if got := cb.MayBeUnset(c[0], c[1]); got != casefile.Bool(t, c[2]) {
			t.Errorf(errUnset, c[1], got, c[2])
		}
		if got := cb.SubclassAccesses(c[0]); got != casefile.Bool(t, c[3]) {
			t.Errorf(errAccessed, c[0], got, c[3])
		}
	}
}

// TestAccessorsAreFoundOnce has more and more classes with a __get(), which are gone through
// once however often it is asked about any of them.
func TestAccessorsAreFoundOnce(t *testing.T) {
	for _, c := range casefile.Fixed(t, accessorCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			looked := func(classes int) int {
				w, declared := newWorkspace(), map[string]bool{}
				w.set(t, accessorSource, casefile.Repeated(c[1], c[2], classes), declared)
				once := w.cb.AccessorsLooked()
				for name := range declared {
					if !w.cb.SubclassAccesses(name) {
						t.Errorf(errAccessed, name, false, yes)
					}
				}
				if again := w.cb.AccessorsLooked(); again != once {
					t.Errorf(errLookedAgain, classes, again, once)
				}
				return once
			}
			few, many := looked(accessorTimes), looked(accessorScale*accessorTimes)
			if few < accessorTimes || many > accessorLimit*few {
				t.Errorf(errLooked, accessorTimes, few, accessorScale*accessorTimes, many)
			}
		})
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

func TestHeirs(t *testing.T) {
	cb, _ := codebase(t, heirsDir)
	for _, c := range casefile.Fixed(t, heirsCases, 2) {
		if got, known := cb.Heirs(c[0]); !known || strconv.Itoa(got) != c[1] {
			t.Errorf(errHeirs, c[0], got, known, c[1])
		}
	}
}

func TestHeirsAreNotKnownWhereClassesAreSupplied(t *testing.T) {
	w := newWorkspace()
	w.cb.SupplyClasses(func(string) (string, string, bool) { return token.TextNone, token.TextNone, false })
	for _, c := range casefile.Fixed(t, heirsCases, 2) {
		if _, known := w.cb.Heirs(c[0]); known {
			t.Errorf(errHeirsKnown, c[0])
		}
	}
}

func listedNames(names []string) string {
	if len(names) == 0 {
		return noneListed
	}
	return strings.Join(names, listSeparator)
}

func listedClasses(classes []codex.Class) string {
	var names []string
	for _, k := range classes {
		names = append(names, listedName(k.Name()))
	}
	return listedNames(names)
}

func TestBelow(t *testing.T) {
	cb, _ := codebase(t, belowDir)
	for _, c := range casefile.Fixed(t, belowCases, 2) {
		below, all := cb.Below(c[0])
		var declared []string
		for _, k := range below {
			declared = append(declared, fmt.Sprintf(lineDeclared, listedName(k.Name()), filepath.Base(k.File().Path())))
		}
		if got := listedNames(declared); got != c[1] || !all {
			t.Errorf(errBelow, c[0], got, all, c[1])
		}
	}
}

func TestHaving(t *testing.T) {
	cb, _ := codebase(t, subtypesDir)
	for _, c := range casefile.Fixed(t, havingCases, 2) {
		classes, all := cb.Having(c[0])
		if got := listedClasses(classes); got != c[1] || !all {
			t.Errorf(errHaving, c[0], got, all, c[1])
		}
	}
}

func TestSubtypesAndOverrides(t *testing.T) {
	cb, _ := codebase(t, subtypesDir)
	for _, c := range casefile.Fixed(t, subtypesCases, 4) {
		subtypes, all := cb.Subtypes(c[0])
		if got := listedClasses(subtypes); got != c[2] || !all {
			t.Errorf(errSubtypes, c[0], got, all, c[2])
		}
		var by []string
		overrides, all := cb.Overrides(c[0], symbols.Method, c[1])
		for _, look := range overrides {
			by = append(by, listedName(look.Declaring().Name()))
		}
		if got := listedNames(by); got != c[3] || !all {
			t.Errorf(errOverrides, c[0], c[1], got, all, c[3])
		}
	}
}

func listedName(class string) string {
	if _, _, ok := codex.ParseAnonymousClassName(class); ok {
		return anonymousListed
	}
	return class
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

// TestAncestorsAreFoundByName has classes with many ancestors, of which each is found without
// looking at the others.
func TestAncestorsAreFoundByName(t *testing.T) {
	for _, c := range casefile.Fixed(t, manyCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			b := codextest.NewBuilder(t, nil, token.PHP84)
			for class := range b.Add(heldSource, casefile.Repeated(c[1], c[2], manyTimes)).Scan.Classes() {
				if looked, held := b.Codebase.Declared(class).AncestorsLooked(); looked > manyLooked*max(held, manyTimes) {
					t.Errorf(errLooks, held, looked)
				}
			}
		})
	}
}

// TestHeirsHoldWhatTheyAdd has many classes that inherit as many members, which only the class
// that declares them keeps.
func TestHeirsHoldWhatTheyAdd(t *testing.T) {
	for _, c := range casefile.Fixed(t, heldCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			held := func(times int) int {
				b := codextest.NewBuilder(t, nil, token.PHP84)
				n := 0
				for class := range b.Add(heldSource, casefile.Repeated(c[1], c[2], times)).Scan.Classes() {
					n += b.Codebase.Declared(class).MembersHeld()
				}
				return n
			}
			few, many := held(heldTimes), held(heldScale*heldTimes)
			if few < heldTimes || many > heldLimit*few {
				t.Errorf(errHeld, heldTimes, few, heldScale*heldTimes, many)
			}
		})
	}
}
