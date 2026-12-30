package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	aliasJoin    = oneSpace + token.TextAs + oneSpace
	statementEnd = string(rune(token.CharSemicolon))
)

type singleImportPerStatement struct {
	onKind
	splitGroups bool
}

func newSingleImportPerStatement(o *options) fixer {
	return singleImportPerStatement{onKind: onKind(token.Use), splitGroups: o.flag(optionGroupToSingleImports, true)}
}

func (r singleImportPerStatement) fix(f *file) {
	for _, use := range slices.Backward(f.UseStatements()) {
		end := f.NextOf(use, statementEnds)
		switch {
		case !f.At(f.Prev(end)).Is(tokens.GroupImportClose):
			f.splitImports(use, end)
		case r.splitGroups:
			f.splitImportGroup(use, end)
		}
	}
}

func (f *file) splitImports(use, end int) {
	lead := []tokens.Token{tokens.Of(token.Use), tokens.Space(oneSpace)}
	if kind := f.At(f.Next(use)); kind.In(importKeywords) {
		lead = append(lead, kind.WithText(token.ToLowerASCII(kind.Text)), tokens.Space(oneSpace))
	}
	for i := end - 1; i > use; i-- {
		if !f.At(i).Is(token.Comma) {
			continue
		}
		f.Set(i, tokens.Of(token.Semicolon))
		i = f.Next(i)
		f.Insert(i, lead...)
		line := tokens.Space(f.Newline + f.DetectIndent(use))
		if before := f.At(i - 1); before.IsWhitespace() {
			f.Set(i-1, line)
		} else if !before.HasNewline() {
			f.Insert(i, line)
		}
	}
}

func (f *file) splitImportGroup(use, end int) {
	prefix, open, comment := f.importGroupHead(use)
	closing := f.BlockEnd(open)
	statements := f.groupImports(prefix, open, closing)
	if comment != token.TextNone {
		statements[0] += oneSpace + comment
	}
	f.ClearRange(use, closing)
	if f.At(end).Is(token.Semicolon) {
		f.Clear(end)
	}
	f.Insert(use, f.lexCode(strings.Join(statements, f.Newline))...)
}

// lexCode gives the tokens of code without a tag before it.
func (f *file) lexCode(code string) []tokens.Token {
	l := tokens.Lex(codeStart+code, f.Version)
	return l.Copy(1, l.Len()-1)
}

// importGroupHead gives what a use statement has between its keyword and the { at a place, and the
// comments there.
func (f *file) importGroupHead(use int) (prefix string, open int, comment string) {
	var head, comments strings.Builder
	for i := use + 1; ; i++ {
		switch t := f.At(i); {
		case t.Is(tokens.GroupImportOpen):
			return strings.TrimRight(head.String(), tokens.Blanks), i, comments.String()
		case t.IsComment():
			comments.WriteString(t.Text)
			if !f.At(i-1).IsWhitespace() && !f.At(i+1).IsWhitespace() {
				head.WriteString(oneSpace)
			}
		case t.IsWhitespace():
			head.WriteString(oneSpace)
		default:
			head.WriteString(t.Text)
		}
	}
}

func (f *file) groupImports(prefix string, open, closing int) []string {
	var statements []string
	statement := prefix
	for i := open + 1; i <= closing; i++ {
		t := f.At(i)
		if t.Is(token.Comma) && f.At(f.Next(i)).Is(tokens.GroupImportClose) {
			continue
		}
		if t.Is(token.Comma) || t.Is(tokens.GroupImportClose) {
			statements = append(statements, token.TextUse+statement+statementEnd)
			statement = prefix
			continue
		}
		if t.IsWhitespace() {
			switch next := f.At(f.Next(i)); {
			case next.Is(token.As):
				statement += aliasJoin
				i += 2
			case next.Is(tokens.FunctionImport):
				statement = oneSpace + token.TextFunction + statement
				i += 2
			case next.Is(tokens.ConstImport):
				statement = oneSpace + token.TextConst + statement
				i += 2
			}
			if t.IsWhitespaceOf(token.TextBlanks) || !strings.HasPrefix(f.At(i-1).Text, token.TextLineComment) {
				continue
			}
		}
		statement += t.Text
	}
	return statements
}
