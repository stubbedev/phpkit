package csfixer

import "github.com/stubbedev/phpkit/format/internal/tokens"

type blankLineAfterOpeningTag struct{ onlyPHP }

func (blankLineAfterOpeningTag) fix(f *file) {
	if !f.hasLines() {
		return
	}
	tag := f.openTag()
	f.breakAfterOpenTag(tag)
	after := tag + 1
	switch t := f.At(after); {
	case !f.Has(after):
	case !t.IsWhitespace():
		f.Insert(after, tokens.Space(f.Newline))
	case !t.HasNewline():
		f.Set(after, tokens.Space(f.Newline+t.Text))
	}
}
