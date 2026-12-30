package cursor

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const docTagStops = phpdoc.TextTagMark + phpedit.Spaces

// Typing is a name that is being written.
type Typing struct {
	// Span is what is there of it up to the cursor, with the namespaces and the $ of a variable.
	Span ast.Span
	// Access is the ->, ?-> or :: before the name of a member, and token.Invalid without one.
	Access token.Kind
	// Called tells that the parentheses of a call follow already.
	Called bool
}

var accesses = [...]token.Kind{token.NullsafeObjectOperator, token.ObjectOperator, token.DoubleColon}

// TypingAt gives the name that ends at an offset, which may be empty. It only looks at the text
// around, and so also reads a file that does not parse yet.
func TypingAt(src string, off uint32) Typing {
	at := ast.Span{Start: off, End: off}
	for at.Start > 0 && (lexer.IsLabelChar(src[at.Start-1]) || src[at.Start-1] == token.CharBackslash) {
		at.Start--
	}
	if at.Start > 0 && src[at.Start-1] == token.CharDollar {
		at.Start--
	}
	is := Typing{Span: at, Called: strings.HasPrefix(strings.TrimLeft(src[off:], phpedit.Blanks), token.TextLeftParen)}
	before := strings.TrimRight(src[:at.Start], phpedit.Spaces)
	for _, access := range accesses {
		if strings.HasSuffix(before, access.Text()) {
			is.Access = access
			break
		}
	}
	return is
}

// DocTagAt gives what is there of a tag that is being written in a docblock, from its @ on.
func DocTagAt(tree *ast.File, src string, off uint32) (ast.Span, bool) {
	doc, ok := DocAt(tree, off)
	if !ok {
		return ast.Span{}, false
	}
	at := strings.LastIndexAny(src[doc.Doc.Start:off], docTagStops)
	if at < 0 || src[doc.Doc.Start+uint32(at)] != token.CharAt {
		return ast.Span{}, false
	}
	return ast.Span{Start: doc.Doc.Start + uint32(at), End: off}, true
}
