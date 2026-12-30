package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	inlineInheritdoc = "{" + inheritdocAnnotation + "}"
	sentenceEnds     = ".:。!?¡¿！？"
	fullStop         = "."
)

type phpdocSummary struct{ onKind }

func (phpdocSummary) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) {
		end := b.SummaryEnd()
		if end < 0 {
			return
		}
		text := strings.TrimRight(string(b.Lines[end]), tokens.Blanks)
		if endsSentence(text) || end != 1 && (!b.IsMultiLine() || introducesList(b.Lines[1])) {
			return
		}
		b.Lines[end] = docs.Line(text + fullStop + f.Newline)
	})
}

func introducesList(line docs.Line) bool {
	text := strings.TrimRight(string(line), tokens.Blanks)
	return text != token.TextNone && text[len(text)-1] == token.CharColon
}

// endsSentence goes by the last byte, as PHP does: that of any of the characters will do.
func endsSentence(text string) bool {
	return strings.IndexByte(sentenceEnds, text[len(text)-1]) >= 0 || containsFold(text, inlineInheritdoc)
}
