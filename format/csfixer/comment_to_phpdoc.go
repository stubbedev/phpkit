package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagNameJoins   = "_\\-"
	suffixIgnore   = "-ignore"
	suffixSuppress = "-suppress"
)

type commentToPhpdoc struct {
	onKind
	ignored map[string]bool
}

func newCommentToPhpdoc(o *options) fixer {
	r := commentToPhpdoc{onKind: onKind(token.Comment), ignored: map[string]bool{}}
	for _, tag := range o.texts(optionIgnoredTags, nil, nil) {
		r.ignored[token.ToLowerASCII(tag)] = true
	}
	return r
}

func (r commentToPhpdoc) fix(f *file) {
	limit := f.Len()
	for i := 0; i < limit; i++ {
		if !f.At(i).Is(token.Comment) || f.IsHeaderComment(i) || !f.IsBeforeStructure(i) || silencesTool(f.At(i).Text) {
			continue
		}
		run := f.CommentRun(i)
		if r.hasTag(f, run) {
			f.documentRun(run)
		}
		i = run[len(run)-1]
	}
}

func (r commentToPhpdoc) hasTag(f *file, run []int) bool {
	for _, i := range run {
		for tag := range commentTags(f.At(i).Text) {
			if !r.ignored[token.ToLowerASCII(tag)] {
				return true
			}
			break
		}
	}
	return false
}

// silencesTool tells whether a comment has a tag that turns off a tool, as @phpstan-ignore does.
func silencesTool(comment string) bool {
	for tag := range commentTags(comment) {
		rest := tag[wordEnd(tag, 0):]
		if len(rest) < len(tag) && (strings.HasPrefix(rest, suffixIgnore) || strings.HasPrefix(rest, suffixSuppress)) {
			return true
		}
	}
	return false
}

// commentTags gives the tags that a comment or a line of it starts with.
func commentTags(comment string) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for i := range len(comment) {
			if comment[i] != token.CharAt || !startsCommentLine(comment[:i]) {
				continue
			}
			end := i + 1
			for end < len(comment) && isTagNameChar(comment[end]) {
				end++
			}
			if end == i+1 || end < len(comment) && comment[end] != token.CharLeftParen && !docs.IsSpaceAt(comment, end) {
				continue
			}
			if !yield(comment[i+1 : end]) {
				return
			}
		}
	}
}

func isTagNameChar(c byte) bool {
	return token.IsLetterASCII(c) || token.IsDigit(c) || strings.IndexByte(tagNameJoins, c) >= 0
}

// startsCommentLine tells whether nothing but the start of a comment, or that of one of its lines, is
// before what follows a text.
func startsCommentLine(before string) bool {
	text := strings.TrimRightFunc(before, docs.IsSpace)
	if strings.ContainsFunc(before[len(text):], isLineEnd) || strings.HasSuffix(text, textHashComment) || strings.HasSuffix(text, token.TextLineComment) {
		return true
	}
	start, starred := strings.CutSuffix(text, asteriskText)
	if !starred {
		return false
	}
	if strings.HasSuffix(strings.TrimRight(start, asteriskText), token.TextPathSeparator) {
		return true
	}
	return strings.ContainsFunc(start[len(strings.TrimRightFunc(start, docs.IsSpace)):], isLineEnd)
}

// documentRun makes one docblock of the comments at some places.
func (f *file) documentRun(run []int) {
	if len(run) == 1 {
		text := spacedBefore(commentMessage(f.At(run[0]).Text))
		if !isBlankByte(text[len(text)-1:]) {
			text += oneSpace
		}
		f.Set(run[0], docComment(token.TextDocCommentStart+text+token.TextBlockCommentEnd))
		return
	}
	first, last := run[0], run[len(run)-1]
	indent := tokens.TrailingIndent(f.LineBreakText(first - 1))
	var doc strings.Builder
	doc.WriteString(token.TextDocCommentStart)
	doc.WriteString(f.Newline)
	for _, i := range run {
		text := f.At(i).Text
		if strings.Contains(text, token.TextBlockCommentEnd) {
			return
		}
		doc.WriteString(indent)
		doc.WriteString(docLineStart)
		doc.WriteString(spacedBefore(commentMessage(text)))
		doc.WriteString(f.Newline)
	}
	doc.WriteString(indent)
	doc.WriteString(docCommentClose)
	f.ClearRange(first, last)
	f.Insert(first, docComment(doc.String()))
}

func docComment(text string) tokens.Token {
	return tokens.Token{Kind: token.DocComment, Text: text}
}

// spacedBefore gives a text that is not empty with a blank before it, unless it has one.
func spacedBefore(text string) string {
	if text != token.TextNone && !isBlankByte(text[:1]) {
		return oneSpace + text
	}
	return text
}

func isBlankByte(c string) bool {
	return strings.Contains(tokens.Blanks, c)
}

// commentMessage gives a comment without what marks it as one.
func commentMessage(comment string) string {
	if text, ok := strings.CutPrefix(comment, textHashComment); ok {
		return text
	}
	if text, ok := strings.CutPrefix(comment, token.TextLineComment); ok {
		return text
	}
	return strings.Trim(comment, token.TextBlockCommentStart)
}
