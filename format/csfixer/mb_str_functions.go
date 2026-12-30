package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionStrSplit    = "str_split"
	functionStristr     = "stristr"
	functionStrlen      = "strlen"
	functionStrrchr     = "strrchr"
	functionStrripos    = "strripos"
	functionStrrpos     = "strrpos"
	functionStrstr      = "strstr"
	functionStrtoupper  = "strtoupper"
	functionSubstr      = "substr"
	functionSubstrCount = "substr_count"
	functionStrPad      = "str_pad"
	functionTrim        = "trim"
	functionLtrim       = "ltrim"
	functionRtrim       = "rtrim"
	multibytePrefix     = "mb_"
)

type mbStrFunctions struct{ onKind }

// multibyteFunctions has how many arguments a function may have to have one for characters, and since when
// PHP has that.
var multibyteFunctions = map[string]struct {
	least, most int
	since       token.Version
}{
	functionStrSplit:    {least: 1, most: 3},
	functionStripos:     {least: 2, most: 3},
	functionStristr:     {least: 2, most: 3},
	functionStrlen:      {least: 1, most: 1},
	functionStrpos:      {least: 2, most: 3},
	functionStrrchr:     {least: 2, most: 2},
	functionStrripos:    {least: 2, most: 3},
	functionStrrpos:     {least: 2, most: 3},
	functionStrstr:      {least: 2, most: 3},
	functionStrtolower:  {least: 1, most: 1},
	functionStrtoupper:  {least: 1, most: 1},
	functionSubstr:      {least: 2, most: 3},
	functionSubstrCount: {least: 2, most: 4},
	functionStrPad:      {least: 1, most: 4, since: token.PHP83},
	functionTrim:        {least: 1, most: 2, since: token.PHP84},
	functionLtrim:       {least: 1, most: 2, since: token.PHP84},
	functionRtrim:       {least: 1, most: 2, since: token.PHP84},
}

func (mbStrFunctions) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).Is(token.Identifier) {
			continue
		}
		function := token.ToLowerASCII(f.At(i).Text)
		of, ok := multibyteFunctions[function]
		if !ok || f.Version < of.since {
			continue
		}
		if f.IsGlobalCall(i) {
			open := f.Next(i)
			if n := len(f.Arguments(open, f.BlockEnd(open))); n < of.least || n > of.most {
				continue
			}
		} else if !f.isImportedFunction(i) {
			continue
		}
		f.SetText(i, multibytePrefix+function)
	}
}

// isImportedFunction tells whether the name at a place is that of a function in no namespace that a use
// statement brings in.
func (f *file) isImportedFunction(i int) bool {
	before := f.Prev(i)
	if f.At(before).Is(token.NamespaceSeparator) {
		before = f.Prev(before)
	}
	return f.At(before).Is(tokens.FunctionImport)
}
