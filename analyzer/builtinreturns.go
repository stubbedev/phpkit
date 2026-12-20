package analyzer

import (
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	functionStrReplace          = "str_replace"
	functionStrIReplace         = "str_ireplace"
	functionPregReplace         = "preg_replace"
	functionPregReplaceCallback = "preg_replace_callback"
	functionHrtime              = "hrtime"
	functionArraySearch         = "array_search"
	functionBase64Decode        = "base64_decode"
	functionCountChars          = "count_chars"
	functionPregSplit           = "preg_split"
	functionMbOrd               = "mb_ord"
	functionMbChr               = "mb_chr"
	functionIteratorToArray     = "iterator_to_array"
	functionArrayKeyFirst       = "array_key_first"
	functionArrayKeyLast        = "array_key_last"
	functionStrToLower          = "strtolower"
	functionStrToUpper          = "strtoupper"
	functionMbStrToLower        = "mb_strtolower"
	functionMbStrToUpper        = "mb_strtoupper"
	functionLcfirst             = "lcfirst"
	functionUcfirst             = "ucfirst"
	functionMbLcfirst           = "mb_lcfirst"
	functionMbUcfirst           = "mb_ucfirst"
	functionUcwords             = "ucwords"
	functionExplode             = "explode"
	functionImplode             = "implode"
	functionJoin                = "join"
	functionSubstrReplace       = "substr_replace"
	functionStrtr               = "strtr"
	wordDelimiters              = " \t\r\n\f\v"
)

const (
	pregSplitNoEmpty       = 1
	pregSplitOffsetCapture = 4
	countCharsString       = 3
	pregSplitFlagsArg      = 3
	pregSplitSubjectArg    = 1
	mbEncodingArg          = 1
)

type builtinReturn func(c Call) (types.Type, bool)

var builtinReturns = map[string]builtinReturn{
	functionStrReplace:          replacedAt(2),
	functionStrIReplace:         replacedAt(2),
	functionPregReplace:         replacedAt(2),
	functionPregReplaceCallback: replacedAt(2),
	functionSubstrReplace:       replacedAt(0),
	functionStrtr:               replacedAt(0),
	functionHrtime:              hrtime,
	functionArraySearch:         arraySearch,
	functionBase64Decode:        base64Decode,
	functionCountChars:          countChars,
	functionPregSplit:           pregSplit,
	functionMbOrd:               mbEncoded,
	functionMbChr:               mbEncoded,
	functionIteratorToArray:     iteratorToArray,
	functionArrayKeyFirst:       arrayKeyEnd,
	functionArrayKeyLast:        arrayKeyEnd,
	functionStrToLower:          caseChange{fold: asciiLower, lower: forced}.returns,
	functionStrToUpper:          caseChange{fold: asciiUpper, upper: forced}.returns,
	functionMbStrToLower:        caseChange{fold: strings.ToLower, lower: forced}.returns,
	functionMbStrToUpper:        caseChange{fold: strings.ToUpper, upper: forced}.returns,
	functionLcfirst:             caseChange{fold: firstByte(asciiLower), lower: kept}.returns,
	functionUcfirst:             caseChange{fold: firstByte(asciiUpper), upper: kept}.returns,
	functionMbLcfirst:           caseChange{fold: firstRune(unicode.ToLower), lower: kept}.returns,
	functionMbUcfirst:           caseChange{fold: firstRune(unicode.ToUpper), upper: kept}.returns,
	functionUcwords:             caseChange{fold: ucwords, upper: kept}.returns,
	functionExplode:             explode,
	functionImplode:             implode,
	functionJoin:                implode,
}

type builtinReturning struct{}

func (builtinReturning) Callees() []Callee {
	names := slices.Sorted(maps.Keys(builtinReturns))
	out := make([]Callee, len(names))
	for i, name := range names {
		out[i] = Callee{Name: name}
	}
	return out
}

func (builtinReturning) ReturnType(c Call) (types.Type, bool) {
	ret, ok := builtinReturns[c.Callee.Name]
	if !ok {
		return types.Type{}, false
	}
	return ret(c)
}

func withBuiltins(e Extensions) Extensions {
	e.ReturnTypes = append(slices.Clone(e.ReturnTypes), builtinReturning{})
	return e
}

func (c Call) arg(i int) (types.Type, bool) {
	if i >= len(c.Args) || isUnknown(c.Args[i]) {
		return types.Type{}, false
	}
	return c.Args[i], true
}

func (c Call) intArg(i int) (int64, bool) {
	t, ok := c.arg(i)
	if !ok || t.Kind() != types.KindIntLit {
		return 0, false
	}
	return t.IntValue(), true
}

func replacedAt(subjectArg int) builtinReturn {
	return func(c Call) (types.Type, bool) { return replaced(c, subjectArg) }
}

