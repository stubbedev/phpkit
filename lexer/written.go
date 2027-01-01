package lexer

import (
	"iter"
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

// Labels gives each name in a source that is not a part of a longer one, and the numbers.
func Labels(src string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for at := 0; at < len(src); at++ {
			start := at
			for at < len(src) && IsLabelChar(src[at]) {
				at++
			}
			if start < at && !yield(src[start:at]) {
				return
			}
		}
	}
}
