package csfixer

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	patternSingleVar = "^/\\*\\*" + patternBlank + "*@var" + patternBlank + "+(" + patternNotSpace + "+)" + patternBlank +
		"*(\\$" + patternNotSpace + "+)?" + patternBlank + "*([^\\n]*)\\*/$"
	singleVarStart = token.TextDocCommentStart + oneSpace + varAnnotationText
)

var singleVar = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternSingleVar) })

type phpdocSingleLineVarSpacing struct{ onAny }

func (phpdocSingleLineVarSpacing) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.IsComment() || t.HasNewline() || !strings.Contains(t.Text, varAnnotationText) {
			continue
		}
		parts := singleVar().FindStringSubmatch(t.Text)
		if parts == nil {
			continue
		}
		parts[0] = singleVarStart
		given := slices.DeleteFunc(parts, func(part string) bool { return part == token.TextNone })
		text := strings.TrimRight(strings.Join(given, oneSpace), tokens.Blanks) + docCommentClose
		if text != t.Text {
			f.Set(i, t.WithKind(token.DocComment).WithText(text))
		}
	}
}
