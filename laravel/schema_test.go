package laravel_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/laravel"
)

const (
	schemaCases      = "schema.txt"
	schemaItemModel  = `App\Models\Item`
	schemaUnresolved = `App\Models\Unresolved`
	schemaItemTable  = "items"
	schemaItemKey    = "id"
	schemaItemFK     = "item_id"
	presenceMissing  = "missing"
	presencePresent  = "present"
	presenceUnknown  = "unknown"
	columnNullable   = "nullable"
	columnRequired   = "required"
	errSchemaRead    = "reading %s: %v"
	errSchemaColumn  = "%s %s.%s:\n got %q\nwant %q"
	casefileDir      = "testdata"
	fieldJoin        = " "
	typeMixed        = "mixed"
	typeInt          = "int"
	typeNonNegative  = "non-negative-int"
	typeString       = "string"
	typeBool         = "bool"
	typeFloat        = "float"
	typeEnum         = "enum"
	typeSet          = "set"
)

var columnTypeNames = [...]string{
	laravel.ColumnMixed: typeMixed, laravel.ColumnInt: typeInt, laravel.ColumnNonNegativeInt: typeNonNegative,
	laravel.ColumnString: typeString, laravel.ColumnBool: typeBool, laravel.ColumnFloat: typeFloat,
	laravel.ColumnEnum: typeEnum, laravel.ColumnSet: typeSet,
}

func schemaModelKeys(class string) (laravel.ModelKey, laravel.Presence) {
	switch class {
	case schemaItemModel:
		return laravel.ModelKey{Table: schemaItemTable, Key: schemaItemKey, ForeignKey: schemaItemFK}, laravel.Present
	case schemaUnresolved:
		return laravel.ModelKey{}, laravel.Unknown
	}
	return laravel.ModelKey{}, laravel.Missing
}

func columnFields(c laravel.Column, p laravel.Presence) []string {
	switch p {
	case laravel.Missing:
		return []string{presenceMissing}
	case laravel.Unknown:
		return []string{presenceUnknown}
	}
	nullable := columnRequired
	if c.Nullable {
		nullable = columnNullable
	}
	return append([]string{presencePresent, columnTypeNames[c.Type], nullable}, c.Options...)
}

func TestMigrationsReadTheSchemaAsLarastanDoes(t *testing.T) {
	schemas := map[string]laravel.Schema{}
	for _, c := range casefile.Read(t, schemaCases) {
		dir, table, column, want := c[0], c[1], c[2], c[3:]
		s, ok := schemas[dir]
		if !ok {
			abs, err := filepath.Abs(filepath.Join(casefileDir, dir))
			if err != nil {
				t.Fatal(err)
			}
			m, err := laravel.ReadMigrations(hostfs.OS(), abs)
			if err != nil {
				t.Fatalf(errSchemaRead, dir, err)
			}
			s = m.Schema(schemaModelKeys)
			schemas[dir] = s
		}
		if got := columnFields(s.Column(table, column)); !slices.Equal(got, want) {
			t.Errorf(errSchemaColumn, dir, table, column, strings.Join(got, fieldJoin), strings.Join(want, fieldJoin))
		}
	}
}
