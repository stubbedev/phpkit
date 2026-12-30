package csfixer

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/syntax"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// Code with a type in it, to see whether PHP takes it there.
const (
	codeReturnType   = "<?php function f(): %s {}"
	codeParamType    = "<?php function f(%s $x) {}"
	codePropertyType = "<?php class A { private %s $b; }"
	// tokensBeforeReturnType and tokensAfterReturnType are how many codeReturnType has around the type.
	tokensBeforeReturnType = 8
	tokensAfterReturnType  = 3
	genericStarts          = "<{("
)

// phpdocToType is what the rules share that declare the types which docblocks have.
type phpdocToType struct {
	scalars, unions bool
	replaced        map[string]string
	skipped         []string
	// code is one of those with a type in it.
	code     string
	isReturn bool
}

func newPhpdocToType(o *options, code string, skipped ...string) phpdocToType {
	r := phpdocToType{
		scalars:  o.flag(optionScalarTypes, true),
		unions:   o.flag(optionUnionTypes, true),
		replaced: map[string]string{},
		skipped:  skipped,
		code:     code,
		isReturn: code == codeReturnType,
	}
	for name, to := range o.table(optionTypesMap) {
		text, ok := to.(string)
		if !ok {
			o.refuse(optionIs, optionTypesMap, to)
		}
		r.replaced[name] = text
	}
	return r
}

// declaredType is a type to write in the code.
type declaredType struct {
	name     string
	nullable bool
}

var scalarTypes = []string{token.TextBool, token.TextFloat, token.TextInt, token.TextString}

// typesSince are the types that are no classes only from a version of PHP on.
var typesSince = []string{token.TextVoid, token.TextIterable, token.TextObject, token.TextMixed, token.TextNever}

// typeOf gives the type to declare for that of an annotation, or false when there is none.
func (r phpdocToType) typeOf(f *file, a *docs.Annotation, doc int) (declaredType, bool) {
	t := a.Type()
	if t == nil {
		return declaredType{}, false
	}
	if common, ok := r.commonType(f, *t, doc); ok {
		return common, true
	}
	return r.unionType(f, *t)
}

// commonType gives the only type that covers all of a type, whose names mean what they do at a place.
func (r phpdocToType) commonType(f *file, t docs.Type, at int) (declaredType, bool) {
	name, ok := f.coveringType(t.Types(), at)
	d := declaredType{name: name, nullable: allowsNull(t)}
	if !ok || d.nullable && name == token.TextVoid {
		return d, false
	}
	if name == token.TextStatic && (!r.isReturn || f.Version < token.PHP80) {
		d.name = token.TextSelf
	}
	if slices.Contains(r.skipped, d.name) {
		return d, false
	}
	if to, ok := r.replaced[d.name]; ok {
		d.name = to
	}
	if isLaterType(d.name, f.Version) {
		return d, false
	}
	if slices.Contains(scalarTypes, d.name) {
		return d, r.scalars
	}
	return d, isClassName(d.name)
}

func isLaterType(name string, v token.Version) bool {
	return slices.Contains(typesSince, name) && !token.IsBuiltinType(name, v)
}

func allowsNull(t docs.Type) bool {
	return slices.ContainsFunc(t.Types(), func(name string) bool {
		return name == token.TextNull || name == token.TextMixed || name[0] == token.CharQuestion
	})
}

// isClassName tells whether a text is a name that may be qualified.
func isClassName(name string) bool {
	for i := 0; ; i++ {
		if i == 0 && name != token.TextNone && name[0] == token.CharBackslash {
			i++
		}
		i = docs.IdentifierEnd(name, i)
		if i < 0 || i == len(name) {
			return i > 0
		}
		if name[i] != token.CharBackslash {
			return false
		}
	}
}

// typeAliases are the types of docblocks that are written otherwise in the code.
var typeAliases = map[string]string{
	valueBoolean:    token.TextBool,
	valueCallback:   token.TextCallable,
	valueDouble:     token.TextFloat,
	token.TextFalse: token.TextBool,
	valueInteger:    token.TextInt,
	token.TextList:  token.TextArray,
	valueReal:       token.TextFloat,
	token.TextTrue:  token.TextBool,
}

