package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	methodCreateFromFormat = "createFromFormat"
	resetTime              = string(rune(token.CharBang))
)

var dateTimeClasses = [...]string{token.TextDateTime, token.TextDateTimeImmutable}

type dateTimeCreateFromFormatCall struct{ onKind }

func (dateTimeCreateFromFormatCall) fix(f *file) {
	for _, n := range f.Namespaces() {
		renamed := importsOtherDateTime(f.ImportsIn(n))
		for i := n.ScopeEnd; i > n.Start; i-- {
			if f.At(i).Is(token.DoubleColon) && f.isDateTime(f.Prev(i), n, renamed) {
				f.resetTimeOf(f.Next(i))
			}
		}
	}
}

// importsOtherDateTime tells whether the name of one of the classes stands for another class.
func importsOtherDateTime(imports []tokens.Import) bool {
	for _, use := range imports {
		for _, class := range dateTimeClasses {
			if token.EqualFoldASCII(use.Short, class) && !token.EqualFoldASCII(use.Name, class) {
				return true
			}
		}
	}
	return false
}

func (f *file) isDateTime(i int, n tokens.Namespace, renamed bool) bool {
	class := f.At(i)
	if !class.IsWord(token.Identifier, token.TextDateTime) && !class.IsWord(token.Identifier, token.TextDateTimeImmutable) {
		return false
	}
	if before := f.Prev(i); f.At(before).Is(token.NamespaceSeparator) {
		return !f.At(f.Prev(before)).Is(token.Identifier)
	}
	return n.IsGlobal() && !renamed
}

// resetTimeOf puts a ! at the start of the format that the method at a place is given.
func (f *file) resetTimeOf(method int) {
	open := f.Next(method)
	if !f.At(method).IsWord(token.Identifier, methodCreateFromFormat) || !f.At(open).Is(token.LeftParen) {
		return
	}
	arguments := f.Arguments(open, f.BlockEnd(open))
	if len(arguments) != 2 {
		return
	}
	format := f.trimmed(arguments[0])
	text := f.At(format.Start).Text
	if format.Start != format.End || !f.At(format.Start).Is(token.ConstantString) || len(text) <= len(emptyString) {
		return
	}
	start := strings.IndexAny(text, quoteChars) + 1
	if !strings.HasPrefix(text[start:], resetTime) {
		f.SetText(format.Start, text[:start]+resetTime+text[start:])
	}
}
