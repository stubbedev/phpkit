package csfixer

import (
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/token"
)

type phpdocListType struct{ onKind }

func (phpdocListType) fix(f *file) {
	f.replaceDocTypes(listOfArray)
}

// listOfArray gives list<T> for each array<T> that has no type of its keys.
func listOfArray(name string) string {
	out := rewrite{src: name}
	done := 0
	for i := range name {
		if i < done || !token.HasPrefixFold(name[i:], token.TextArray) {
			continue
		}
		end := i + len(token.TextArray)
		if before, _ := utf8.DecodeLastRuneInString(name[:i]); i > 0 && isWordRune(before) || !hasOneArgument(name[end:]) {
			continue
		}
		out.put(name[done:i])
		out.put(token.TextList)
		done = end
	}
	out.put(name[done:])
	return out.text()
}

const typeListEnds = ">{("

// hasOneArgument tells whether a text starts with a < that no comma follows before a >, { or (, but for
// those between other angle brackets.
func hasOneArgument(text string) bool {
	if text == token.TextNone || text[0] != token.CharLessThan {
		return false
	}
	for i := 1; i < len(text); i++ {
		if i > 1 && strings.IndexByte(typeListEnds, text[i]) >= 0 {
			return true
		}
		switch text[i] {
		case token.CharComma:
			return false
		case token.CharLessThan:
			size := strings.IndexByte(text[i+1:], token.CharGreaterThan)
			if size <= 0 {
				return false
			}
			i += size + 1
		}
	}
	return false
}
