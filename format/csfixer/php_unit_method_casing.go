package csfixer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitMethodCasing struct {
	onAll
	recase func(name string) string
}

const (
	phpUnitTestPrefix = "test"
	phpUnitTestTag    = "@test"
	phpUnitDependsTag = "@depends"
)

func newPhpUnitMethodCasing(o *options) fixer {
	r := phpUnitMethodCasing{onAll: phpUnitCandidate, recase: camelCase}
	if o.choice(optionCase, valueCamelCase, valueCamelCase, valueSnakeCase) == valueSnakeCase {
		r.recase = snakeCase
	}
	return r
}

func (r phpUnitMethodCasing) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		taken := map[string]bool{}
		for i := open + 1; i < end; i++ {
			if f.isNamedFunction(i) {
				taken[token.ToLowerASCII(f.At(f.Next(i)).Text)] = true
			}
		}
		for i := end - 1; i > open; i-- {
			if f.isTestMethod(i) {
				r.rename(f, i, taken)
			}
		}
	})
}

func (r phpUnitMethodCasing) rename(f *file, function int, taken map[string]bool) {
	at := f.Next(function)
	name := f.At(at).Text
	renamed := r.recaseMember(name)
	lower := token.ToLowerASCII(renamed)
	if taken[lower] && token.ToLowerASCII(name) != lower {
		return
	}
	taken[lower] = true
	if renamed != name {
		f.Set(at, tokens.Name(renamed))
	}
	if doc := f.methodDoc(function); f.At(doc).Is(token.DocComment) {
		f.SetText(doc, r.recaseDepends(f.At(doc).Text))
	}
}

func (f *file) isTestMethod(i int) bool {
	return f.isNamedFunction(i) && (f.hasTestAttribute(i) || f.isMarkedTest(i))
}

// isMarkedTest tells whether the name or the docblock of the method at a place makes it a test.
func (f *file) isMarkedTest(i int) bool {
	if strings.HasPrefix(f.At(f.Next(i)).Text, phpUnitTestPrefix) {
		return true
	}
	doc := f.At(f.methodDoc(i))
	return doc.Is(token.DocComment) && strings.Contains(doc.Text, phpUnitTestTag)
}

// recaseMember changes the name of a method that may follow that of its class.
func (r phpUnitMethodCasing) recaseMember(name string) string {
	start := 0
	if at := strings.LastIndex(name, token.TextDoubleColon); at >= 0 {
		start = at + len(token.TextDoubleColon)
	}
	return name[:start] + r.recase(name[start:])
}

func (r phpUnitMethodCasing) recaseDepends(doc string) string {
	block := docs.Parse(doc)
	for i, line := range block.Lines {
		if start, end := dependsName(string(line)); start < end {
			block.Lines[i] = line[:start] + docs.Line(r.recaseMember(string(line[start:end]))) + line[end:]
		}
	}
	return block.String()
}

// dependsName gives where the text after a @depends starts and where the last word of its line ends.
func dependsName(line string) (start, end int) {
	for {
		at := strings.Index(line[start:], phpUnitDependsTag)
		if at < 0 {
			return 0, 0
		}
		tag := start + at + len(phpUnitDependsTag)
		start = len(line) - len(strings.TrimLeftFunc(line[tag:], unicode.IsSpace))
		if start > tag {
			break
		}
	}
	text, _, _ := strings.Cut(line[start:], token.TextNewline)
	return start, start + len(strings.TrimRightFunc(text, func(c rune) bool { return !isWordRune(c) }))
}

func camelCase(name string) string {
	var out strings.Builder
	out.Grow(len(name))
	for part := range strings.SplitSeq(name, string(rune(token.CharUnderscore))) {
		if part == token.TextNone {
			continue
		}
		first := token.UpperASCII(part[0])
		if out.Len() == 0 {
			first = token.LowerASCII(part[0])
		}
		out.WriteByte(first)
		out.WriteString(part[1:])
	}
	return out.String()
}

func snakeCase(name string) string {
	var out strings.Builder
	out.Grow(len(name) + len(name)/4)
	before := rune(token.CharUnderscore)
	for i, c := range name {
		if unicode.IsUpper(c) && before != token.CharUnderscore {
			next, size := utf8.DecodeRuneInString(name[i+utf8.RuneLen(c):])
			if !unicode.IsUpper(before) || size > 0 && !unicode.IsUpper(next) {
				out.WriteByte(token.CharUnderscore)
			}
		}
		out.WriteRune(c)
		before = c
	}
	return strings.ToLower(out.String())
}
