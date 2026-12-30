// Package declaring reads what a language of templates declares, such as its filters, from PHP whose
// functions have names that PHP does not allow.
package declaring

import (
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Lexer takes all that stands between the word function and the parameters for the name.
func Lexer(dst []lexer.Token, src string, version token.Version) []lexer.Token {
	begun := len(dst)
	read := lexer.AppendSyntax(dst, src, version)
	out := read[:begun]
	for _, t := range read[begun:] {
		last := len(out) - 1
		switch {
		case last >= begun && out[last].Kind == token.Function && t.Kind != token.LeftParen:
			t.Kind = token.Identifier
		case last > begun && out[last-1].Kind == token.Function && out[last].End == t.Start && t.Kind != token.LeftParen:
			out[last].End = t.End
			continue
		}
		out = append(out, t)
	}
	return out
}
