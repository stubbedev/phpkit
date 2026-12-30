package syntax

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const tagVar = "@var"

// Declared gives the variables whose types a template declares, and the text of these types: those of
// a types tag, and those of a comment with @var before the variable and its type, in either order.
func Declared(src string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		if strings.Contains(src, tagVar) && !commented(src, yield) || !strings.Contains(src, tagTypes) {
			return
		}
		for at := range strings.SplitSeq(src, tagOpen) {
			r := reader{src: strings.TrimLeft(at, trims), closing: tagClose}
			if !r.is(tagTypes) {
				continue
			}
			r.pos = r.peek().to
			if !r.declared(yield) {
				return
			}
		}
	}
}

func (r *reader) declared(yield func(string, string) bool) bool {
	r.accept(formLeftBrace)
	for name := r.peekWithin(); name.form == formName; name = r.peekWithin() {
		r.pos = name.to
		if !r.accept(formElvis) {
			r.accept(formQuestion)
			r.accept(formColon)
		}
		written := r.peekWithin()
		if written.form != formString {
			return true
		}
		r.pos = written.to
		if text, ok := lexer.Unquote(r.textOf(written)); ok && !yield(r.textOf(name), text) {
			return false
		}
		if !r.accept(formComma) {
			return true
		}
	}
	return true
}

func commented(src string, yield func(string, string) bool) bool {
	for {
		_, from, opened := strings.Cut(src, commentOpen)
		if !opened {
			return true
		}
		comment, rest, _ := strings.Cut(from, commentClose)
		src = rest
		_, comment, _ = strings.Cut(comment, tagVar)
		for tag := range strings.SplitSeq(comment, tagVar) {
			if name, written := variableAndType(tag); written != token.TextNone && !yield(name, written) {
				return false
			}
		}
	}
}

func variableAndType(tag string) (name, written string) {
	line, _, _ := strings.Cut(strings.Trim(tag, spaces+trims), token.TextNewline)
	line = strings.TrimSpace(line)
	first, rest, _ := strings.Cut(line, blank)
	if isName(first) {
		return first, strings.TrimSpace(rest)
	}
	last := strings.LastIndex(line, blank)
	if last < 0 || !isName(line[last+1:]) {
		return token.TextNone, token.TextNone
	}
	return line[last+1:], strings.TrimSpace(line[:last])
}

func isName(word string) bool {
	if word == token.TextNone {
		return false
	}
	form, length := lex(word)
	return form == formName && length == len(word)
}
