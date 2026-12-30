package csfixer

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagAssert              = "assert"
	tagAssertIfTrue        = "assert-if-true"
	tagAssertIfFalse       = "assert-if-false"
	spacingOfOthers        = "_default"
	indentUnit             = "  "
	staticWidth            = len(token.TextStatic)
	defaultDocTagSpacing   = 1
	inlineTextOfAnnotation = docLineText + phpdoc.TextTagMark
)

// alignedTag is what follows a tag beyond a type and a text.
type alignedTag uint8

const (
	alignedPlain alignedTag = iota
	alignedNamed
	alignedMethod
)

var (
	alignedTags = []string{docs.TagMethod, docs.TagParam, docs.TagProperty, docs.TagReturn, docs.TagThrows, docs.TagType, docs.TagVar}
	alignedAs   = func() map[string]alignedTag {
		shared := []string{docs.TagParam, docs.TagProperty, docs.TagPropertyRead, docs.TagPropertyWrite}
		as := map[string]alignedTag{docs.TagMethod: alignedMethod, psalmPrefix + docs.TagParamOut: alignedNamed}
		for _, prefix := range [...]string{phpstanPrefix, psalmPrefix} {
			as[prefix+docs.TagMethod] = alignedMethod
			for _, tag := range append([]string{tagAssert, tagAssertIfTrue, tagAssertIfFalse}, shared...) {
				as[prefix+tag] = alignedNamed
			}
		}
		for _, tag := range shared {
			as[tag] = alignedNamed
		}
		return as
	}()
)

type phpdocAlign struct {
	onKind
	tags     []string
	vertical bool
	spacing  map[string]int
	others   int
}

func newPhpdocAlign(o *options) fixer {
	r := phpdocAlign{
		onKind:   onDoc,
		tags:     o.texts(optionTags, alignedTags, nil),
		vertical: o.choice(optionAlign, valueVertical, valueVertical, valueLeft) == valueVertical,
		others:   defaultDocTagSpacing,
	}
	spacing, given := o.value(optionSpacing)
	if !given {
		return r
	}
	table, ok := spacing.(map[string]any)
	if !ok {
		table = map[string]any{spacingOfOthers: spacing}
	}
	r.spacing = make(map[string]int, len(table))
	for tag, v := range table {
		n, ok := v.(float64)
		if !ok || n < 1 {
			o.refuse(optionIs, optionSpacing, spacing)
		}
		r.spacing[tag] = int(n)
	}
	if n, ok := r.spacing[spacingOfOthers]; ok {
		r.others = n
	}
	return r
}

func (r phpdocAlign) spacingOf(tag string) int {
	if n, ok := r.spacing[tag]; ok {
		return n
	}
	return r.others
}

func (r phpdocAlign) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) { r.align(b.Lines, f.Newline) })
}

// alignedLine is a line with a tag in its parts, or one without a tag, which has only a text.
type alignedLine struct {
	indent, tag, static, hint, name, text string
}

func (r phpdocAlign) align(lines []docs.Line, newline string) {
	for i := 0; i < len(lines); i++ {
		first, ok := r.readTagged(string(lines[i]))
		if !ok {
			continue
		}
		start := i
		run := []alignedLine{first}
		for {
			i++
			if i == len(lines) {
				return
			}
			line, ok := r.readTagged(string(lines[i]))
			if !ok {
				line, ok = readUntagged(string(lines[i]))
			}
			if !ok {
				break
			}
			run = append(run, line)
		}
		for j, text := range r.alignRun(run) {
			lines[start+j] = docs.Line(text + newline)
		}
	}
}

// alignedWidths are those of the longest parts of the lines that are aligned together.
type alignedWidths struct {
	tag, hint, name int
	static          bool
}

