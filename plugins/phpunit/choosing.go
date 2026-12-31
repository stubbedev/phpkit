package phpunit

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	// PHPUnit takes more than one path since 10.4.
	pathsMajor = 10
	pathsMinor = 4

	anyMember     = "::.*"
	anyData       = "(?: with data set .*)?"
	shownOrNot    = `(?:%s|\\u\{%04X\})`
	returnLineEnd = "\r\n"

	embeddingFirst, embeddingLast = '\u202a', '\u202e'
	isolateFirst, isolateLast     = '\u2066', '\u2069'
)

// Only runs the files, with a filter for the names of the tests in them. PHPUnit skips a test that
// needs another which is not chosen as well.
func (r Runner) Only(chosen []tests.Choice) ([]tests.Command, error) {
	return choosing.Named(name, nil, choosing.Files(r.project, chosen), TakesPaths(r.project), func(id tests.ID) (string, bool) {
		return Pattern(id), true
	})
}

func (r Runner) All() (run tests.Command, besides []string) {
	return tests.Command{Binary: name}, nil
}

// TakesPaths tells whether the PHPUnit of a project can be given more than one path.
func TakesPaths(p plugins.Project) bool {
	return choosing.Since(p, packagePHPUnit, pathsMajor, pathsMinor)
}

// Pattern matches the names that PHPUnit has for a test and its sets of data, or for all tests of a
// class.
func Pattern(id tests.ID) string {
	class := choosing.Quote(id.Class)
	if id.Name == token.TextNone {
		return class + anyMember
	}
	return class + token.TextDoubleColon + choosing.Quote(id.Name) + DataPattern(id.Data)
}

// DataPattern matches what PHPUnit writes behind the name of a test for one set of data, or for any
// or none where the key is empty.
func DataPattern(key string) string {
	if key == token.TextNone {
		return anyData
	}
	if _, numbered := token.IntegerKey(key); numbered {
		return dataNumbered + key
	}
	return dataNamed + shown(key) + nameQuote
}

// shown matches a key as it is and as PHPUnit writes it since 12, with the code of each character
// that a terminal does not show.
func shown(key string) string {
	var b strings.Builder
	for i := 0; i < len(key); {
		r, size := utf8.DecodeRuneInString(key[i:])
		written := choosing.Quote(key[i : i+size])
		if hidden(r) && !strings.HasPrefix(key[i:], returnLineEnd) {
			written = fmt.Sprintf(shownOrNot, written, r)
		}
		b.WriteString(written)
		i += size
	}
	return b.String()
}

func hidden(r rune) bool {
	return unicode.IsControl(r) && r != token.CharTab && r != token.CharNewline ||
		r >= embeddingFirst && r <= embeddingLast || r >= isolateFirst && r <= isolateLast
}
