package laravel_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
	fillableField = "fillable"
	guardedField  = "guarded"
	castField     = "cast"
	methodCast    = "method-cast"
	unreadCast    = "unread-cast"
	firstReturned = "first-returned-cast"
	unreadSuffix  = "-unread"
	partialSuffix = "-partial"
	fieldRead     = "field"
	fieldUnread   = "unread"
	relationField = "relation"
	noneField     = "none"
	errModels     = "models:\n got %q\nwant %q"
)

func modelRows(f *phpfile.File, class string, m laravel.Model, found bool) [][]string {
	if !found {
		return [][]string{{class, noneField}}
	}
	var rows [][]string
	if m.Fillable != nil {
		rows = append(rows, append([]string{class, fillableField}, m.Fillable...))
	}
	if m.Guarded != nil {
		rows = append(rows, append([]string{class, guardedField}, m.Guarded...))
	}
	for _, attr := range slices.Sorted(maps.Keys(m.Casts)) {
		rows = append(rows, []string{class, castField, attr, m.Casts[attr]})
	}
	for _, cast := range m.UnreadCasts {
		rows = append(rows, unreadRow(f, class, unreadCast, cast))
	}
	rows = append(rows, castTableRows(f, class, methodCast, m.MethodCasts)...)
	rows = append(rows, castTableRows(f, class, firstReturned, m.FirstReturnedCasts)...)
	for _, field := range []laravel.ModelField{
		laravel.FieldTable, laravel.FieldPrimaryKey, laravel.FieldKeyType, laravel.FieldIncrementing, laravel.FieldTimestamps,
		laravel.FieldCasts, laravel.FieldCreatedAt, laravel.FieldUpdatedAt, laravel.FieldDeletedAt,
	} {
		switch {
		case m.Read.Has(field):
			rows = append(rows, []string{class, fieldRead, field.Name(), fieldValue(m, field)})
		case m.Unread.Has(field):
			rows = append(rows, []string{class, fieldUnread, field.Name()})
		}
	}
	for _, r := range m.Relations {
		rows = append(rows, []string{class, relationField, r.Method, r.Kind.String(), r.Related})
	}
	return rows
}

func castTableRows(f *phpfile.File, class, label string, t laravel.CastTable) [][]string {
	var rows [][]string
	for _, attr := range slices.Sorted(maps.Keys(t.Casts)) {
		rows = append(rows, []string{class, label, attr, t.Casts[attr]})
	}
	for _, cast := range t.Unread {
		rows = append(rows, unreadRow(f, class, label+unreadSuffix, cast))
	}
	if t.Partial {
		rows = append(rows, []string{class, label + partialSuffix})
	}
	return rows
}

func unreadRow(f *phpfile.File, class, label string, cast laravel.UnreadCast) []string {
	row := []string{class, label, cast.Attribute, f.Tree.Node(cast.Expr).Span().Text(f.Src)}
	if cast.Caster == (laravel.CasterCall{}) {
		return row
	}
	return append(row, cast.Caster.Class, cast.Caster.Method, cast.Caster.Cast)
}

func fieldValue(m laravel.Model, f laravel.ModelField) string {
	switch f {
	case laravel.FieldTable:
		return m.Table
	case laravel.FieldPrimaryKey:
		return m.PrimaryKey
	case laravel.FieldKeyType:
		return m.KeyType
	case laravel.FieldIncrementing:
		return strconv.FormatBool(m.Incrementing)
	case laravel.FieldTimestamps:
		return strconv.FormatBool(m.Timestamps)
	case laravel.FieldCreatedAt:
		return m.CreatedAt
	case laravel.FieldUpdatedAt:
		return m.UpdatedAt
	case laravel.FieldDeletedAt:
		return m.DeletedAt
	}
	return strconv.Itoa(len(m.Casts))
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
			m, found := laravel.ModelOf(f, decl, token.Latest)
			got = append(got, modelRows(f, class, m, found)...)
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
