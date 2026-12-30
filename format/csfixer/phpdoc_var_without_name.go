package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

type phpdocVarWithoutName struct{}

var propertyModifiers = tokens.SetScopes.With(token.Private, token.Protected, token.Public, token.Var, token.Readonly)

func (phpdocVarWithoutName) candidate(l *tokens.List) bool {
	return l.Found(token.DocComment) && l.FoundAny(classOrTrait)
}

func (phpdocVarWithoutName) fix(f *file) {
	for i := range f.Len() {
		doc := f.At(i)
		if !doc.Is(token.DocComment) {
			continue
		}
		next := f.Next(i)
		if f.At(next).Is(token.Static) {
			next = f.Next(next)
		}
		if !f.At(next).In(propertyModifiers) {
			continue
		}
		b := docs.Parse(doc.Text)
		nested := nestedLines(b.Lines)
		for _, a := range b.Tagged(docs.TagType, docs.TagVar) {
			if !nested[a.Start] {
				b.Lines[a.Start] = docs.Line(withoutVariables(string(b.Lines[a.Start])))
			}
		}
		f.SetText(i, b.String())
	}
}

// nestedLines tells of each line whether it is between a line that ends with { and one that is only }.
func nestedLines(lines []docs.Line) []bool {
	nested := make([]bool, len(lines))
	level := 0
	for i, l := range lines {
		line := strings.TrimSuffix(string(l), token.TextNewline)
		if closesNested(line) {
			level--
		}
		nested[i] = level > 0
		if start, ok := strings.CutSuffix(line, string(rune(token.CharLeftBrace))); ok && docs.EndsWithSpace(start) {
			level++
		}
	}
	return nested
}

func closesNested(line string) bool {
	star := strings.LastIndexByte(line, token.CharAsterisk)
	return star >= 0 && line[docs.SkipSpaces(line, star+1):] == inlineTagEnd
}

func withoutVariables(line string) string {
	var names []string
	for at := 0; ; {
		next := strings.Index(line[at:], spacedVariable)
		if next < 0 {
			break
		}
		start := at + next
		at = start + len(spacedVariable)
		if end := docs.IdentifierEnd(line, at); end > 0 {
			if line[start+1:end] != phpdoc.TextThis {
				names = append(names, line[start:end])
			}
			at = end
		}
	}
	for _, name := range names {
		line = strings.ReplaceAll(line, name, token.TextNone)
	}
	return line
}

const spacedVariable = oneSpace + token.TextVariablePrefix
