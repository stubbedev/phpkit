package project_test

import (
	"fmt"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/frozentest"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	lineDeclared      = "%v %v %v %v"
	linePath          = "%s %t"
	errRestored       = "%s: the restored index tells %s, and not %s"
	errRestoredFiles  = "%s: the restored index has %d files, and not %d"
	errUndeclared     = "%s declares %s, which is not found"
	stepRestored      = "restored"
	stepRemoved       = "after removing %s"
	stepAgain         = "after setting %s again"
	stepRestoredAgain = "restored without %s"
)

// declaredIn gives the names that a file of an index declares, and fails for one that the index does not find.
func declaredIn(t *testing.T, x *project.Index, path string, table *symbols.Table) (all []string) {
	t.Helper()
	note := func(name string, found int) {
		if all = append(all, name); found == 0 {
			t.Errorf(errUndeclared, path, name)
		}
	}
	for c := range table.Classes() {
		note(c.Name(), len(x.Classes(c.Name())))
	}
	for i := range table.NumAliases() {
		name := table.AliasAt(i).Name()
		note(name, len(x.Aliases(name)))
	}
	for f := range table.Functions() {
		note(f.Name(), len(x.Functions(f.Name())))
	}
	for c := range table.Constants() {
		note(c.Name(), len(x.Constants(c.Name())))
	}
	return all
}

func answersOf(x *project.Index, names, paths []string) []string {
	lines := make([]string, 0, len(names)+len(paths))
	for _, name := range names {
		lines = append(lines, fmt.Sprintf(lineDeclared, placed(x.Classes(name)), placed(x.Aliases(name)), placed(x.Functions(name)), placed(x.Constants(name))))
	}
	for _, path := range paths {
		_, has := x.Table(path)
		lines = append(lines, fmt.Sprintf(linePath, path, has))
	}
	return lines
}

func placed[S interface{ Name() string }](decls []project.Decl[S]) []string {
	places := make([]string, 0, 2*len(decls))
	for _, d := range decls {
		places = append(places, d.Path, d.Symbol.Name())
	}
	return places
}

// restored gives an index that reads what the other one found where nothing can be written.
func restored(t *testing.T, x *project.Index) *project.Index {
	t.Helper()
	places := x.Places()
	for i, part := range places {
		places[i] = frozentest.Copy(t, part)
	}
	made := project.NewWithBuiltins(nil, x.Builtins())
	made.Restore(x.Files(), x.Len(), places)
	return made
}

func TestRestoredIndexesAnswerAlike(t *testing.T) {
	for _, dir := range []string{appDir, polyfillsDir, wordpressDir, includesDir} {
		t.Run(dir, func(t *testing.T) {
			made, paths := index(t, token.Latest, dir, nil)
			x := restored(t, made)
			var names []string
			for path, table := range made.Files() {
				names = append(names, declaredIn(t, x, path, table)...)
			}
			check := func(what string, got *project.Index, names []string) {
				t.Helper()
				lines, want := answersOf(got, names, paths), answersOf(made, names, paths)
				for i := range want {
					if lines[i] != want[i] {
						t.Fatalf(errRestored, what, lines[i], want[i])
					}
				}
				if got.Len() != made.Len() {
					t.Fatalf(errRestoredFiles, what, got.Len(), made.Len())
				}
			}
			check(stepRestored, x, append(declaredIn(t, x, builtins.Path, x.Builtins()), names...))
			for _, path := range paths {
				table, _ := made.Table(path)
				made.Remove(path)
				x.Remove(path)
				check(fmt.Sprintf(stepRemoved, path), x, names)
				check(fmt.Sprintf(stepRestoredAgain, path), restored(t, x), names)
				made.Set(path, table)
				x.Set(path, table)
				check(fmt.Sprintf(stepAgain, path), x, names)
			}
			declaredIn(t, x, builtins.Path, x.Builtins())
		})
	}
}
