package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var echoWords = tokens.SetOf(token.Echo, token.Print)

func newEchoTagSyntax(o *options) fixer {
	format := o.choice(optionFormat, valueLong, valueLong, valueShort)
	function := o.choice(optionLongFunction, valueEcho, valueEcho, valuePrint)
	simpleOnly := o.flag(optionShortenSimpleStatementsOnly, true)
	if format == valueShort {
		return shortEchoTag{onAny(echoWords), simpleOnly}
	}
	word := tokens.Of(token.Echo)
	if function == valuePrint {
		word = tokens.Of(token.Print)
	}
	return longEchoTag{onKind(token.OpenTagWithEcho), word}
}

type shortEchoTag struct {
	onAny
	simpleOnly bool
}

func (r shortEchoTag) fix(f *file) {
	for i := 0; i < f.Len(); i++ {
		if !f.At(i).Is(token.OpenTag) {
			continue
		}
		echo := f.Next(i)
		if echo == tokens.None {
			return
		}
		if !f.At(echo).In(echoWords) || r.simpleOnly && f.hasMoreStatements(echo) {
			i = echo
			continue
		}
		f.Set(i, tokens.Of(token.OpenTagWithEcho))
		f.EnsureSpaceAt(i+1, 0, token.TextNone)
		f.clearSpaceBeforeEcho(echo)
		f.ClearMerging(echo)
	}
}

// hasMoreStatements tells whether anything follows the statement at a place before PHP ends.
func (f *file) hasMoreStatements(i int) bool {
	ended := false
	for i++; i < f.Len(); i++ {
		switch t := f.At(i); {
		case t.Is(token.CloseTag):
			return false
		case t.Is(token.Semicolon):
			ended = true
		case ended && !t.IsWhitespace():
			return true
		}
	}
	return false
}

func (f *file) clearSpaceBeforeEcho(echo int) {
	space := f.PrevNonEmpty(echo)
	if !f.At(space).IsWhitespace() {
		return
	}
	before := f.At(f.PrevNonEmpty(space))
	if !before.Is(token.Comment) || strings.HasSuffix(before.Text, token.TextBlockCommentEnd) {
		f.Clear(space)
	}
}

type longEchoTag struct {
	onKind
	word tokens.Token
}

func (r longEchoTag) fix(f *file) {
	tag := tokens.Token{Kind: token.OpenTag, Text: codeStart}
	echoTags := tokens.SetOf(token.OpenTagWithEcho)
	for i := f.NextOf(tokens.None, echoTags); i != tokens.None; i = f.NextOf(i, echoTags) {
		f.Set(i, tag)
		if f.At(i + 1).IsWhitespace() {
			f.Insert(i+1, r.word)
		} else {
			f.Insert(i+1, r.word, tokens.Space(oneSpace))
		}
	}
}
