// Package blade reads the templates of Laravel as PHP that stands where the template has it.
//
// What a directive implies becomes tokens without text, so that @isset($a) is if (isset($a)):, and
// one that calls Laravel is a call of a function with the name of the directive, as @include().
package blade

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Extension is how the names of templates end.
const Extension = ".blade.php"

// Name is what editors call the language.
const Name = "blade"

// CommentOpen and CommentClose are around what is no part of a template.
const (
	CommentOpen  = "{{--"
	CommentClose = "--}}"
)

const (
	rawOpen       = "{!!"
	rawClose      = "!!}"
	escapedOpen   = "{{{"
	escapedClose  = "}}}"
	echoOpen      = "{{"
	echoClose     = "}}"
	at            = "@"
	endPHP        = "@endphp"
	endVerbatim   = "@endverbatim"
	componentOpen = "<x-"
	colonOpen     = "<x:"
	assign        = "="
	marks         = "@{<>:"
	quotes        = token.TextQuotes
	parenMarks    = "()" + token.TextQuotes
	semicolon     = ";"
	lineEnds      = "\r\n"
	spaces        = token.TextBlanks + lineEnds
)

var echoes = [...]struct{ open, close string }{{rawOpen, rawClose}, {escapedOpen, escapedClose}, {echoOpen, echoClose}}

// Lexer reads templates with the directives of Laravel and those of an application.
func Lexer(custom Custom) lexer.Func {
	own := custom.directives()
	return func(dst []lexer.Token, src string, version token.Version) []lexer.Token {
		r := reader{src: src, version: version, tokens: dst, own: own}
		r.read()
		return r.tokens
	}
}

type reader struct {
	src     string
	version token.Version
	tokens  []lexer.Token
	own     map[string]directive
	pos     int
	html    int
	// tag tells that pos is within the tag of a component, whose bound attributes are PHP.
	tag bool
	// quoted is the quote of the attribute that pos is in, within such a tag.
	quoted byte
	// cases tells that a switch waits for its first case, before which there is no text.
	cases bool
	// components gathers those of the template, if anybody asks for them.
	components *components
	// injections gathers those of the template likewise.
	injections *[]Injection
}

func (r *reader) read() {
	for r.pos < len(r.src) {
		rest := r.src[r.pos:]
		var taken bool
		switch rest[0] {
		case token.CharAt:
			taken = r.at(rest)
		case token.CharLeftBrace:
			taken = r.braces(rest)
		case token.CharLessThan:
			taken = r.less(rest)
		case token.CharColon:
			taken = r.bound(rest)
		case token.CharGreaterThan:
			r.tag = r.tag && r.quoted != 0
		case token.CharSingleQuote, token.CharDoubleQuote:
			r.quote(rest[0])
		}
		if !taken {
			r.pos++
		}
	}
	r.text(len(r.src))
}

func (r *reader) quote(q byte) {
	switch {
	case !r.tag:
	case r.quoted == 0:
		r.quoted = q
	case r.quoted == q:
		r.quoted = 0
	}
}

// text ends the text before a place, and begins the next one behind it with skip.
func (r *reader) text(end int) {
	if end > r.html && !r.cases {
		r.word(token.InlineHTML, r.html, end)
	}
}

func (r *reader) skip(to int) { r.pos, r.html = to, to }

func (r *reader) word(kind token.Kind, from, to int) {
	r.tokens = append(r.tokens, lexer.Token{Kind: kind, Start: uint32(from), End: uint32(to)})
}

func (r *reader) imply(at int, kinds ...token.Kind) {
	for _, kind := range kinds {
		r.word(kind, at, at)
	}
}

// code reads a part of the source as PHP.
func (r *reader) code(from, to int) {
	begun := len(r.tokens)
	r.tokens = lexer.AppendSyntaxCode(r.tokens, r.src[from:to], r.version)
	for i := range r.tokens[begun:] {
		t := &r.tokens[begun+i]
		t.Start, t.End = t.Start+uint32(from), t.End+uint32(from)
	}
}

func (r *reader) braces(rest string) bool {
	if strings.HasPrefix(rest, CommentOpen) {
		if end := strings.Index(rest, CommentClose); end >= 0 {
			to := r.pos + end + len(CommentClose)
			r.text(r.pos)
			r.word(token.Comment, r.pos, to)
			r.skip(to)
			return true
		}
	}
	for _, echo := range echoes {
		if !strings.HasPrefix(rest, echo.open) {
			continue
		}
		from := r.pos + len(echo.open)
		end := strings.Index(r.src[from:], echo.close)
		closed := end >= 0
		if !closed {
			end = lineEnd(r.src[from:])
		}
		to := from + end
		r.text(r.pos)
		r.escaping(echo.open, from)
		r.code(from, from+len(strings.TrimRight(r.src[from:to], spaces+semicolon)))
		if echo.open != rawOpen {
			r.imply(to, token.RightParen)
		}
		if closed {
			r.word(token.CloseTag, to, to+len(echo.close))
			to += len(echo.close)
		} else {
			r.imply(to, token.CloseTag)
		}
		r.skip(to)
		return true
	}
	return false
}

