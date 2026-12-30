package csfixer

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	patternDocStar       = patternNewline + "[ \\t]*(?:\\*[ \\t]*"
	patternDocLine       = patternDocStar + ")?"
	patternDocLineShort  = patternDocStar + "?)?"
	patternOwnInheritdoc = patternAnyCase + "((?:^/\\*\\*(?:" + patternDocLine + ")*?|@[^\\n]+)(?:" + patternDocLineShort +
		")*)[ \\t]*(?:@inheritDocs?|\\{@inheritDocs?\\})((?:" + patternDocLine + ")*(?:@[^\\n]+|(?:" + patternDocLine +
		")*[ \\t]*\\*/$))"
	withoutInheritdoc = "${1}${2}"
	emptyDoc          = "/**  */"
)

var (
	ownInheritdoc     = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternOwnInheritdoc) })
	documentedSymbols = classOrInterface.With(token.Enum)
	elementModifiers  = methodModifiers.Or(tokens.SetScopes).With(token.Readonly)
	propertyTypeParts = tokens.SetOf(tokens.NullableType, tokens.ArrayTypeHint, tokens.TypeAlternation,
		tokens.TypeIntersection, token.Identifier, token.NamespaceSeparator)
	hintSkips     = tokens.SetScopes.With(token.Readonly)
	argumentEdges = tokens.SetOf(token.LeftParen, token.Comma, tokens.AttributeClose)
)

type noSuperfluousPhpdocTags struct {
	onKind
	allowMixed, removeInheritdoc, allowHidden, allowUnused bool
}

func newNoSuperfluousPhpdocTags(o *options) fixer {
	return noSuperfluousPhpdocTags{
		onKind:           onDoc,
		allowMixed:       o.flag(optionAllowMixed, false),
		removeInheritdoc: o.flag(optionRemoveInheritdoc, false),
		allowHidden:      o.flag(optionAllowHiddenParams, false),
		allowUnused:      o.flag(optionAllowUnusedParams, false),
	}
}

// docScope is what the names of types mean at a place.
type docScope struct {
	namespace, symbol string
	imports           map[string]string
}

func (r noSuperfluousPhpdocTags) fix(f *file) {
	scope := docScope{imports: map[string]string{}}
	for _, use := range f.SingleImports() {
		scope.imports[token.ToLowerASCII(use.Short)] = token.ToLowerASCII(use.Name)
	}
	symbolEnd := tokens.None
	for i := range f.Len() {
		t := f.At(i)
		switch {
		case i == symbolEnd:
			scope.symbol, symbolEnd = token.TextNone, tokens.None
		case t.In(documentedSymbols):
			if !f.IsAnonymousClass(i) {
				scope.symbol = f.At(f.Next(i)).Text
				symbolEnd = f.BlockEnd(f.NextOf(i, tokens.SetOf(token.LeftBrace)))
			}
		case t.Is(token.DocComment):
			e, ok := f.documentedElement(i)
			if !ok {
				continue
			}
			namespace, _ := f.NamespaceAt(i)
			scope.namespace = token.ToLowerASCII(namespace.Name)
			f.SetText(i, r.fixDoc(f, t.Text, e, scope))
		}
	}
}

// documentedElement is a class, a function or a property, with what is before it.
type documentedElement struct {
	index           int
	abstract, final bool
	typeStart       int
}

func (f *file) documentedElement(doc int) (documentedElement, bool) {
	e := documentedElement{typeStart: tokens.None}
	for i := f.SkipAttributes(f.Next(doc)); ; i = f.Next(i) {
		t := f.At(i)
		switch {
		case t.IsClassy(), t.In(tokens.Functions), t.Is(token.Variable):
			e.index = i
			return e, true
		case t.In(elementModifiers):
			e.abstract = e.abstract || t.Is(token.Abstract)
			e.final = e.final || t.Is(token.Final)
		case t.In(propertyTypeParts):
			if e.typeStart == tokens.None {
				e.typeStart = i
			}
		default:
			return e, false
		}
	}
}

