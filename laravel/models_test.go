package laravel_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	modelCases    = "models.txt"
	modelFixture  = "testdata/models/Post.php"
	tableField    = "table"
	fillableField = "fillable"
	guardedField  = "guarded"
	castField     = "cast"
	relationField = "relation"
	noneField     = "none"
	errModels     = "models:\n got %q\nwant %q"
)

func modelRows(class string, m laravel.Model, found bool) [][]string {
	if !found {
		return [][]string{{class, noneField}}
	}
	var rows [][]string
	if m.Table != token.TextNone {
		rows = append(rows, []string{class, tableField, m.Table})
	}
	if m.Fillable != nil {
		rows = append(rows, append([]string{class, fillableField}, m.Fillable...))
	}
	if m.Guarded != nil {
		rows = append(rows, append([]string{class, guardedField}, m.Guarded...))
	}
	for _, attr := range slices.Sorted(maps.Keys(m.Casts)) {
		rows = append(rows, []string{class, castField, attr, m.Casts[attr]})
	}
	for _, r := range m.Relations {
		rows = append(rows, []string{class, relationField, r.Method, r.Kind.String(), r.Related})
	}
	return rows
}

func TestModelOf(t *testing.T) {
	src, err := os.ReadFile(filepath.FromSlash(modelFixture))
	if err != nil {
		t.Fatal(err)
	}
	var got [][]string
	err = phpfile.Inspect(modelFixture, string(src), func(f *phpfile.File) {
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			decl, ok := symbols.ClassDeclOf(n)
			if !ok {
				return true
			}
			class, _ := f.Declared(decl)
			m, found := laravel.ModelOf(f, decl)
			got = append(got, modelRows(class, m, found)...)
			return false
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	want := casefile.Read(t, modelCases)
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf(errModels, got, want)
	}
}