// escaping begins an echo, which is that of a call of {{ if it is not a raw one.
func (r *reader) escaping(open string, from int) {
	if open == rawOpen {
		r.word(token.OpenTagWithEcho, r.pos, from)
		return
	}
	r.imply(r.pos, token.OpenTagWithEcho)
	r.word(token.Identifier, r.pos, from)
	r.imply(from, token.LeftParen)
}

func lineEnd(s string) int {
	if end := strings.IndexAny(s, lineEnds); end >= 0 {
		return end
	}
	return len(s)
}

// less reads a tag of PHP, and the begin of that of a component.
func (r *reader) less(rest string) bool {
	if strings.HasPrefix(rest, componentOpen) || strings.HasPrefix(rest, colonOpen) {
		r.tag, r.quoted = true, 0
		if r.components != nil {
			r.components.begin(r.src, r.pos)
		}
		return false
	}
	if r.components != nil && (strings.HasPrefix(rest, componentClose) || strings.HasPrefix(rest, colonClose)) {
		r.components.end(rest)
	}
	if !strings.HasPrefix(rest, token.TextOpenTag) && !strings.HasPrefix(rest, token.TextOpenTagWithEcho) {
		return false
	}
	to := len(r.src)
	if end := strings.Index(rest, token.TextCloseTag); end >= 0 {
		to = r.pos + end + len(token.TextCloseTag)
	}
	r.text(r.pos)
	begun := len(r.tokens)
	r.tokens = lexer.AppendSyntax(r.tokens, r.src[r.pos:to], r.version)
	for i := range r.tokens[begun:] {
		t := &r.tokens[begun+i]
		t.Start, t.End = t.Start+uint32(r.pos), t.End+uint32(r.pos)
	}
	r.skip(to)
	return true
}

// bound reads an attribute of a component that has PHP, as :name="$user" and :$user.
func (r *reader) bound(rest string) bool {
	if !r.tag || r.quoted != 0 || r.pos == 0 || strings.IndexByte(spaces, r.src[r.pos-1]) < 0 {
		return false
	}
	if len(rest) > 1 && rest[1] == token.CharDollar {
		end := 2
		for end < len(rest) && lexer.IsLabelChar(rest[end]) {
			end++
		}
		r.expression(r.pos+1, r.pos+end, r.pos+end)
		return true
	}
	name, value, assigned := strings.Cut(rest, assign)
	if !assigned || value == token.TextNone || strings.ContainsAny(name, spaces+marks[1:4]) || strings.HasPrefix(rest, token.TextDoubleColon) || strings.IndexByte(quotes, value[0]) < 0 {
		return false
	}
	from := r.pos + len(name) + len(assign) + 1
	end := strings.IndexByte(r.src[from:], value[0])
	if end < 0 {
		return false
	}
	r.expression(from, from+end, from+end+1)
	return true
}

// expression reads one whose value the template passes on, as the subject of a switch without cases.
func (r *reader) expression(from, to, behind int) {
	r.text(from)
	r.imply(from, token.Switch, token.LeftParen)
	r.code(from, to)
	r.imply(to, token.RightParen, token.Colon, token.EndSwitch, token.CloseTag)
	r.skip(behind)
	r.html = to
}

func (r *reader) at(rest string) bool {
	if r.pos > 0 && lexer.IsLabelChar(r.src[r.pos-1]) {
		return false
	}
	if strings.HasPrefix(rest[1:], at) || strings.HasPrefix(rest[1:], echoOpen) || strings.HasPrefix(rest[1:], rawOpen) {
		r.escaped(rest[1:])
		return true
	}
	end := 1
	for end < len(rest) && lexer.IsLabelChar(rest[end]) {
		end++
	}
	name := strings.ToLower(rest[1:end])
	d, known := r.own[rest[1:end]]
	if !known {
		if d, known = directives[name]; !known {
			return false
		}
	}
	r.directive(d, r.pos+end)
	return true
}

// escaped skips what an @ keeps from being read: another directive or the echo behind it.
func (r *reader) escaped(rest string) {
	r.pos++
	for _, echo := range echoes {
		if strings.HasPrefix(rest, echo.open) {
			if end := strings.Index(rest, echo.close); end >= 0 {
				r.pos += end + len(echo.close)
				return
			}
		}
	}
	r.pos++
	for r.pos < len(r.src) && lexer.IsLabelChar(r.src[r.pos]) {
		r.pos++
	}
}

// arguments gives the parentheses behind a directive, and nothing if there are none. Those that are
// not closed yet end with their line.
func (r *reader) arguments(word int) (open, end int, closed bool) {
	open = word + len(r.src[word:]) - len(strings.TrimLeft(r.src[word:], token.TextBlanks))
	if open == len(r.src) || r.src[open] != token.CharLeftParen {
		return word, word, false
	}
	depth := 0
	for i := open; i < len(r.src); i++ {
		switch c := r.src[i]; c {
		case token.CharLeftParen:
			depth++
		case token.CharRightParen:
			if depth--; depth == 0 {
				return open, i + 1, true
			}
		case token.CharSingleQuote, token.CharDoubleQuote:
			for i++; i < len(r.src) && r.src[i] != c; i++ {
				if r.src[i] == token.CharBackslash {
					i++
				}
			}
		}
	}
	return open, open + lineEnd(r.src[open:]), false
}

