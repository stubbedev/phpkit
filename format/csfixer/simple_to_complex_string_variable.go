package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type simpleToComplexStringVariable struct{ onKind }

func (simpleToComplexStringVariable) fix(f *file) {
	for i := f.Len() - 3; i > 0; i-- {
		name := f.At(i + 1)
		if !f.At(i).Is(token.DollarOpenCurlyBraces) || !name.Is(token.StringVarname) {
			continue
		}
		end := f.BlockEnd(i)
		if before, ok := strings.CutSuffix(f.At(i-1).Text, token.TextVariablePrefix); ok &&
			!strings.HasSuffix(before, token.TextNamespaceSeparator) {
			f.Set(i-1, tokens.Token{Kind: token.EncapsedAndWhitespace, Text: before + escapedDollar})
		}
		f.Set(i, tokens.Of(token.LeftBrace).WithKind(token.CurlyOpen))
		f.Set(i+1, tokens.Token{Kind: token.Variable, Text: token.TextVariablePrefix + name.Text})
		f.Set(end, f.At(end).WithKind(tokens.CurlyClose))
	}
}