func replaced(c Call, subjectArg int) (types.Type, bool) {
	if subjectArg >= len(c.Args) {
		return types.Type{}, false
	}
	ar, subject := c.Arena, c.Args[subjectArg]
	if isUnknown(subject) {
		return ar.Benevolent(c.Returns), true
	}
	var buf [4]types.Type
	parts := buf[:0]
	for i := range subject.NumAtoms() {
		switch atom := subject.Atom(i); {
		case isArray(atom):
			parts = append(parts, ar.Array(replacedKey(ar, atom), ar.String(0), types.MaybeEmpty))
		case atom.Kind() != types.KindNull:
			parts = append(parts, ar.String(0))
		}
		if len(parts) == len(buf)-1 {
			return types.Type{}, false
		}
	}
	for i := range c.Returns.NumAtoms() {
		if atom := c.Returns.Atom(i); atom.Kind() == types.KindNull {
			parts = append(parts, atom)
			break
		}
	}
	if len(parts) == 0 {
		return types.Type{}, false
	}
	return ar.Union(parts...), true
}

func replacedKey(ar *types.Arena, array types.Type) types.Type {
	switch array.Kind() {
	case types.KindArray:
		return array.Key()
	case types.KindList:
		return listKey(ar)
	}
	return ar.ArrayKey()
}

func listKey(ar *types.Arena) types.Type { return ar.IntRange(types.Range{HasMin: true}) }

func hrtime(c Call) (types.Type, bool) {
	ar := c.Arena
	if len(c.Args) == 0 || c.Args[0].Kind() == types.KindFalse {
		items := []types.Type{ar.ShapeItem(ar.IntLit(0), ar.Int(), false), ar.ShapeItem(ar.IntLit(1), ar.Int(), false)}
		return ar.Shape(types.ShapeSpec{Items: items, List: true}), true
	}
	if c.Args[0].Kind() == types.KindTrue {
		return ar.Union(ar.Int(), ar.Float()), true
	}
	return types.Type{}, false
}

func arraySearch(c Call) (types.Type, bool) {
	haystack, ok := c.arg(1)
	if !ok || !c.from.allOf(haystack, isArray) {
		return types.Type{}, false
	}
	key, _ := c.from.keyValue(haystack)
	return c.Arena.Union(key, c.Arena.False()), true
}

func base64Decode(c Call) (types.Type, bool) {
	if len(c.Args) > 1 && c.Args[1].Kind() != types.KindFalse {
		return types.Type{}, false
	}
	return c.Arena.String(0), true
}

func countChars(c Call) (types.Type, bool) {
	ar := c.Arena
	mode, ok := c.intArg(1)
	switch {
	case len(c.Args) < 2:
	case !ok:
		return types.Type{}, false
	case mode >= countCharsString:
		return ar.String(0), true
	}
	return ar.Array(ar.Int(), ar.Int(), types.MaybeEmpty), true
}

func pregSplit(c Call) (types.Type, bool) {
	ar := c.Arena
	var flags int64
	if len(c.Args) > pregSplitFlagsArg {
		f, ok := c.intArg(pregSplitFlagsArg)
		if !ok {
			return types.Type{}, false
		}
		flags = f
	}
	piece := ar.String(0)
	if flags&pregSplitNoEmpty != 0 {
		piece = ar.String(types.NonEmpty)
	}
	if flags&pregSplitOffsetCapture != 0 {
		items := []types.Type{ar.ShapeItem(ar.IntLit(0), piece, false), ar.ShapeItem(ar.IntLit(1), listKey(ar), false)}
		piece = ar.Shape(types.ShapeSpec{Items: items, List: true})
	}
	size := types.MaybeEmpty
	if subject, ok := c.arg(pregSplitSubjectArg); ok && c.from.allOf(subject, nonEmptyString) {
		size = types.NonEmptySize
	}
	return ar.Union(ar.List(piece, size), ar.False()), true
}

func nonEmptyString(t types.Type) bool {
	switch t.Kind() {
	case types.KindString:
		return t.StringFlags()&types.NonEmpty != 0
	case types.KindStringLit:
		return t.Literal() != token.TextNone
	}
	return false
}

func mbEncoded(c Call) (types.Type, bool) {
	if len(c.Args) <= mbEncodingArg {
		return c.from.without(c.Returns, types.KindFalse), true
	}
	encoding, ok := c.arg(mbEncodingArg)
	if !ok || !c.from.allOf(encoding, func(t types.Type) bool { return t.Kind() == types.KindStringLit }) {
		return types.Type{}, false
	}
	return c.from.without(c.Returns, types.KindFalse), true
}

func iteratorToArray(c Call) (types.Type, bool) {
	iterated, ok := c.arg(0)
	if !ok {
		return types.Type{}, false
	}
	key, value := c.from.keyValue(iterated)
	if len(c.Args) > 1 && c.Args[1].Kind() == types.KindFalse {
		return c.Arena.List(value, types.MaybeEmpty), true
	}
	if len(c.Args) > 1 && c.Args[1].Kind() != types.KindTrue {
		return types.Type{}, false
	}
	return c.Arena.Array(key, value, types.MaybeEmpty), true
}