func (r noSuperfluousPhpdocTags) fixDoc(f *file, doc string, e documentedElement, scope docScope) string {
	if r.removeInheritdoc && containsFold(doc, inheritdocAnnotation) {
		doc = ownInheritdoc().ReplaceAllString(doc, withoutInheritdoc)
	}
	b := docs.Parse(doc)
	of := f.At(e.index)
	switch {
	case of.In(tokens.Functions):
		open := f.NextOf(e.index, tokens.SetOf(token.LeftParen))
		end := f.BlockEnd(open)
		r.fixParams(b, r.arguments(f, tokens.Span{Start: open + 1, End: end - 1}), scope)
		returns := typeHint{allowsNull: true}
		if colon := f.Next(end); f.At(colon).Is(tokens.TypeColon) {
			returns = f.typeHintAt(f.Next(colon))
		}
		r.removeSuperfluous(b.Tagged(docs.TagReturn), returns, scope)
	case of.Is(token.Variable):
		declared := typeHint{allowsNull: true}
		if e.typeStart != tokens.None {
			declared = f.typeHintAt(e.typeStart)
		}
		r.removeSuperfluous(b.Tagged(docs.TagVar), declared, scope)
	}
	if !of.Is(token.Variable) {
		removeModifierTags(b, e)
	}
	if text := b.String(); text != token.TextNone {
		return text
	}
	return emptyDoc
}

func removeModifierTags(b *docs.Block, e documentedElement) {
	for _, m := range [...]struct {
		written bool
		tag     string
	}{{e.abstract, token.TextAbstract}, {e.final, token.TextFinal}} {
		if !m.written {
			continue
		}
		for _, a := range b.Tagged(m.tag) {
			a.Remove()
		}
	}
}

func (r noSuperfluousPhpdocTags) removeSuperfluous(all []*docs.Annotation, declared typeHint, scope docScope) {
	for _, a := range all {
		if r.isSuperfluous(a, declared, scope) {
			a.Remove()
		}
	}
}

func (r noSuperfluousPhpdocTags) fixParams(b *docs.Block, arguments map[string]typeHint, scope docScope) {
	for _, a := range b.Tagged(docs.TagParam) {
		name := a.Variable()
		declared, known := arguments[name]
		switch {
		case name == token.TextNone:
			declared = typeHint{allowsNull: true}
		case !known:
			if !r.allowUnused {
				a.Remove()
			}
			continue
		}
		if r.isSuperfluous(a, declared, scope) {
			a.Remove()
		}
	}
}

// arguments gives the types of the parameters that are between two places. Names in block comments
// count too when hidden parameters are allowed.
func (r noSuperfluousPhpdocTags) arguments(f *file, span tokens.Span) map[string]typeHint {
	all := map[string]typeHint{}
	for i := span.Start; i <= span.End; i++ {
		if !f.At(i).Is(token.Variable) {
			continue
		}
		hint := typeHint{allowsNull: true}
		if start := f.Next(f.PrevOf(i, argumentEdges)); start != i {
			hint = f.typeHintAt(start)
		}
		if next := f.Next(i); f.At(next).Is(token.Equals) && f.At(f.Next(next)).IsWord(token.Identifier, token.TextNull) {
			hint.allowsNull = true
		}
		all[f.At(i).Text] = hint
	}
	if r.allowHidden {
		for _, name := range hiddenParams(f.Text(span.Start, span.End)) {
			all[name] = typeHint{allowsNull: true}
		}
	}
	return all
}

func hiddenParams(source string) []string {
	var names []string
	for {
		_, rest, found := strings.Cut(source, token.TextBlockCommentStart)
		comment, after, closed := strings.Cut(rest, token.TextBlockCommentEnd)
		if !found || !closed {
			return names
		}
		for {
			_, name, found := strings.Cut(comment, token.TextVariablePrefix)
			if !found {
				break
			}
			end := wordEnd(name, 0)
			if end > 0 {
				names = append(names, token.TextVariablePrefix+name[:end])
			}
			comment = name[end:]
		}
		source = after
	}
}

// typeHint is a type of the code: the names in it, and whether it has a ? or there is no type.
type typeHint struct {
	names      []string
	allowsNull bool
}

func (f *file) typeHintAt(i int) typeHint {
	var hint typeHint
	for {
		if f.At(i).In(hintSkips) {
			i = f.Next(i)
		}
		if f.At(i).In(tokens.Promotions) {
			i = f.Next(i)
			continue
		}
		if f.At(i).Is(tokens.NullableType) {
			hint.allowsNull = true
			i = f.Next(i)
		}
		var name strings.Builder
		for ; f.At(i).In(hintNames); i = f.Next(i) {
			name.WriteString(f.At(i).Text)
		}
		if name.Len() == 0 {
			return hint
		}
		hint.names = append(hint.names, name.String())
		if !f.At(i).In(typeOperators) {
			return hint
		}
		i = f.Next(i)
	}
}

