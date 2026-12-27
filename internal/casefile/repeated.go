package casefile

import (
	"strconv"
	"strings"
)

const (
	// Place stands in the source of a case for the repetitions of its statement.
	Place = "/* repeated */"
	// Number stands in a statement for the number of its repetition.
	Number = "@"
	// Previous stands in a statement for the number of the repetition before.
	Previous = "~"

	lineEnd = "\n"
)

// Repeated puts so many repetitions of a statement in its place in the source. A statement
// of several parts, with Place between them, is repeated in as many places.
func Repeated(source, statement string, repeats int) string {
	for part := range strings.SplitSeq(statement, Place) {
		var statements strings.Builder
		for i := range repeats {
			statements.WriteString(Numbered(part, i+1) + lineEnd)
		}
		source = strings.Replace(source, Place, statements.String(), 1)
	}
	return source
}

// Numbered gives one repetition of a text.
func Numbered(text string, number int) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, Number, strconv.Itoa(number)), Previous, strconv.Itoa(number-1))
}
