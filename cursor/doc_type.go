package cursor

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// anyName stands where a name is to be written, so that a comment can be read without it.
const anyName = "Z"

// afterType makes a method of a type, without which @method has none. It is prose after others.
const afterType = " z()"

const closedCallable = token.TextRightParen + ": " + anyName

// DocTypeAt tells whether a type can be named at the end of a docblock that is read up to the
// cursor, and gives what is there of the name: that of a class, or a word like non-empty-string.
func DocTypeAt(comment string) (partial string, ok bool) {
	start := len(comment)
	for start > 0 && (lexer.IsLabelChar(comment[start-1]) || comment[start-1] == token.CharBackslash || comment[start-1] == token.CharMinus) {
		start--
	}
	partial = comment[start:]
	if partial == token.TextNone || partial[len(partial)-1] == token.CharMinus {
		comment += anyName
	}
	comment += closers(comment[strings.LastIndexByte(comment, token.CharAt)+1:]) + afterType
	phpdoc.Inspect(func(doc *phpdoc.Doc) {
		doc.Parse(comment, ast.Span{End: uint32(len(comment))})
		for name := range doc.Names() {
			ok = ok || name.Span().Start == uint32(start) && strings.HasPrefix(name.Text(), partial)
		}
	})
	return partial, ok
}

// closers closes the brackets that a text leaves open, and gives a callable the result that it
// is not one without.
func closers(text string) string {
	var open []string
	for i := range len(text) {
		switch text[i] {
		case token.CharLeftParen:
			if i > 0 && lexer.IsLabelChar(text[i-1]) {
				open = append(open, closedCallable)
				continue
			}
			open = append(open, token.TextRightParen)
		case token.CharLeftBrace:
			open = append(open, token.TextRightBrace)
		case token.CharLeftBracket:
			open = append(open, token.TextRightBracket)
		case token.CharLessThan:
			open = append(open, token.TextGreaterThan)
		case token.CharRightParen, token.CharRightBrace, token.CharRightBracket, token.CharGreaterThan:
			open = open[:max(len(open)-1, 0)]
		}
	}
	slices.Reverse(open)
	return strings.Join(open, token.TextNone)
}

// DocAt gives the docblock that an offset is in.
func DocAt(tree *ast.File, off uint32) (ast.DocComment, bool) {
	for doc := range tree.Docs() {
		if doc.Doc.Start < off && off < doc.Doc.End {
			return doc, true
		}
	}
	return ast.DocComment{}, false
}
