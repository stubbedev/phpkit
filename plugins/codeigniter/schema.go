package codeigniter

import (
	"strings"

	"github.com/stubbedev/phpkit/types"
)

const (
	affinityInt    = "INT"
	affinityChar   = "CHAR"
	affinityClob   = "CLOB"
	affinityText   = "TEXT"
	affinityBlob   = "BLOB"
	affinityReal   = "REAL"
	affinityFloa   = "FLOA"
	affinityDouble = "DOUBLE"
	affinityBool   = "BOOL"
	affinityDec    = "DEC"
	affinityNumer  = "NUMERIC"
)

type columnType uint8

const (
	columnString columnType = iota
	columnInt
	columnFloat
	columnDecimal
)

type column struct {
	typ      columnType
	nullable bool
}

type field struct {
	name string
	column
}

var affinities = [...]struct {
	needle string
	typ    columnType
}{
	{affinityInt, columnInt},
	{affinityChar, columnString},
	{affinityClob, columnString},
	{affinityText, columnString},
	{affinityBlob, columnString},
	{affinityReal, columnFloat},
	{affinityFloa, columnFloat},
	{affinityDouble, columnFloat},
	{affinityBool, columnInt},
	{affinityDec, columnDecimal},
	{affinityNumer, columnDecimal},
}

func affinity(sqlType string) columnType {
	upper := strings.ToUpper(sqlType)
	for _, a := range affinities {
		if strings.Contains(upper, a.needle) {
			return a.typ
		}
	}
	return columnString
}

// columnKinds are what the database drivers give: some of them give numbers as
// text.
var columnKinds = [...]func(a *types.Arena) types.Type{
	columnString:  func(a *types.Arena) types.Type { return a.String(0) },
	columnInt:     func(a *types.Arena) types.Type { return a.Benevolent(a.Int(), a.String(types.Numeric)) },
	columnFloat:   func(a *types.Arena) types.Type { return a.Benevolent(a.Float(), a.String(types.Numeric)) },
	columnDecimal: func(a *types.Arena) types.Type { return a.Benevolent(a.Int(), a.Float(), a.String(types.Numeric)) },
}

func (c column) of(a *types.Arena) types.Type {
	return nullable(a, columnKinds[c.typ](a), c.nullable)
}

func nullable(a *types.Arena, t types.Type, null bool) types.Type {
	if !null {
		return t
	}
	return a.Union(t, a.Null())
}
