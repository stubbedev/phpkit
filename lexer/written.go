package lexer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// WritesName tells whether a source has a name in it that is not a part of a longer one.
func WritesName(src, name string) bool { return writes(src, name, strings.Index) }

// WritesNameFold is WritesName in any case of ASCII letters.
func WritesNameFold(src, name string) bool { return writes(src, name, token.IndexFold) }

func writes(src, name string, index func(src, name string) int) bool {
	if name == token.TextNone {
		return false
	}
	for from := 0; ; {
		at := index(src[from:], name)
		if at < 0 {
			return false
		}
		at += from
		from = at + 1
		if end := at + len(name); (at == 0 || !IsLabelChar(src[at-1])) && (end == len(src) || !IsLabelChar(src[end])) {
			return true
		}
	}
}