func (r phpdocAlign) alignRun(run []alignedLine) []string {
	var widths alignedWidths
	for _, l := range run {
		widths.static = widths.static || l.static != token.TextNone
		widths.tag = max(widths.tag, len(l.tag))
		widths.hint = max(widths.hint, len(l.hint))
		widths.name = max(widths.name, len(l.name))
	}
	texts := make([]string, len(run))
	var opening alignedLine
	for i, l := range run {
		if l.tag == token.TextNone {
			texts[i] = r.alignText(l, opening, widths)
			continue
		}
		opening = l
		texts[i] = r.alignTagged(l, widths)
	}
	return texts
}

func (r phpdocAlign) alignText(l, opening alignedLine, widths alignedWidths) string {
	if strings.HasPrefix(l.text, phpdoc.TextTagMark) {
		return l.indent + docLineText + l.text
	}
	spacing := r.spacingOf(opening.tag)
	width := widths.tag + widths.hint + 2*spacing
	if alignedAs[opening.tag] != alignedPlain {
		width += widths.name + spacing
	}
	if widths.static {
		width += staticWidth + 1
	}
	left := 0
	for _, part := range [...]string{opening.static, opening.tag, opening.hint, opening.name} {
		if part != token.TextNone {
			left += len(part) + spacing
		}
	}
	text := l.indent + docLineText
	if opening.hint != token.TextNone {
		text += oneSpace
	}
	return text + r.pad(width, left) + l.text
}

func (r phpdocAlign) alignTagged(l alignedLine, widths alignedWidths) string {
	spacing := r.spacingOf(l.tag)
	before := func(part string) int {
		if part == token.TextNone {
			return 0
		}
		return spacing
	}
	text := l.indent + inlineTextOfAnnotation + l.tag
	width := widths.tag - len(l.tag) + spacing
	if widths.static {
		text += r.pad(width, before(l.static)) + l.static
		if l.static == token.TextNone {
			text += r.pad(staticWidth, 0)
		}
		width = spacing
	}
	text += r.pad(width, before(l.hint)) + l.hint
	switch {
	case l.name != token.TextNone:
		hint := widths.hint
		if hint == 0 {
			hint = -1
		}
		text += r.pad(hint-utf8.RuneCountInString(l.hint)+spacing, spacing) + l.name
		if l.text != token.TextNone {
			text += r.pad(widths.name-len(l.name)+spacing, spacing) + l.text
		}
	case l.text != token.TextNone:
		text += r.pad(widths.hint-len(l.hint)+spacing, spacing) + l.text
	}
	return text
}

func (r phpdocAlign) pad(vertical, left int) string {
	if r.vertical {
		return strings.Repeat(oneSpace, vertical)
	}
	return strings.Repeat(oneSpace, left)
}

// readStar gives the indent of a line and the place after the * on it, or None.
func readStar(line string) (string, int) {
	at := 0
	for at < len(line) {
		if line[at] == token.CharTab {
			at++
		} else if strings.HasPrefix(line[at:], indentUnit) {
			at += len(indentUnit)
		} else {
			break
		}
	}
	indent := line[:at]
	rest := strings.TrimPrefix(line[at:], oneSpace)
	if !strings.HasPrefix(rest, phpdoc.TextWildcard) {
		return indent, tokens.None
	}
	return indent, len(line) - len(rest) + 1
}

func (r phpdocAlign) readTagged(line string) (alignedLine, bool) {
	indent, at := readStar(line)
	if at < 0 {
		return alignedLine{}, false
	}
	at = docs.SkipBlanks(line, at)
	if at == len(line) || line[at] != token.CharAt {
		return alignedLine{}, false
	}
	at++
	end := at
	for end < len(line) && !docs.IsSpaceAt(line, end) {
		end++
	}
	l := alignedLine{indent: indent, tag: line[at:end]}
	if end == len(line) || !slices.Contains(r.tags, l.tag) {
		return alignedLine{}, false
	}
	read := l.readPlain
	switch alignedAs[l.tag] {
	case alignedNamed:
		read = l.readNamed
	case alignedMethod:
		read = l.readMethod
	}
	ok := read(line, end)
	return l, ok
}

