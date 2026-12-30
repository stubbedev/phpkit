package fixes

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const headerEnds = token.TextRightParen + phpedit.Spaces

// Continuing gives the texts that code may go on with at an offset of a file: what the fixes of an
// issue write there, and the rest of an inherited method whose declaration is written up to its
// name, which is then all there is. The Inspection is one of Inspect.
func Continuing(s *session.Session, path string, seen session.Inspection, off uint32) (texts []string) {
	line := seen.Src[strings.LastIndexByte(seen.Src[:off], token.CharNewline)+1 : off]
	if header, name, begun := methodBegun(line); begun {
		if text, ok := restOfMethod(s, seen, off, header, name); ok {
			texts = append(texts, text)
		}
		return texts
	}
	for _, issue := range seen.Issues() {
		for _, fix := range For(s, path, seen, issue) {
			if text, ok := addedAt(seen.Src, off, fix.Edits); ok && fix.Path == path && !slices.Contains(texts, text) {
				texts = append(texts, text)
			}
		}
	}
	return texts
}

// addedAt gives what is to be written at an offset for an edit that only adds something, when
// nothing but white space is between the two.
func addedAt(src string, off uint32, edits ast.TextEdits) (string, bool) {
	if len(edits) != 1 {
		return token.TextNone, false
	}
	e := edits[0]
	if e.Span.Start > off || off > e.Span.End || strings.Trim(e.Span.Text(src), phpedit.Spaces) != token.TextNone {
		return token.TextNone, false
	}
	text, ok := strings.CutPrefix(e.Text, src[e.Span.Start:off])
	if !ok {
		// The line of the offset is indented already, as the first one of the text is.
		text = strings.TrimLeft(e.Text, phpedit.Spaces)
	}
	return strings.TrimSuffix(text, src[off:e.Span.End]), strings.Trim(text, phpedit.Spaces) != token.TextNone
}

// restOfMethod goes on from the name of a method as Overriding writes it.
func restOfMethod(s *session.Session, seen session.Inspection, off uint32, header, name string) (string, bool) {
	if after, _, _ := strings.Cut(seen.Src[off:], token.TextNewline); strings.Trim(after, headerEnds) != token.TextNone {
		return token.TextNone, false
	}
	text, ok := Overriding(s, seen, off, name)
	if !ok {
		return token.TextNone, false
	}
	text = strings.ReplaceAll(text, token.TextNewline, token.TextNewline+phpedit.Indentation(seen.Src, off))
	return strings.CutPrefix(text[functionIn(lexer.LexCode(text, seen.Tree.Version)):], header)
}

func functionIn(tokens []lexer.Token) uint32 {
	at := slices.IndexFunc(tokens, func(t lexer.Token) bool { return t.Kind == token.Function })
	return tokens[at].Start
}

// methodBegun reads a line that declares a method up to its name or the parenthesis behind it. The
// header is what it has from the word function on.
func methodBegun(line string) (header, name string, ok bool) {
	tokens := lexer.Significant(lexer.LexCode(line, token.Latest))
	at := slices.IndexFunc(tokens, func(t lexer.Token) bool {
		return !t.Kind.IsVisibility() && t.Kind != token.Static && t.Kind != token.Final
	})
	if at < 0 || tokens[at].Kind != token.Function {
		return token.TextNone, token.TextNone, false
	}
	header, tokens = line[tokens[at].Start:], tokens[at+1:]
	if len(tokens) > 0 && lexer.IsAmpersand(tokens[0].Kind) {
		tokens = tokens[1:]
	}
	if len(tokens) == 2 && tokens[1].Kind == token.LeftParen {
		tokens = tokens[:1]
	}
	if len(tokens) != 1 || !tokens[0].Kind.IsSemiReserved() {
		return token.TextNone, token.TextNone, false
	}
	return header, tokens[0].Text(line), true
}
