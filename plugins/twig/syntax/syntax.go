// Package syntax reads the templates of Twig as PHP that stands where the template has it.
//
// What Twig writes in another way becomes tokens of PHP in the same order, and what PHP has nothing
// for an ast.TemplateUse: a member, a filter, a test, a function, an operator such as "in", and a tag
// that is no statement of PHP. What is only implied, such as the parentheses that the precedence of
// Twig asks for, becomes tokens without text.
package syntax

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

// Extension is how the names of templates end.
const Extension = ".twig"

// CommentOpen and CommentClose are around what is no part of a template.
const (
	CommentOpen  = "{#"
	CommentClose = "#}"
)

const (
	// Slice is the name that the filter of a[1:2] has, and SliceStart that of a[:2], which has no
	// start among its arguments.
	Slice      = "["
	SliceStart = "[:"
	// WordNone is null.
	WordNone = "none"
	// WordMissing ends the words by which a tag goes on without its template.
	WordMissing = "missing"
)

const (
	tagOpen           = "{%"
	tagClose          = "%}"
	echoOpen          = "{{"
	echoClose         = "}}"
	interpolationOpen = "#{"
	trims             = "-~"
	lineEnds          = "\r\n"
	blank             = " "
	codeMark          = "{"
	codeOrMarkup      = "{<"
	spaces            = token.TextBlanks + lineEnds + "\v\f"
)

// Lexer reads templates with the syntax of Twig and what an application adds to it.
func Lexer(own Additions) lexer.Func {
	return func(dst []lexer.Token, src string, _ token.Version) []lexer.Token {
		r := reader{src: src, tokens: dst, own: own}
		r.read()
		return r.tokens
	}
}

type reader struct {
	src    string
	tokens []lexer.Token
	pos    int
	// html is where the text begins that has no token yet.
	html int
	// closing is what ends the code that pos is in.
	closing string
	// braces counts the open ones, within which }} ends mappings and no echo.
	braces int
	own    Additions
	// missing tells that an expression lacked a part since it was last unset.
	missing bool
	// forks are the open tags that an else may belong to.
	forks []fork
	// imports are the names that the code has for macros, of which the scope says which are seen.
	imports []imported
	scope   scope
	// around are the scopes that the open blocks, macros and embeds are in.
	around []scope
	// parts are filled if they are asked for.
	parts []naming.Part
	// calls are those of macros and blocks, and tested are the names that the template asks for whether
	// they are there.
	calls  []calling
	tested []naming.UsedWithin
	// adapted tells that the tag is one of an application, which may find templates in its own way.
	adapted bool
	// components are those that tags stand for, if they are asked for.
	components *[]naming.Tag
}

func (r *reader) read() {
	marks := codeMark
	if r.own.Components != nil {
		marks = codeOrMarkup
	}
	for {
		at := strings.IndexAny(r.src[r.pos:], marks)
		if at < 0 {
			break
		}
		r.implies(at)
		r.pos += at
		if r.src[r.pos] == token.CharLessThan {
			r.markup()
		} else if !r.code() {
			r.pos++
		}
	}
	r.text(len(r.src))
}

// text adds what stands before a place and is no code.
func (r *reader) text(to int) {
	if to > r.html {
		r.word(token.InlineHTML, r.html, to)
	}
	r.html = to
}

// code reads what begins with a brace, unless that is text.
func (r *reader) code() bool {
	begin := r.pos
	if begin+1 == len(r.src) {
		return false
	}
	switch r.src[begin+1] {
	case token.CharHash:
		r.text(begin)
		r.pos = begin + endOf(r.src[begin:], CommentClose)
		r.word(token.Comment, begin, r.pos)
	case token.CharLeftBrace:
		r.text(begin)
		r.begin(token.OpenTagWithEcho, echoClose)
		r.expression(bindsLowest)
		r.end()
	case token.CharPercent:
		r.text(begin)
		r.begin(token.OpenTag, tagClose)
		raw := r.is(tagVerbatim)
		r.tag()
		r.end()
		if raw {
			r.html = r.pos
			r.pos += rawLength(r.src[r.pos:])
			return true
		}
	default:
		return false
	}
	r.html = r.pos
	return true
}

