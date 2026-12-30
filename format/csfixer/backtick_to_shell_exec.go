package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionShellExec = "shell_exec"
	shellQuotes       = string(rune(token.CharBacktick)) + doubleQuoteText + singleQuoteText
)

type backtickToShellExec struct{ onKind }

func (backtickToShellExec) fix(f *file) {
	backtick := tokens.SetOf(token.Backtick)
	for end := f.PrevOf(f.Len(), backtick); end != tokens.None; end = f.PrevOf(end, backtick) {
		start := f.PrevOf(end, backtick)
		if start == tokens.None {
			return
		}
		if call := shellExec(f.Copy(start+1, end-1)); call != nil {
			f.Override(start, end, call)
		}
		end = start
	}
}

// shellExec gives the call that does what the command between two backticks does, or nil when that has
// quotes.
func shellExec(command []tokens.Token) []tokens.Token {
	call := make([]tokens.Token, 0, len(command)+5)
	call = append(call, tokens.Name(functionShellExec), tokens.Of(token.LeftParen))
	single := len(command) == 1
	if !single {
		call = append(call, tokens.Of(token.DoubleQuote))
	}
	for _, t := range command {
		if t.Is(token.EncapsedAndWhitespace) {
			if strings.ContainsAny(t.Text, shellQuotes) {
				return nil
			}
			if single {
				t = tokens.Token{Kind: token.ConstantString, Text: doubleQuoteText + t.Text + doubleQuoteText}
			}
		}
		call = append(call, t)
	}
	if !single {
		call = append(call, tokens.Of(token.DoubleQuote))
	}
	return append(call, tokens.Of(token.RightParen))
}
