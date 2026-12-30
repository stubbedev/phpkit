package discovery_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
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
	discovery.ColumnMixed: typeMixed, discovery.ColumnInt: typeInt, discovery.ColumnNonNegativeInt: typeNonNegative,
	discovery.ColumnString: typeString, discovery.ColumnBool: typeBool, discovery.ColumnFloat: typeFloat,
	discovery.ColumnEnum: typeEnum, discovery.ColumnSet: typeSet,
}

func schemaModelKeys(class string) (discovery.ModelKey, discovery.Presence) {
	switch class {
	case schemaItemModel:
		return discovery.ModelKey{Table: schemaItemTable, Key: schemaItemKey, ForeignKey: schemaItemFK}, discovery.Present
	case schemaUnresolved:
		return discovery.ModelKey{}, discovery.Unknown
	}
	return discovery.ModelKey{}, discovery.Missing
}

func columnFields(c discovery.Column, p discovery.Presence) []string {
	switch p {
	case discovery.Missing:
		return []string{presenceMissing}
	case discovery.Unknown:
		return []string{presenceUnknown}
	}
	nullable := columnRequired
	if c.Nullable {
		nullable = columnNullable
	}
	return append([]string{presencePresent, columnTypeNames[c.Type], nullable}, c.Options...)
}

func TestMigrationsReadTheSchema(t *testing.T) {
	schemas := map[string]discovery.Schema{}
	for _, c := range casefile.Read(t, schemaCases) {
		dir, table, column, want := c[0], c[1], c[2], c[3:]
		s, ok := schemas[dir]
		if !ok {
			abs, err := filepath.Abs(filepath.Join(casefileDir, dir))
			if err != nil {
				t.Fatal(err)
			}
			m, err := discovery.ReadMigrations(hostfs.OS(), abs)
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
