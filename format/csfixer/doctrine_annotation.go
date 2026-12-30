package csfixer

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// notDoctrineTags are the tags that are no annotations of Doctrine unless an option says otherwise.
const notDoctrineTags = `
abstract access code deprec encode exception final ingroup inheritdoc inheritDoc magic name toc tutorial private
static staticvar staticVar throw
api author category copyright deprecated example filesource global ignore internal license link method package param
property property-read property-write return see since source subpackage throws todo TODO usedBy uses var version
after afterClass backupGlobals backupStaticAttributes before beforeClass codeCoverageIgnore codeCoverageIgnoreStart
codeCoverageIgnoreEnd covers coversDefaultClass coversNothing dataProvider depends expectedException
expectedExceptionCode expectedExceptionMessage expectedExceptionMessageRegExp group large medium preserveGlobalState
requires runTestsInSeparateProcesses runInSeparateProcess small test testdox ticket
SuppressWarnings noinspection package_version enduml startuml psalm phpstan template fix FIXME fixme override`

const emptyDoctrineString = `""`

// doctrineKind tells what a part of an annotation is. All that is none of the others, as white space, is
// doctrineText.
type doctrineKind uint8

const (
	doctrineText doctrineKind = iota
	doctrineName
	doctrineValue
	doctrineAt
	doctrineOpenBrace
	doctrineCloseBrace
	doctrineOpenParen
	doctrineCloseParen
	doctrineComma
	doctrineEquals
	doctrineColon
	doctrineSign
)

type doctrineToken struct {
	kind doctrineKind
	text string
}

func (t doctrineToken) opens() bool {
	return t.kind == doctrineOpenParen || t.kind == doctrineOpenBrace
}

func (t doctrineToken) closes() bool {
	return t.kind == doctrineCloseParen || t.kind == doctrineCloseBrace
}

func (t doctrineToken) hasNewline() bool {
	return strings.IndexByte(t.text, token.CharNewline) >= 0
}

func (t doctrineToken) isLineText() bool {
	return t.kind == doctrineText && t.hasNewline()
}

// doctrineTokens are the parts of a docblock. What is outside its annotations is text.
type doctrineTokens []doctrineToken

func (l doctrineTokens) String() string {
	var b strings.Builder
	for _, t := range l {
		b.WriteString(t.text)
	}
	return b.String()
}

// next gives the place of the next token that is no text, or tokens.None.
func (l doctrineTokens) next(i int) int {
	for i++; i < len(l); i++ {
		if l[i].kind != doctrineText {
			return i
		}
	}
	return tokens.None
}

func (l doctrineTokens) is(i int, kind doctrineKind) bool {
	return i >= 0 && i < len(l) && l[i].kind == kind
}

// annotationEnd gives where the annotation ends that has its @ at a place, or tokens.None when its
// parentheses do not end.
func (l doctrineTokens) annotationEnd(at int) int {
	open := at + 2
	if l.is(open, doctrineText) && isLinesGap(l[open].text) {
		open++
	}
	if !l.is(open, doctrineOpenParen) {
		return at + 1
	}
	depth := 0
	for i := open; i < len(l); i++ {
		switch l[i].kind {
		case doctrineOpenParen:
			depth++
		case doctrineCloseParen:
			depth--
		}
		if depth == 0 {
			return i
		}
	}
	return tokens.None
}

// isLinesGap tells whether a text is nothing but white space and at most one * at the start of each line.
// It starts with the end of a line when it has any *.
func isLinesGap(text string) bool {
	lineStart := false
	for i := 0; i < len(text); {
		if lineStart && text[i] == token.CharAsterisk {
			lineStart = false
			i++
			continue
		}
		end := docs.SkipSpaces(text, i)
		if end == i {
			return false
		}
		space := text[i:end]
		if i == 0 {
			space = space[:1]
		}
		lineStart = strings.ContainsAny(space, lineEnds)
		i = end
	}
	return true
}

// doctrineAnnotations is what the rules embed that are about these annotations.
type doctrineAnnotations struct {
	onKind
	ignored map[string]bool
}

