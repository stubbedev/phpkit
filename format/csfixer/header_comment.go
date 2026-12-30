package csfixer

import (
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	headerPHPDoc    = "PHPDoc"
	headerMissing   = "%s is missing"
	headerEnds      = "%s ends the comment: %q"
	blankLineBreaks = 2
)

type headerComment struct {
	onlyPHP
	text         string
	kind         token.Kind
	validator    *regexp.Regexp
	location     string
	above, under bool
}

func newHeaderComment(o *options) fixer {
	if _, given := o.value(optionHeader); !given {
		o.refuse(headerMissing, optionHeader)
	}
	r := headerComment{text: o.text(optionHeader, token.TextNone), kind: token.Comment, validator: o.pattern(optionValidator)}
	if strings.Trim(r.text, tokens.Blanks) == token.TextNone {
		r.text = token.TextNone
	}
	if strings.Contains(r.text, token.TextBlockCommentEnd) {
		o.refuse(headerEnds, optionHeader, r.text)
	}
	if o.choice(optionCommentType, valueComment, headerPHPDoc, valueComment) == headerPHPDoc {
		r.kind = token.DocComment
	}
	r.location = o.choice(optionLocation, valueAfterDeclareStrict, valueAfterOpen, valueAfterDeclareStrict)
	separate := o.choice(optionSeparate, valueBoth, valueBoth, valueTop, valueBottom, valueNone)
	r.above = separate == valueBoth || separate == valueTop
	r.under = separate == valueBoth || separate == valueBottom
	return r
}

// comment gives the header as the comment that it is to be.
func (r headerComment) comment(newline string) string {
	var b strings.Builder
	b.WriteString(token.TextBlockCommentStart)
	if r.kind == token.DocComment {
		b.WriteString(asteriskText)
	}
	b.WriteString(newline)
	for line := range strings.SplitSeq(strings.ReplaceAll(r.text, carriageReturn, token.TextNone), token.TextNewline) {
		b.WriteString(strings.TrimRight(docLineText+line, tokens.Blanks))
		b.WriteString(newline)
	}
	b.WriteString(docCommentClose)
	return b.String()
}

func (r headerComment) fix(f *file) {
	header := r.comment(f.Newline)
	places := []string{valueAfterOpen, valueAfterDeclareStrict}
	if f.headerPlace(valueAfterOpen) == f.headerPlace(valueAfterDeclareStrict) {
		places = []string{r.location}
	}
	for _, place := range places {
		if at := r.current(f, header, f.headerPlace(place)); r.isValid(f.At(at)) {
			header = f.At(at).Text
		}
	}
	for _, place := range places {
		r.fixAt(f, header, place)
	}
}

func (r headerComment) fixAt(f *file, header, place string) {
	at := f.headerPlace(place)
	current := r.current(f, header, at)
	wanted := place == r.location
	if current != tokens.None {
		same := f.At(current).Text == header
		if same && wanted {
			r.separate(f, current)
			return
		}
		if same != wanted {
			f.removeHeader(current)
		}
	}
	if wanted && r.text != token.TextNone {
		f.Insert(at, tokens.Token{Kind: r.kind, Text: header})
		r.separate(f, at)
	}
}

// isValid tells whether a comment is a header that the validator takes for one.
func (r headerComment) isValid(comment tokens.Token) bool {
	if r.validator == nil || comment.IsEmpty() {
		return false
	}
	lines := strings.Split(comment.Text, token.TextNewline)
	if len(lines) <= blankLineBreaks {
		return r.validator.MatchString(token.TextNone)
	}
	lines = lines[1 : len(lines)-1]
	for i, line := range lines {
		if line == docLineStart {
			lines[i] = token.TextNone
		} else {
			lines[i] = strings.TrimPrefix(line, docLineText)
		}
	}
	return r.validator.MatchString(strings.Join(lines, token.TextNewline))
}

// current gives the place of the comment that is where a header goes, or None when there is none or it
// is the docblock of what follows.
func (r headerComment) current(f *file, header string, at int) int {
	i := f.NextNonSpace(at - 1)
	comment := f.At(i)
	if !comment.IsComment() {
		return tokens.None
	}
	next := i + 1
	if !f.Has(next) || !r.under || !comment.Is(token.DocComment) {
		return i
	}
	if space := f.At(next); space.IsWhitespace() {
		if strings.Trim(space.Text, token.TextBlanks+lineEnds) != token.TextNone || tokens.Newlines(space.Text) != 1 {
			return i
		}
		next++
	}
	if after := f.At(next); !after.IsClassy() && !after.Is(token.Function) || comment.Text == header || r.isValid(comment) {
		return i
	}
	return tokens.None
}

