package discovery_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
)

const (
	loadedMigrationsSource = "testdata/loaded_migrations.php"
	loadedMigrationsGolden = "testdata/loaded_migrations.txt"
	loadedMigrationsRoot   = "/app"
	loadedMigrationsLine   = "%s => %q, known: %t\n"
)

func TestLoadedMigrations(t *testing.T) {
	f, err := phpfile.Open(os.DirFS(token.TextCurrentDir), loadedMigrationsSource)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	var b strings.Builder
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if n.Kind() == ast.KindMethodCall || n.Kind() == ast.KindStaticCall {
			paths, known := discovery.Environment{Root: loadedMigrationsRoot}.LoadedMigrations(f, n)
			for i, path := range paths {
				paths[i] = filepath.ToSlash(path)
			}
			fmt.Fprintf(&b, loadedMigrationsLine, n.Span().Text(f.Src), paths, known)
		}
		return true
	})
	golden.Check(t, loadedMigrationsGolden, b.String())
}