// coveringType gives the type that all of several are of but for null, and false without one.
func (f *file) coveringType(types []string, at int) (string, bool) {
	var main string
	for _, name := range types {
		if name == token.TextNull {
			continue
		}
		name = codeName(name)
		if main == token.TextNone || name == main {
			main = name
			continue
		}
		parent, ok := f.parentType(name, main, at)
		if !ok {
			return token.TextNone, false
		}
		main = parent
	}
	return main, main != token.TextNone
}

// codeName gives the type of the code for one of a docblock that is no union: that without what is in
// its brackets.
func codeName(name string) string {
	name = strings.TrimPrefix(name, string(rune(token.CharQuestion)))
	if before, ok := strings.CutSuffix(name, string(rune(token.CharRightBracket))); ok &&
		strings.HasSuffix(strings.TrimRight(before, token.TextBlanks), string(rune(token.CharLeftBracket))) {
		return token.TextArray
	}
	if name != token.TextNone {
		if end := strings.IndexAny(name[1:], genericStarts); end >= 0 && !strings.Contains(name[:end+1], token.TextNewline) {
			name = name[:1] + strings.TrimRight(name[1:end+1], token.TextBlanks)
		}
	}
	if to, ok := typeAliases[name]; ok {
		return to
	}
	return name
}

var parentTypes = [...]struct {
	first, second, parent string
}{
	{token.TextArray, token.TextTraversable, token.TextIterable},
	{token.TextArray, token.TextIterable, token.TextIterable},
	{token.TextIterable, token.TextTraversable, token.TextIterable},
	{token.TextSelf, token.TextStatic, token.TextSelf},
}

// parentType gives the type that covers two others.
func (f *file) parentType(a, b string, at int) (string, bool) {
	a, b = f.wholeType(a, at), f.wholeType(b, at)
	for _, p := range parentTypes {
		if a == p.first && b == p.second || a == p.second && b == p.first {
			return p.parent, true
		}
	}
	return token.TextNone, false
}

var plainTypes = []string{
	token.TextArray, token.TextBool, token.TextCallable, token.TextFalse, token.TextFloat, token.TextInt,
	token.TextIterable, token.TextMixed, token.TextNever, token.TextNull, token.TextObject, valueResource,
	token.TextString, token.TextTrue, token.TextVoid,
}

// wholeType gives the whole name of a class that is written at a place, or the type when it is none.
func (f *file) wholeType(name string, at int) string {
	if slices.Contains(plainTypes, name) {
		return name
	}
	if whole, ok := strings.CutPrefix(name, token.TextNamespaceSeparator); ok {
		return whole
	}
	n, _ := f.NamespaceAt(at)
	for _, use := range f.ImportsIn(n) {
		if use.Short == name {
			return use.Name
		}
	}
	if n.IsGlobal() {
		return name
	}
	return n.Name + token.TextNamespaceSeparator + name
}

var (
	iterableTypes = []string{token.TextArray, token.TextTraversable, token.TextIterable}
	emptyTypes    = []string{token.TextNull, token.TextVoid, token.TextNever}
)

// unionType gives a union to declare for one of a docblock.
func (r phpdocToType) unionType(f *file, t docs.Type) (declaredType, bool) {
	if f.Version < token.PHP80 || !t.IsUnion() || !r.unions {
		return declaredType{}, false
	}
	nullable := allowsNull(t)
	var names []string
	for _, name := range t.Types() {
		if name == token.TextNull {
			continue
		}
		if slices.Contains(r.skipped, name) || isLaterType(name, f.Version) {
			return declaredType{}, false
		}
		part, ok := r.commonType(f, docs.ParseType(name), 0)
		if !ok {
			return declaredType{}, false
		}
		nullable = nullable || part.nullable
		if !slices.Contains(names, part.name) {
			names = append(names, part.name)
		}
	}
	if onlyOf(names, iterableTypes) || r.isReturn && onlyOf(names, emptyTypes) {
		return declaredType{}, false
	}
	if nullable && !slices.Contains(names, token.TextNull) {
		names = append(names, token.TextNull)
	}
	return declaredType{name: strings.Join(names, t.Glue)}, true
}

