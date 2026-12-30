package fixes_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	errWritten = "%s at %d: %q is written %q, which is %q\n%s"
	errParse   = "%s: %v"
)

// TestImporter writes every name of the project at the start and the end of every file, and reads
// back what PHP takes it for. The statements that come before those have no such names.
func TestImporter(t *testing.T) {
	_, s := opened(t)
	declared := map[names.Symbol][]string{}
	s.Read(func(in session.Declarations) {
		for file := range in.Files() {
			for class := range file.Classes() {
				if _, _, anonymous := codex.ParseAnonymousClassName(class.Name()); !anonymous {
					declared[names.Class] = append(declared[names.Class], class.Name())
				}
			}
			for fn := range file.Functions() {
				declared[names.Function] = append(declared[names.Function], fn.Name())
			}
			for c := range file.Constants() {
				declared[names.Constant] = append(declared[names.Constant], c.Name())
			}
		}
	})
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range seen.Tree.Program().Stmts().All() {
			ns, opens := ast.As[ast.Namespace](stmt)
			if stmt.Kind() == ast.KindDeclare || stmt.Kind() == ast.KindUse || opens && !ns.Braced() {
				continue
			}
			at := stmt.Span().End - 1
			importer := fixes.NewImporter(seen, at)
			for of, all := range declared {
				for _, name := range all {
					checkWritten(t, s, path, seen, importer, at, of, name)
				}
			}
		}
	}
}

func checkWritten(t *testing.T, s *session.Session, path string, seen session.Inspection, importer fixes.Importer, at uint32, of names.Symbol, name string) {
	t.Helper()
	var written string
	var imported bool
	s.Read(func(in session.Declarations) { written, imported = importer.Written(in, of, name) })
	src := seen.Src
	if !imported {
		edit := importer.Import(of, name)
		var err error
		if src, err = (ast.TextEdits{edit}).Apply(src); err != nil {
			t.Fatal(err)
		}
		if edit.Span.Start <= at {
			at += uint32(len(edit.Text))
		}
	}
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		t.Fatalf(errParse, path, err)
	}
	defer tree.Close()
	table := names.Resolve(tree, src)
	var got string
	if full, ok := strings.CutPrefix(written, token.TextNamespaceSeparator); ok {
		got = full
	} else if of == names.Class {
		got = table.Class(written, at)
	} else if full, ok := table.Imported(of, written, at); ok {
		got = full
	} else if got = strings.TrimPrefix(table.Namespace(at)+token.TextNamespaceSeparator+written, token.TextNamespaceSeparator); !names.SameName(of, got, name) {
		got = written
	}
	if !names.SameName(of, got, name) {
		t.Errorf(errWritten, path, at, name, written, got, src)
	}
}
