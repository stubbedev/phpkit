package csfixer

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const onDoc = onKind(token.DocComment)

// eachDoc makes each docblock what a function gives for its text.
func (f *file) eachDoc(edit func(doc string) string) {
	for i := range f.Len() {
		if t := f.At(i); t.Is(token.DocComment) {
			f.SetText(i, edit(t.Text))
		}
	}
}

// eachDocBlock lets a function change the lines of each docblock.
func (f *file) eachDocBlock(edit func(b *docs.Block)) {
	f.eachDoc(func(doc string) string {
		b := docs.Parse(doc)
		edit(b)
		return b.String()
	})
}

// replaceDocTypes puts what a function gives for each type that is no union or intersection in the
// place of it.
func (f *file) replaceDocTypes(replace func(name string) string) {
	f.eachDocBlock(func(b *docs.Block) {
		for _, a := range b.Tagged(docs.TagsWithTypes...) {
			t := a.Type()
			if t == nil {
				continue
			}
			a.SetTypes([]string{t.Map(func(t docs.Type) docs.Type {
				if t.IsComposite() {
					return t
				}
				if name := replace(t.Text); name != t.Text {
					return docs.ParseType(name)
				}
				return t
			}).Text})
		}
	})
}

// changeDocTypes puts what a function gives for the whole type of each annotation in the place of it,
// and does so for the signature of each @method.
func (f *file) changeDocTypes(change func(t docs.Type) docs.Type) {
	f.eachDocBlock(func(b *docs.Block) {
		for _, a := range b.Tagged(docs.TagsWithTypes...) {
			if t := a.Type(); t != nil {
				a.SetTypes(change(*t).Types())
			}
			line := b.Lines[a.Start]
			if at, ok := line.MethodSignature(); ok {
				signature := change(docs.ParseType(string(line[at.Start:at.End])))
				b.Lines[a.Start] = line[:at.Start] + docs.Line(strings.Join(signature.Types(), phpdoc.TextUnion)) + line[at.End:]
			}
		}
	})
}

// containsFold tells whether a text has another in it that is in lower case, in any case.
func containsFold(s, lower string) bool {
	return strings.Contains(token.ToLowerASCII(s), lower)
}

// replaceGroups puts what a function makes of the groups of each match in its place.
func replaceGroups(pattern *regexp.Regexp, s string, with func(groups []string) string) string {
	return pattern.ReplaceAllStringFunc(s, func(match string) string {
		return with(pattern.FindStringSubmatch(match))
	})
}

func isWordRune(r rune) bool {
	return unicode.In(r, unicode.L, unicode.N, unicode.Mn, unicode.Pc)
}

// wordEnd gives where the letters, digits and underscores from a place on end.
func wordEnd(s string, i int) int {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !isWordRune(r) {
			break
		}
		i += size
	}
	return i
}

// lineBody gives a line without its end when no other end of a line is in it.
func lineBody(line string) (string, bool) {
	body := strings.TrimSuffix(line, token.TextNewline)
	return body, strings.IndexByte(body, token.CharNewline) < 0
}