// endOf gives where a mark ends, and the end of the text without one.
func endOf(s, mark string) int {
	if at := strings.Index(s, mark); at >= 0 {
		return at + len(mark)
	}
	return len(s)
}

// rawLength measures the text before {% endverbatim %}.
func rawLength(s string) int {
	for at := 0; ; at += len(tagOpen) {
		next := strings.Index(s[at:], tagOpen)
		if next < 0 {
			return len(s)
		}
		at += next
		if phrase(strings.TrimLeft(strings.TrimLeft(s[at+len(tagOpen):], trims), spaces), tagEndVerbatim) > 0 {
			return at
		}
	}
}

func (r *reader) begin(kind token.Kind, closing string) {
	to := r.pos + len(closing)
	if to < len(r.src) && strings.IndexByte(trims, r.src[to]) >= 0 {
		to++
	}
	r.word(kind, r.pos, to)
	r.pos, r.closing, r.braces = to, closing, 0
}

// end closes the code. The parser tells of what is left in it, which is not of the language.
func (r *reader) end() {
	r.braces = 0
	for {
		l := r.peek()
		r.take(l)
		if l.form == formEnd {
			return
		}
	}
}

func (r *reader) word(kind token.Kind, from, to int) {
	r.tokens = append(r.tokens, lexer.Token{Kind: kind, Start: uint32(from), End: uint32(to)})
}

// imply adds tokens without text behind the last one.
func (r *reader) imply(kinds ...token.Kind) {
	at := int(r.tokens[len(r.tokens)-1].End)
	for _, kind := range kinds {
		r.word(kind, at, at)
	}
}

// use takes the name of what the language has in place of PHP.
func (r *reader) use(as token.Kind, l lexeme) {
	r.word(as, l.from, l.from)
	r.takeAs(token.Identifier, l)
}

func (r *reader) take(l lexeme) { r.takeAs(specs[l.form].kind, l) }

func (r *reader) takeAs(kind token.Kind, l lexeme) {
	r.word(kind, l.from, l.to)
	r.pos = l.to
}

// takeText adds a word as the string that it stands for, which has no quotes.
func (r *reader) takeText(l lexeme) {
	r.word(token.DoubleQuote, l.from, l.from)
	r.takeAs(token.EncapsedAndWhitespace, l)
	r.imply(token.DoubleQuote)
}

// accept takes the next lexeme if it is of a form.
func (r *reader) accept(f form) bool {
	l := r.peek()
	if l.form != f {
		return false
	}
	r.take(l)
	return true
}

func (r *reader) textOf(l lexeme) string { return r.src[l.from:l.to] }

// is tells whether a word is next.
func (r *reader) is(word string) bool {
	l := r.peek()
	return l.form == formName && r.textOf(l) == word
}

// peek gives the next lexeme. Code that is not closed ends where the next one begins.
func (r *reader) peek() lexeme {
	r.blanks()
	l, length := lexeme{from: r.pos, to: r.pos}, 0
	if rest := r.src[r.pos:]; rest != token.TextNone {
		if length = r.closes(rest); length == 0 && !r.opens(rest) {
			l.form, length = lex(rest)
		}
	}
	l.to += length
	return l
}

// behind gives the lexeme after one that was not taken yet.
func (r *reader) behind(l lexeme) lexeme {
	pos, taken := r.pos, len(r.tokens)
	r.pos = l.to
	next := r.peek()
	r.pos, r.tokens = pos, r.tokens[:taken]
	return next
}

func (r *reader) blanks() {
	for r.pos < len(r.src) {
		switch c := r.src[r.pos]; {
		case strings.IndexByte(spaces, c) >= 0:
			r.pos++
		case c == token.CharHash:
			to := r.pos + lineEnd(r.src[r.pos:])
			r.word(token.Comment, r.pos, to)
			r.pos = to
		default:
			return
		}
	}
}

func (r *reader) closes(rest string) int {
	trimmed := 0
	if strings.IndexByte(trims, rest[0]) >= 0 {
		trimmed = 1
	}
	if !strings.HasPrefix(rest[trimmed:], r.closing) || r.closing == echoClose && r.braces > 0 {
		return 0
	}
	return trimmed + len(r.closing)
}

func (r *reader) opens(rest string) bool {
	return strings.HasPrefix(rest, tagOpen) || r.braces == 0 && strings.HasPrefix(rest, echoOpen)
}
