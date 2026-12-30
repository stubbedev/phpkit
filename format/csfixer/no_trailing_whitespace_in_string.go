package csfixer

import "github.com/stubbedev/phpkit/token"

type noTrailingWhitespaceInString struct{ onAny }

func (noTrailingWhitespaceInString) fix(f *file) {
	last := f.Len() - 1
	for i := last; i >= 0; i-- {
		t := f.At(i)
		if !t.In(textContents) {
			continue
		}
		ends := beforeNewline
		if i == last && t.Is(token.InlineHTML) {
			ends = beforeNewlineOrEnd
		}
		text := withoutTrailingBlanks(t.Text, ends)
		if text == t.Text {
			continue
		}
		if before := f.At(i - 1); t.Is(token.InlineHTML) && before.Is(token.CloseTag) && before.Text == token.TextCloseTag {
			size := 0
			if text != token.TextNone {
				size = newWordText(text).newlineSize(0)
			}
			f.SetText(i-1, before.Text+text[:size])
			text = text[size:]
		}
		f.SetText(i, text)
	}
}
