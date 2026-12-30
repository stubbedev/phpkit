package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noBlankLinesAfterPhpdoc struct{ onKind }

var notDocumented = tokens.Comments.With(token.Break, token.Continue, token.Declare, token.Goto, token.Include,
	token.IncludeOnce, token.Namespace, token.Require, token.RequireOnce, token.Return, token.Throw, token.Use)

func (noBlankLinesAfterPhpdoc) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.DocComment) || f.NextNonSpace(i) != i+2 || f.At(i+2).In(notDocumented) {
			continue
		}
		space := f.At(i + 1).Text
		if strings.Count(space, token.TextNewline) > 1 {
			f.SetText(i+1, space[strings.LastIndexByte(space, token.CharNewline):])
		}
	}
}