func newDoctrineAnnotations(o *options) doctrineAnnotations {
	r := doctrineAnnotations{onKind: onDoc, ignored: map[string]bool{}}
	for _, tag := range o.texts(optionIgnoredTags, strings.Fields(notDoctrineTags), nil) {
		r.ignored[tag] = true
	}
	return r
}

// each makes the docblocks of classes and of what they declare what a function makes of their tokens.
func (r doctrineAnnotations) each(f *file, edit func(l doctrineTokens) doctrineTokens) {
	elements := f.Elements()
	for i := range f.Len() {
		if t := f.At(i); t.Is(token.DocComment) && f.isBeforeClassPart(i, elements) {
			f.SetText(i, edit(r.read(t.Text)).String())
		}
	}
}

var (
	classModifiers = tokens.SetOf(token.Abstract, token.Final, token.Readonly)
	beforeElement  = classModifiers.Or(tokens.SetScopes).With(token.Public, token.Protected, token.Private,
		token.NamespaceSeparator, token.Identifier, tokens.NullableType)
)

func (f *file) isBeforeClassPart(i int, elements []tokens.Element) bool {
	i = f.NextNotOf(i, classModifiers.Or(tokens.Comments).With(token.Whitespace))
	if f.At(i).Is(token.Class) {
		return true
	}
	for f.At(i).In(beforeElement) {
		i = f.Next(i)
	}
	at, ok := slices.BinarySearchFunc(elements, i, func(e tokens.Element, i int) int { return e.Index - i })
	return ok && f.At(elements[at].Class).Is(token.Class)
}

// doctrineLexeme is a token with its place and where to read on. A lone " gets an end quote as its text,
// so that its text is longer than what was read.
type doctrineLexeme struct {
	doctrineToken
	start, next int
}

func (l doctrineLexeme) end() int {
	return l.start + len(l.text)
}

func (r doctrineAnnotations) read(doc string) doctrineTokens {
	var all doctrineTokens
	done := 0
	for from := 0; from < len(doc); {
		at := strings.IndexByte(doc[from:], token.CharAt)
		if at < 0 {
			break
		}
		at += from
		from = at + 1
		if at > 0 && !isASCIISpace(doc[at-1]) {
			continue
		}
		annotation, closed := r.annotation(doc, at)
		if !closed {
			break
		}
		if len(annotation) == 0 {
			continue
		}
		for _, l := range annotation {
			if l.start > done {
				all = append(all, doctrineToken{text: doc[done:l.start]})
			}
			all = append(all, l.doctrineToken)
			done = l.end()
		}
		from = done
	}
	if done < len(doc) {
		all = append(all, doctrineToken{text: doc[done:]})
	}
	return all
}

func isASCIISpace(c byte) bool {
	return c < utf8.RuneSelf && docs.IsSpace(rune(c))
}

// annotation gives the parts of the annotation at a place, up to the end of its parentheses, or none
// where there is no annotation. It tells whether the parentheses end.
func (r doctrineAnnotations) annotation(doc string, at int) (parts []doctrineLexeme, closed bool) {
	name, ok := nextDoctrineLexeme(doc, at+1)
	if !ok || name.kind != doctrineName || r.ignored[name.text] {
		return nil, true
	}
	parts = append(parts, doctrineLexeme{doctrineToken{doctrineAt, phpdoc.TextTagMark}, at, at + 1}, name)
	depth := 0
	for l, ok := nextDoctrineLexeme(doc, name.next); ok; l, ok = nextDoctrineLexeme(doc, l.next) {
		if depth == 0 && l.kind != doctrineText && l.kind != doctrineOpenParen {
			break
		}
		parts = append(parts, l)
		switch l.kind {
		case doctrineOpenParen:
			depth++
		case doctrineCloseParen:
			depth--
			if depth == 0 {
				return parts, true
			}
		}
	}
	return parts[:2], depth == 0
}