func (r *reader) directive(d directive, word int) {
	begin := r.pos
	open, end, closed := r.arguments(word)
	given := end > open
	name := func(kind token.Kind) { r.word(kind, begin, word) }
	args := func() {
		if given {
			r.code(open, end)
		} else {
			r.imply(word, token.LeftParen, token.RightParen)
		}
	}
	if d.form != formVerbatim {
		r.text(begin)
	}
	r.cases = false
	switch d.form {
	case formCall, formInject:
		if d.form == formInject && r.injections != nil {
			r.inject(open, end)
		}
		name(token.Identifier)
		args()
		r.imply(end, token.CloseTag)
	case formControl:
		name(d.kind)
		if d.kind == token.Else || d.kind == token.Default {
			end = word
		} else {
			args()
		}
		r.imply(end, token.Colon)
	case formSwitch:
		name(d.kind)
		args()
		r.imply(end, token.Colon)
		r.cases = true
	case formForelse:
		name(token.Foreach)
		args()
		r.imply(end, token.Colon)
	case formUnless:
		name(token.If)
		r.imply(open, token.LeftParen, token.Bang)
		args()
		r.imply(end, token.RightParen, token.Colon)
	case formIsset:
		name(token.If)
		r.imply(open, token.LeftParen, token.Isset)
		args()
		r.imply(end, token.RightParen, token.Colon)
	case formEmpty:
		if given {
			name(token.If)
			r.imply(open, token.LeftParen, token.Empty)
			args()
			r.imply(end, token.RightParen, token.Colon)
			break
		}
		r.imply(begin, token.EndForeach, token.Semicolon, token.If, token.LeftParen)
		name(token.Identifier)
		args()
		r.imply(end, token.RightParen, token.Colon)
	case formCondition, formElse:
		kind := token.If
		if d.form == formElse {
			kind = token.ElseIf
		}
		r.imply(begin, kind, token.LeftParen)
		name(token.Identifier)
		args()
		r.imply(end, token.RightParen, token.Colon)
	case formEnd:
		name(d.kind)
		r.imply(word, token.CloseTag)
		end = word
	case formJump:
		r.jump(d.kind, begin, word, open, end, closed)
	case formUnset:
		name(d.kind)
		args()
		r.imply(end, token.CloseTag)
	case formPHP:
		if !given {
			if end = strings.Index(r.src[word:], endPHP); end < 0 {
				r.skip(word)
				r.html = begin
				return
			}
			r.code(word, word+end)
			r.imply(word+end, token.CloseTag)
			r.skip(word + end + len(endPHP))
			return
		}
		r.code(open, end)
		r.imply(end, token.CloseTag)
	case formUse:
		r.use(begin, word, open, end, closed)
	case formVerbatim:
		if closing := strings.Index(r.src[word:], endVerbatim); closing >= 0 {
			word += closing + len(endVerbatim)
		}
		r.pos = word
		return
	}
	r.skip(end)
}

// jump reads @break and @continue, which take a number of loops or a condition.
func (r *reader) jump(kind token.Kind, begin, word, open, end int, closed bool) {
	if !closed {
		r.word(kind, begin, word)
		r.imply(end, token.CloseTag)
		return
	}
	if levels := strings.Trim(r.src[open+1:end-1], spaces); lexer.IsNumeric(levels) {
		r.word(kind, begin, word)
		if levels[0] != token.CharMinus {
			r.code(open+1, end-1)
		}
		r.imply(end, token.CloseTag)
		return
	}
	r.word(token.If, begin, word)
	r.code(open, end)
	r.imply(end, kind, token.CloseTag)
}

// use reads @use('App\Models\User', 'Person'), whose strings have what a use statement does.
func (r *reader) use(begin, word, open, end int, closed bool) {
	if !closed {
		r.imply(end, token.CloseTag)
		return
	}
	r.word(token.Use, begin, word)
	from, to := unquoted(r.src, open+1, end-1)
	if comma := strings.IndexByte(r.src[from:to], token.CharComma); comma >= 0 && strings.IndexByte(r.src[from:to], token.CharLeftBrace) < 0 {
		first, last := unquoted(r.src, from, from+comma)
		r.code(first, last)
		if first, last = unquoted(r.src, from+comma+1, to); first < last {
			r.imply(first, token.As)
			r.code(first, last)
		}
	} else {
		r.code(from, to)
	}
	r.imply(end, token.CloseTag)
}

// unquoted leaves out the blanks and quotes around a part of the source.
func unquoted(src string, from, to int) (int, int) {
	from += to - from - len(strings.TrimLeft(src[from:to], spaces+quotes))
	return from, from + len(strings.TrimRight(src[from:to], spaces+quotes))
}
