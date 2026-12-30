package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitTest           = phpUnitTestPrefix
	phpUnitSpacedTestTag  = oneSpace + phpUnitTestTag
	phpUnitTestWithTag    = phpUnitTestTag + "With"
	phpUnitTestdoxTag     = phpUnitTestTag + "dox"
	phpUnitCommentedStart = docLineStart + oneSpace
)

type phpUnitTestAnnotation struct {
	onAll
	annotate bool
}

func newPhpUnitTestAnnotation(o *options) fixer {
	style := o.choice(optionStyle, valuePrefix, valuePrefix, valueAnnotation)
	return phpUnitTestAnnotation{onAll: phpUnitCandidate, annotate: style == valueAnnotation}
}

func (r phpUnitTestAnnotation) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := end - 1; i > open; i-- {
			if !f.isNamedFunction(i) || !f.isMarkedTest(i) {
				continue
			}
			if r.annotate {
				f.annotateTest(i)
			} else {
				f.prefixTest(i)
			}
		}
	})
}

// prefixTest gives the method at a place that a tag makes a test the name of one instead.
func (f *file) prefixTest(function int) {
	doc := f.methodDoc(function)
	if !f.At(doc).Is(token.DocComment) {
		return
	}
	b := docs.Parse(f.At(doc).Text)
	for i, l := range b.Lines {
		line := string(l)
		if !strings.Contains(line, phpUnitTestWithTag) && !strings.Contains(line, phpUnitTestdoxTag) {
			line = strings.ReplaceAll(line, phpUnitSpacedTestTag, token.TextNone)
		}
		b.Lines[i] = docs.Line(renameDepended(line, withTestPrefix))
	}
	f.SetText(doc, b.String())
	name := f.Next(function)
	f.SetText(name, withTestPrefix(f.At(name).Text))
}

// annotateTest gives the method at a place that its name makes a test a tag instead.
func (f *file) annotateTest(function int) {
	doc := f.methodDoc(function)
	if name := f.Next(function); !hasProperTestTag(f.At(doc).Text) {
		f.SetText(name, withoutTestPrefix(f.At(name).Text))
	}
	if !f.At(doc).Is(token.DocComment) {
		f.insertDoc(doc, phpUnitTest)
		return
	}
	b := docs.Parse(f.At(doc).Text)
	tagged := len(b.Tagged(phpUnitTest)) > 0
	if !tagged && !b.IsMultiLine() {
		indent := f.DetectIndent(f.NextNonSpace(doc))
		b.Lines = []docs.Line{
			docs.Line(token.TextDocCommentStart + f.Newline),
			docs.Line(indent + phpUnitCommentedStart + singleLineEntry(string(b.Lines[0])) + f.Newline),
			docs.Line(indent + docCommentClose),
		}
	}
	for i, l := range b.Lines {
		b.Lines[i] = docs.Line(renameDepended(string(l), withoutTestPrefix))
	}
	if !tagged {
		indent := f.DetectIndent(doc)
		line := docs.Line(indent + docLineStart + f.Newline + indent + docTagStart + phpUnitTest + f.Newline)
		b.Lines = slices.Insert(b.Lines, len(b.Lines)-1, line)
	}
	f.SetText(doc, b.String())
}

// hasProperTestTag tells whether a tag for tests follows a * and white space in a text.
func hasProperTestTag(doc string) bool {
	for from := 0; ; {
		at := strings.Index(doc[from:], phpUnitTestTag)
		if at < 0 {
			return false
		}
		at += from
		from = at + len(phpUnitTestTag)
		before := strings.TrimRightFunc(doc[:at], docs.IsSpace)
		if len(before) < at && strings.HasSuffix(before, string(rune(token.CharAsterisk))) && wordEnd(doc, from) == from {
			return true
		}
	}
}

func withTestPrefix(name string) string {
	if strings.HasPrefix(name, phpUnitTestPrefix) {
		return name
	}
	return phpUnitTestPrefix + upperFirst(name)
}

// withoutTestPrefix gives a name without its prefix when it is still one then.
func withoutTestPrefix(name string) string {
	rest, ok := strings.CutPrefix(name, phpUnitTestPrefix)
	if !ok || rest == token.TextNone || rest[0] != token.CharUnderscore && !token.IsUpperASCII(rest[0]) {
		return name
	}
	rest = strings.TrimPrefix(rest, string(rune(token.CharUnderscore)))
	if rest == token.TextNone {
		return name
	}
	return lowerFirst(rest)
}

// renameDepended changes what follows a @depends on a line.
func renameDepended(line string, rename func(name string) string) string {
	if !strings.Contains(line, phpUnitDependsTag) {
		return line
	}
	start := strings.Index(token.ToLowerASCII(line), phpUnitDependsTag) + len(phpUnitDependsTag)
	start = len(line) - len(strings.TrimLeft(line[start:], oneSpace))
	return line[:start] + rename(line[start:])
}

// singleLineEntry gives what the only line of a docblock says, or only what is after its last * or /.
func singleLineEntry(line string) string {
	line = strings.Trim(strings.ReplaceAll(line, token.TextBlockCommentEnd, token.TextNone), tokens.Blanks)
	i := len(line) - 1
	for line[i] != token.CharAsterisk && line[i-1] != token.CharAsterisk && line[i-2] != token.CharSlash {
		i--
	}
	if line[i] == token.CharSpace {
		i++
	}
	return line[i:]
}