// nextDoctrineLexeme reads the token at a place or, after white space and *, past it.
func nextDoctrineLexeme(doc string, i int) (doctrineLexeme, bool) {
	for i < len(doc) {
		if doc[i] == token.CharAsterisk {
			i++
			continue
		}
		end := docs.SkipSpaces(doc, i)
		if end == i {
			break
		}
		i = end
	}
	if i >= len(doc) {
		return doctrineLexeme{}, false
	}
	if end := doctrineNameEnd(doc, i); end > i {
		return doctrineLexeme{doctrineToken{doctrineName, doc[i:end]}, i, end}, true
	}
	if end, isNumber := doctrineNumberEnd(doc, i); end > i {
		kind := doctrineText
		if isNumber {
			kind = doctrineValue
		}
		return doctrineLexeme{doctrineToken{kind, doc[i:end]}, i, end}, true
	}
	if doc[i] == token.CharDoubleQuote {
		end, ok := doctrineStringEnd(doc, i)
		if !ok {
			return doctrineLexeme{doctrineToken{doctrineValue, emptyDoctrineString}, i, end}, true
		}
		return doctrineLexeme{doctrineToken{doctrineValue, doc[i:end]}, i, end}, true
	}
	_, size := utf8.DecodeRuneInString(doc[i:])
	return doctrineLexeme{doctrineToken{doctrineSignKind(doc[i]), doc[i : i+size]}, i, i + size}, true
}

func doctrineSignKind(c byte) doctrineKind {
	switch c {
	case token.CharAt:
		return doctrineAt
	case token.CharComma:
		return doctrineComma
	case token.CharLeftParen:
		return doctrineOpenParen
	case token.CharRightParen:
		return doctrineCloseParen
	case token.CharLeftBrace:
		return doctrineOpenBrace
	case token.CharRightBrace:
		return doctrineCloseBrace
	case token.CharEquals:
		return doctrineEquals
	case token.CharColon:
		return doctrineColon
	case token.CharMinus, token.CharBackslash:
		return doctrineSign
	default:
		return doctrineText
	}
}

func isDoctrineLetter(c byte) bool {
	return token.IsLetterASCII(c) || c == token.CharUnderscore
}

// doctrineNameEnd gives where the name at a place ends, which is that place when there is none. A name
// ends with a letter that only digits follow, so that one before a : has it not.
func doctrineNameEnd(s string, start int) int {
	if !isDoctrineLetter(s[start]) && s[start] != token.CharBackslash {
		return start
	}
	letter := tokens.None
	i := start + 1
	for ; i < len(s); i++ {
		c := s[i]
		if isDoctrineLetter(c) {
			letter = i
		} else if !token.IsDigit(c) && c != token.CharColon && c != token.CharBackslash {
			break
		}
	}
	switch {
	case letter != tokens.None:
		return digitsEnd(s, letter+1)
	case isDoctrineLetter(s[start]):
		return start + 1
	default:
		return start
	}
}

func digitsEnd(s string, i int) int {
	for i < len(s) && token.IsDigit(s[i]) {
		i++
	}
	return i
}

// doctrineNumberEnd gives where what looks like a number ends, and whether it is one: not with two dots.
func doctrineNumberEnd(s string, start int) (int, bool) {
	end := digitsEnd(s, signEnd(s, start))
	if end == signEnd(s, start) {
		return start, false
	}
	dots := 0
	for end < len(s) && s[end] == token.CharDot && digitsEnd(s, end+1) > end+1 {
		end = digitsEnd(s, end+1)
		dots++
	}
	if end < len(s) && token.LowerASCII(s[end]) == token.CharLowerE {
		if digits := signEnd(s, end+1); digitsEnd(s, digits) > digits {
			end = digitsEnd(s, digits)
		}
	}
	return end, dots < 2
}

func signEnd(s string, i int) int {
	if i < len(s) && (s[i] == token.CharPlus || s[i] == token.CharMinus) {
		return i + 1
	}
	return i
}

// doctrineStringEnd gives where the string at a place ends, in which "" stands for a quote. Without an
// end it is the quote alone.
func doctrineStringEnd(s string, start int) (int, bool) {
	for i := start + 1; ; {
		quote := strings.IndexByte(s[i:], token.CharDoubleQuote)
		if quote < 0 {
			return start + 1, false
		}
		i += quote + 1
		if i == len(s) || s[i] != token.CharDoubleQuote {
			return i, true
		}
		i++
	}
}