// readHint reads the type after white space, or none, for which what follows it can be read.
func (l *alignedLine) readHint(line string, from int, follows func(end int) bool) bool {
	start := docs.SkipSpaces(line, from)
	if start == from {
		return false
	}
	if end := docs.TypesEnd(line, start, follows); end >= 0 {
		l.hint = strings.Trim(line[start:end], tokens.Blanks)
		return true
	}
	l.hint = token.TextNone
	_, size := utf8.DecodeRuneInString(line[from:])
	return follows(from + size)
}

func (l *alignedLine) readPlain(line string, from int) bool {
	return l.readHint(line, from, func(end int) bool { return l.readText(line, end) })
}

func (l *alignedLine) readNamed(line string, from int) bool {
	return l.readHint(line, from, func(end int) bool {
		start := docs.SkipSpaces(line, end)
		at := start
		for _, mark := range [...]string{phpdoc.TextIntersection, token.TextEllipsis} {
			if strings.HasPrefix(line[at:], mark) {
				at += len(mark)
				break
			}
		}
		if !strings.HasPrefix(line[at:], token.TextVariablePrefix) {
			return false
		}
		name := at + 1
		for at = name; at < len(line) && !docs.IsSpaceAt(line, at); at++ {
		}
		l.name = line[start:at]
		return at > name && l.readText(line, at)
	})
}

func (l *alignedLine) readMethod(line string, from int) bool {
	start := docs.SkipSpaces(line, from)
	if rest, ok := strings.CutPrefix(line[start:], token.TextStatic); ok {
		if end := len(line) - len(rest); l.readHint(line, end, func(end int) bool { return l.readSignature(line, end) }) {
			l.static = token.TextStatic
			if l.hint == token.TextNone {
				l.static, l.hint = l.hint, l.static
			}
			return true
		}
	}
	return l.readHint(line, from, func(end int) bool { return l.readSignature(line, end) })
}

// readSignature reads what is up to the last ) that white space follows.
func (l *alignedLine) readSignature(line string, from int) bool {
	start := docs.SkipSpaces(line, from)
	if start == from {
		return false
	}
	body, _, _ := strings.Cut(line[start:], token.TextNewline)
	for end := strings.LastIndexByte(body, token.CharRightParen); end > 0; end = strings.LastIndexByte(body[:end], token.CharRightParen) {
		if l.readText(line, start+end+1) {
			l.name = body[:end+1]
			return true
		}
	}
	return false
}

func (l *alignedLine) readText(line string, from int) bool {
	start := docs.SkipSpaces(line, from)
	if start == from {
		return false
	}
	end := textEnd(line, start)
	l.text = line[start:end]
	return endsLine(line[end:])
}

func textEnd(line string, from int) int {
	if end := strings.IndexAny(line[from:], lineEnds); end >= 0 {
		return from + end
	}
	return len(line)
}

func endsLine(rest string) bool {
	return rest == token.TextNone || rest == token.TextNewline || rest == token.TextCRLF || rest == carriageReturn
}

func readUntagged(line string) (alignedLine, bool) {
	indent, at := readStar(line)
	if at < 0 {
		return alignedLine{}, false
	}
	blank, second := at, at
	if docs.SkipBlanks(line, at) > at {
		_, size := utf8.DecodeRuneInString(line[at:])
		second += size
	}
	if strings.HasPrefix(line[second:], phpdoc.TextTagMark) {
		return alignedLine{}, false
	}
	start := docs.SkipSpaces(line, at)
	if start == at {
		return alignedLine{}, false
	}
	end := textEnd(line, start)
	if start == end {
		end = docs.SkipBlanks(line, at)
		for start = at; start < end; {
			_, size := utf8.DecodeRuneInString(line[start:])
			blank, start = start, start+size
		}
		start = blank
		if start == at {
			return alignedLine{}, false
		}
	}
	if strings.HasSuffix(line[:end], token.TextBlockCommentEnd) || !endsLine(line[end:]) {
		return alignedLine{}, false
	}
	return alignedLine{indent: indent, text: line[start:end]}, true
}