func (r noSuperfluousPhpdocTags) isSuperfluous(a *docs.Annotation, declared typeHint, scope docScope) bool {
	typed, described, ok := readParts(a)
	switch {
	case !ok, described:
		return false
	case !typed:
		return true
	}
	documented := scope.comparable(a.TypeList())
	onlyNull := []string{token.TextNull}
	switch {
	case slices.Equal(documented, onlyNull) && !slices.Equal(declared.names, onlyNull):
		return false
	case len(declared.names) == 0 && slices.Equal(documented, []string{token.TextMixed}):
		return !r.allowMixed
	}
	names := slices.Clone(declared.names)
	if declared.allowsNull {
		names = append(names, token.TextNull)
	}
	names = scope.comparable(names)
	if slices.Equal(documented, names) {
		return true
	}
	documented = append(documented, token.TextNull)
	slices.Sort(documented)
	return slices.Equal(documented, names)
}

// readParts tells whether an annotation has a type and a description after its type and variable.
func readParts(a *docs.Annotation) (typed, described, ok bool) {
	s := a.String()
	tag := phpdoc.TextTagMark + a.Tag()
	for star := range len(s) {
		if s[star] != token.CharAsterisk {
			continue
		}
		at := docs.SkipBlanks(s, star+1)
		if !strings.HasPrefix(s[at:], tag) {
			continue
		}
		at += len(tag)
		ends := func(i int) bool { return i == len(s) || docs.IsSpaceAt(s, i) }
		if start := docs.SkipBlanks(s, at); start > at {
			if end := docs.TypesEnd(s, start, ends); end > start {
				return true, isDescribed(s, end, a.Tag()), true
			}
		}
		if ends(at) {
			return false, isDescribed(s, at, a.Tag()), true
		}
	}
	return false, false, false
}

// isDescribed tells whether something is after a type but for the variable and the end of the docblock.
func isDescribed(s string, at int, tag string) bool {
	if tag != docs.TagReturn {
		at = variableEnd(s, at, tag == docs.TagParam)
	}
	start := docs.SkipSpaces(s, at)
	if start == at || start == len(s) {
		return false
	}
	rest := s[start:]
	if stars := strings.TrimLeft(rest, phpdoc.TextWildcard); tag == docs.TagParam && len(stars) < len(rest) {
		return !strings.HasPrefix(stars, token.TextPathSeparator)
	}
	return !strings.HasPrefix(rest, token.TextBlockCommentEnd)
}

// variableEnd gives where the variable after a place ends, or the place when there is none.
func variableEnd(s string, from int, isParam bool) int {
	at := docs.SkipBlanks(s, from)
	if at == from {
		return from
	}
	if isParam {
		for _, mark := range [...]string{phpdoc.TextIntersection, token.TextEllipsis} {
			if strings.HasPrefix(s[at:], mark) {
				at = docs.SkipBlanks(s, at+len(mark))
			}
		}
	}
	if !strings.HasPrefix(s[at:], token.TextVariablePrefix) {
		return from
	}
	end := at + 1
	for end < len(s) && !docs.IsSpaceAt(s, end) {
		end++
	}
	if end == at+1 {
		return from
	}
	return end
}

// comparable gives the whole names of types in lower case and sorted.
func (s docScope) comparable(types []string) []string {
	if len(types) > 0 {
		if of, nullable := strings.CutPrefix(types[0], string(rune(token.CharQuestion))); nullable {
			types = []string{of, token.TextNull}
		}
	}
	names := make([]string, len(types))
	for i, t := range types {
		names[i] = s.wholeName(t)
	}
	slices.Sort(names)
	return names
}

func (s docScope) wholeName(name string) string {
	if strings.Contains(name, phpdoc.TextIntersection) {
		return strings.Join(s.comparable(strings.Split(name, phpdoc.TextIntersection)), phpdoc.TextIntersection)
	}
	if name == token.TextSelf && s.symbol != token.TextNone {
		name = s.symbol
	}
	name = token.ToLowerASCII(name)
	if imported, ok := s.imports[name]; ok {
		return imported
	}
	if whole, ok := strings.CutPrefix(name, token.TextNamespaceSeparator); ok {
		return whole
	}
	if s.namespace == token.TextNone || tokens.IsReservedType(name) {
		return name
	}
	return s.namespace + token.TextNamespaceSeparator + name
}