func onlyOf(names, of []string) bool {
	return !slices.ContainsFunc(names, func(name string) bool { return !slices.Contains(of, name) })
}

// fits tells whether PHP takes a type where the rule puts it.
func (r phpdocToType) fits(f *file, t declaredType) bool {
	return syntax.Check(f.path, fmt.Sprintf(r.code, t.name), f.Version) == nil
}

// tokensOfType gives a type as it is written in the code.
func (f *file) tokensOfType(t declaredType) []tokens.Token {
	code := tokens.Lex(fmt.Sprintf(codeReturnType, t.name), f.Version)
	var written []tokens.Token
	if t.nullable && t.name != token.TextMixed {
		written = append(written, tokens.Of(token.Question).WithKind(tokens.NullableType))
	}
	for i := tokensBeforeReturnType; i < code.Len()-tokensAfterReturnType; i++ {
		part, next := code.At(i), code.At(i+1)
		if part.Is(token.NamespaceSeparator) && next.Is(token.Identifier) &&
			(slices.Contains(scalarTypes, next.Text) || slices.Contains(typesSince, next.Text)) {
			continue
		}
		written = append(written, part)
	}
	return written
}

// ownTypes gives the types that a docblock names itself, which mean nothing to PHP.
func ownTypes(doc string) []string {
	if !strings.Contains(doc, phpdoc.TextTagMark) {
		return nil
	}
	var names []string
	b := docs.Parse(doc)
	for _, a := range b.Tagged(docs.TagPHPStanType, docs.TagPsalmType) {
		if name, ok := a.Types(); ok {
			names = append(names, name)
		}
	}
	for _, a := range b.Tagged(docs.TagPHPStanImport, docs.TagPsalmImport) {
		name, ok := importedAs(strings.Trim(a.String(), tokens.Blanks))
		if !ok {
			name, ok = a.Types()
		}
		if ok {
			names = append(names, name)
		}
	}
	return names
}

// importedAs gives the name after the "as" that a text ends with.
func importedAs(text string) (string, bool) {
	start := strings.LastIndexFunc(text, docs.IsSpace) + 1
	for start < len(text) && docs.IsSpaceAt(text, start) {
		start++
	}
	before, ok := strings.CutSuffix(strings.TrimRightFunc(text[:start], docs.IsSpace), token.TextAs)
	if !ok || docs.IdentifierEnd(text, start) != len(text) {
		return token.TextNone, false
	}
	last, _ := utf8.DecodeLastRuneInString(before)
	return text[start:], before == token.TextNone || !isWordRune(last)
}

var beforeDocumented = methodModifiers.With(token.Comment)

// functionDoc gives the place of the docblock of the function at a place, or None.
func (f *file) functionDoc(i int) int {
	i = f.PrevNonSpace(i)
	for f.At(i).In(beforeDocumented) {
		i = f.PrevNonSpace(i)
	}
	if !f.At(i).Is(token.DocComment) {
		return tokens.None
	}
	return i
}

// eachDocumented goes over the functions with a docblock and without one of the names. It gives the
// types that the docblocks up to there name themselves.
func (f *file) eachDocumented(without []string, visit func(function, doc int, own []string)) {
	var own []string
	for i := range f.Len() {
		t := f.At(i)
		if t.Is(token.DocComment) {
			own = append(own, ownTypes(t.Text)...)
			continue
		}
		if !t.In(tokens.Functions) {
			continue
		}
		name := f.At(f.Next(i))
		if slices.ContainsFunc(without, func(method string) bool { return name.IsWord(token.Identifier, method) }) {
			continue
		}
		if doc := f.functionDoc(i); doc != tokens.None {
			visit(i, doc, own)
		}
	}
}

func (f *file) tagsAt(doc int, tag string) []*docs.Annotation {
	return docs.Parse(f.At(doc).Text).Tagged(tag)
}