var declareStrict = []tokens.Match{
	{Kind: token.Declare},
	{Kind: token.LeftParen},
	{Kind: token.Identifier, Text: directiveStrictTypes},
	{Kind: token.Equals},
	{Kind: token.IntegerLiteral},
	{Kind: token.RightParen},
	{Kind: token.Semicolon},
}

// headerPlace gives where a header goes: after the tag, or after a declare of strict types that follows
// it.
func (f *file) headerPlace(place string) int {
	tag := f.openTag()
	first := f.Next(tag)
	if place == valueAfterOpen || !f.At(first).Is(token.Declare) {
		return tag + 1
	}
	declare := f.FindSequence(first, f.Len()-1, declareStrict...)
	if declare == nil || declare[0] != first {
		return tag + 1
	}
	return declare[len(declare)-1] + 1
}

// separate gives the header at a place the ends of lines that it needs on both sides.
func (r headerComment) separate(f *file, header int) {
	f.breakLinesAfter(header, breaksFor(r.under && f.Next(header) != tokens.None))
	prev := f.PrevNonSpace(header)
	if tag := f.At(prev); tag.Is(token.OpenTag) {
		if text := strings.TrimSuffix(tag.Text, token.TextNewline); blanksSize(text[len(text)-1:]) > 0 {
			f.SetText(prev, text[:len(text)-1]+f.Newline+tag.Text[len(text):])
		}
	}
	breaks := 0
	for i := header - 1; f.At(i).IsWhitespace() && f.Has(i) || f.At(i).Is(token.OpenTag); i-- {
		breaks += strings.Count(f.At(i).Text, token.TextNewline)
	}
	if missing := breaksFor(r.above) - breaks; missing > 0 {
		f.Insert(header, tokens.Space(strings.Repeat(f.Newline, missing)))
	}
}

func breaksFor(blankLine bool) int {
	if blankLine {
		return blankLineBreaks
	}
	return 1
}

// breakLinesAfter makes the ends of lines after a place as many as wanted.
func (f *file) breakLinesAfter(i, wanted int) {
	breaks := 0
	for at := i + 1; f.Has(at) && f.At(at).IsWhitespace(); at++ {
		breaks += strings.Count(f.At(at).Text, token.TextNewline)
	}
	space := f.At(i + 1)
	switch {
	case breaks < wanted:
		missing := strings.Repeat(f.Newline, wanted-breaks)
		if f.Has(i+1) && space.IsWhitespace() {
			f.Set(i+1, tokens.Space(missing+space.Text))
		} else {
			f.Insert(i+1, tokens.Space(missing))
		}
	case breaks > wanted && space.IsWhitespace():
		f.Set(i+1, tokens.Space(withoutLeadingBreaks(space.Text, breaks-wanted)))
	}
}

// withoutLeadingBreaks takes as many ends of lines from the start of a text, if it has them all there.
func withoutLeadingBreaks(text string, count int) string {
	rest := text
	for range count {
		size := tokens.NewlineSize(rest)
		if size == 0 {
			return text
		}
		rest = rest[size:]
	}
	return rest
}

// removeHeader takes out the comment at a place with the line that it is on.
func (f *file) removeHeader(i int) {
	broken := false
	if space := f.At(i - 1); space.IsWhitespace() {
		broken = tokens.Newlines(space.Text) > 0
		f.EnsureSpaceAt(i-1, 0, withoutLastLine(space.Text))
	}
	if space := f.At(i + 1); !broken && f.Has(i+1) && space.IsWhitespace() {
		f.EnsureSpaceAt(i+1, 0, space.Text[tokens.NewlineSize(space.Text):])
	}
	f.ClearMerging(i)
}

// withoutLastLine takes the last line of white space out with the end of the line before it. As in a
// pattern of PHP, the last line is also the one that a last \n ends.
func withoutLastLine(space string) string {
	if !strings.HasSuffix(space, token.TextCRLF) {
		space = strings.TrimSuffix(space, token.TextNewline)
	}
	space = strings.TrimRight(space, token.TextBlanks)
	switch {
	case strings.HasSuffix(space, token.TextCRLF):
		return space[:len(space)-len(token.TextCRLF)]
	case space != token.TextNone && strings.IndexByte(lineEnds, space[len(space)-1]) >= 0:
		return space[:len(space)-1]
	default:
		return space
	}
}