func arrayKeyEnd(c Call) (types.Type, bool) {
	array, ok := c.arg(0)
	if !ok || !c.from.allOf(array, isArray) {
		return types.Type{}, false
	}
	key, _ := c.from.keyValue(array)
	if c.from.allOf(array, func(t types.Type) bool { return t.NonEmpty() }) {
		return key, true
	}
	return c.Arena.Union(key, c.Arena.Null()), true
}

type caseMode uint8

const (
	unchanged caseMode = iota
	kept
	forced
)

type caseChange struct {
	fold         func(string) string
	lower, upper caseMode
}

func (cc caseChange) returns(c Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	in := c.Args[0]
	if folded, ok := foldLiterals(c.Arena, in, cc.fold); ok && len(c.Args) == 1 {
		return folded, true
	}
	flags, ok := types.StringFlagsOf(in)
	if !ok {
		return types.Type{}, false
	}
	out := emptiness(flags)
	if cc.lower == forced || cc.lower == kept && flags&types.Lowercase != 0 {
		out |= types.Lowercase
	}
	if cc.upper == forced || cc.upper == kept && flags&types.Uppercase != 0 {
		out |= types.Uppercase
	}
	return c.Arena.String(out), true
}

func emptiness(flags types.StringFlags) types.StringFlags {
	switch {
	case flags&types.Numeric != 0:
		return types.Numeric
	case flags&types.NonFalsy != 0:
		return types.NonFalsy
	}
	return flags & types.NonEmpty
}

func foldLiterals(ar *types.Arena, t types.Type, fold func(string) string) (types.Type, bool) {
	if t.IsNil() {
		return types.Type{}, false
	}
	var buf [4]types.Type
	parts := buf[:0]
	for atom := range t.Atoms() {
		if atom.Kind() != types.KindStringLit || !utf8.ValidString(atom.Literal()) {
			return types.Type{}, false
		}
		parts = append(parts, ar.StringLit(fold(atom.Literal())))
	}
	return ar.Union(parts...), true
}

func asciiLower(s string) string { return token.ToLowerASCII(s) }

func asciiUpper(s string) string {
	return strings.Map(func(r rune) rune {
		if r < utf8.RuneSelf {
			return unicode.ToUpper(r)
		}
		return r
	}, s)
}

func firstByte(fold func(string) string) func(string) string {
	return func(s string) string {
		if s == token.TextNone {
			return s
		}
		return fold(s[:1]) + s[1:]
	}
}

func firstRune(fold func(rune) rune) func(string) string {
	return func(s string) string {
		r, size := utf8.DecodeRuneInString(s)
		if size == 0 {
			return s
		}
		return string(fold(r)) + s[size:]
	}
}

func ucwords(s string) string {
	b := []byte(s)
	start := true
	for i, c := range b {
		if start {
			b[i] = asciiUpper(string(c))[0]
		}
		start = strings.IndexByte(wordDelimiters, c) >= 0
	}
	return string(b)
}

const (
	explodeSeparatorArg = 0
	explodeStringArg    = 1
	explodeLimitArg     = 2
)

func explode(c Call) (types.Type, bool) {
	ar := c.Arena
	separator, ok := c.arg(explodeSeparatorArg)
	if !ok {
		return types.Type{}, false
	}
	if flags, ok := types.StringFlagsOf(separator); !ok || flags&types.NonEmpty == 0 {
		return types.Type{}, false
	}
	size := types.NonEmptySize
	if len(c.Args) > explodeLimitArg {
		limit, ok := c.intArg(explodeLimitArg)
		if !ok {
			return types.Type{}, false
		}
		if limit < 0 {
			size = types.MaybeEmpty
		}
	}
	return ar.List(ar.String(0), size), true
}

func implode(c Call) (types.Type, bool) {
	ar := c.Arena
	var separator, array types.Type
	switch len(c.Args) {
	case 1:
		separator, array = ar.StringLit(token.TextNone), c.Args[0]
	case 2:
		separator, array = c.Args[0], c.Args[1]
	default:
		return types.Type{}, false
	}
	if isUnknown(array) || !c.from.allOf(array, isArray) {
		return types.Type{}, false
	}
	sep, ok := types.StringFlagsOf(separator)
	if !ok {
		sep = 0
	}
	_, value := c.from.keyValue(array)
	values, ok := types.StringFlagsOf(value)
	if !ok {
		values = 0
	}
	var out types.StringFlags
	if c.from.allOf(array, func(t types.Type) bool { return t.NonEmpty() }) {
		switch {
		case values&types.NonFalsy != 0 || sep&types.NonFalsy != 0:
			out |= types.NonFalsy
		case values&types.NonEmpty != 0 || sep&types.NonEmpty != 0:
			out |= types.NonEmpty
		}
	}
	out |= values & sep & (types.Lowercase | types.Uppercase | types.Literal)
	return ar.String(out), true
}
