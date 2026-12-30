package pest

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	classPrefix     = `P\`
	methodPrefix    = "__pest_evaluable_"
	underscore      = "_"
	underscoreTwice = "__"
	describedForm   = "`"
	describedEnd    = "` → "
	extensionMark   = "."
	pathSeparator   = "/"
	currentPath     = "."
	percentEncoded  = "%[a-fA-F0-9][a-fA-F0-9]"
)

var encoded = regexp.MustCompile(percentEncoded)

// ClassName gives the class that Pest makes of a file, by its path from the root of the project,
// such as P\Tests\Unit\OrderTest. There is none when the path gives no name that PHP allows.
func ClassName(file string) (string, bool) {
	file = filepath.ToSlash(file)
	first, size := utf8.DecodeRuneInString(file)
	if size == 1 {
		file = string(unicode.ToUpper(first)) + file[size:]
	}
	base, _, _ := strings.Cut(path.Base(file), extensionMark)
	if dir := path.Dir(file); dir != currentPath {
		base = dir + pathSeparator + base
	}
	written := encoded.ReplaceAllString(strings.ReplaceAll(base, pathSeparator, token.TextNamespaceSeparator), token.TextNone)
	class := classPrefix + strings.Map(func(r rune) rune {
		if r == token.CharBackslash || unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, written)
	for part := range strings.SplitSeq(class, token.TextNamespaceSeparator) {
		if !lexer.IsLabel(part) {
			return token.TextNone, false
		}
	}
	return class, true
}

// MethodName gives the method that Pest makes of the description of a test.
func MethodName(description string) string {
	name := []byte(methodPrefix + strings.ReplaceAll(description, underscore, underscoreTwice))
	for i, c := range name {
		if !lexer.IsLabelChar(c) {
			name[i] = token.CharUnderscore
		}
	}
	return string(name)
}

// described gives the description of a test within the blocks of describe() around it.
func described(blocks []block, description string) string {
	var b strings.Builder
	for _, in := range blocks {
		b.WriteString(describedForm + in.description + describedEnd)
	}
	b.WriteString(description)
	return b.String()
}
