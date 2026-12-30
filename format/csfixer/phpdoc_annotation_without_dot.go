package csfixer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

type phpdocAnnotationWithoutDot struct{ onKind }

var tagsWithoutDot = []string{docs.TagThrows, docs.TagReturn, docs.TagParam, tagInternal, tagDeprecated, docs.TagVar}

func (phpdocAnnotationWithoutDot) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) {
		for _, a := range b.Tagged(tagsWithoutDot...) {
			if after := a.End + 1; after < len(b.Lines) && !startsWithStar(b.Lines[after]) || !isSentence(a.String()) {
				continue
			}
			last := string(b.Lines[a.End])
			b.Lines[a.End] = docs.Line(last[:strings.LastIndexAny(last, fullStops)] + token.TextNewline)
			b.Lines[a.Start] = docs.Line(lowerDescription(a, string(b.Lines[a.Start])))
		}
	})
}

func startsWithStar(l docs.Line) bool {
	text := strings.TrimLeft(string(l), tokens.Blanks)
	return text != token.TextNone && text[0] == token.CharAsterisk
}

// isSentence tells whether the only full stop of a text is at its end.
func isSentence(text string) bool {
	at := strings.IndexAny(text, fullStops)
	if at < 0 {
		return false
	}
	_, size := utf8.DecodeRuneInString(text[at:])
	return text[docs.SkipBlanks(text, at+size):] == token.TextNewline
}

// lowerDescription makes the first letter of what an annotation says small, unless a capital follows.
func lowerDescription(a *docs.Annotation, line string) string {
	at := descriptionStart(a, line)
	if _, single := lineBody(line); at < 0 || !single {
		return line
	}
	first, size := utf8.DecodeRuneInString(line[at:])
	next, _ := utf8.DecodeRuneInString(line[at+size:])
	if !unicode.Is(unicode.Lu, first) || !unicode.In(next, unicode.Ll, unicode.Zs) {
		return line
	}
	return line[:at] + strings.ToLower(line[at:at+size]) + line[at+size:]
}

func descriptionStart(a *docs.Annotation, line string) int {
	at := docs.SkipSpaces(line, 0)
	if !strings.HasPrefix(line[at:], phpdoc.TextWildcard) {
		return tokens.None
	}
	at = docs.SkipSpaces(line, at+1)
	if !strings.HasPrefix(line[at:], phpdoc.TextTagMark) {
		return tokens.None
	}
	tagEnd := wordEnd(line, at+1)
	at = docs.SkipSpaces(line, tagEnd)
	if at == tagEnd || !a.HasTypes() {
		return at
	}
	types := strings.Join(a.TypeList(), phpdoc.TextUnion)
	if types == token.TextNone {
		if _, size := utf8.DecodeRuneInString(line[tagEnd:]); tagEnd+size == at {
			return tokens.None
		}
	} else {
		if !strings.HasPrefix(line[at:], types) {
			return tokens.None
		}
		typesEnd := at + len(types)
		at = docs.SkipSpaces(line, typesEnd)
		if at == typesEnd {
			return tokens.None
		}
	}
	if strings.HasPrefix(line[at:], token.TextVariablePrefix) {
		nameEnd := wordEnd(line, at+1)
		if after := docs.SkipSpaces(line, nameEnd); nameEnd > at+1 && after > nameEnd {
			return after
		}
	}
	return at
}
