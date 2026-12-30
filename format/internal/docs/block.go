// Package docs reads and changes docblocks a line at a time, as the DocBlock classes of PHP CS Fixer
// do, so that a rule leaves alone what it is not about.
package docs

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	newlines    = "\r\n"
	contentLine = " * "
	emptyLine   = " *"
	lastLine    = " " + token.TextBlockCommentEnd
	firstLine   = token.TextDocCommentStart
	spaced      = " "
	star        = "*"
	nul         = "\x00"
	horizontal  = token.TextBlanks
)

// Block is a docblock. The lines keep their ends, and a line that is empty is one that was removed.
type Block struct {
	Lines       []Line
	annotations []*Annotation
	read        bool
}

type Line string

func Parse(text string) *Block {
	return &Block{Lines: splitLines(text)}
}

// splitLines cuts a text after the ends of lines that follow each other: empty lines, which a
// docblock has none of, stay with the line before them.
func splitLines(text string) []Line {
	lines := make([]Line, 0, strings.Count(text, token.TextNewline)+1)
	for text != token.TextNone {
		end := strings.IndexAny(text, newlines)
		if end < 0 {
			return append(lines, Line(text))
		}
		if end == 0 && len(lines) == 0 {
			end = len(text) - len(strings.TrimLeft(text, newlines))
			lines = append(lines, Line(text[:end]))
			text = text[end:]
			continue
		}
		end += len(text[end:]) - len(strings.TrimLeft(text[end:], newlines))
		lines = append(lines, Line(text[:end]))
		text = text[end:]
	}
	return lines
}

func (b *Block) String() string {
	size := 0
	for _, l := range b.Lines {
		size += len(l)
	}
	var text strings.Builder
	text.Grow(size)
	for _, l := range b.Lines {
		text.WriteString(string(l))
	}
	return text.String()
}

const (
	nextLine       = 0x85
	mongolianVowel = 0x180E
)

// spaceSize gives how long the white space at a place is, or 0 where there is none. That of Unicode
// is some too, but the ends of lines among it are no blanks.
func spaceSize(s string, i int) (size int, blank bool) {
	c := s[i]
	if c < utf8.RuneSelf {
		if strings.IndexByte(token.TextSpaces, c) < 0 {
			return 0, false
		}
		return 1, c == token.CharSpace || c == token.CharTab
	}
	r, size := utf8.DecodeRuneInString(s[i:])
	if !IsSpace(r) {
		return 0, false
	}
	return size, IsBlank(r)
}

// IsBlank tells whether a character is \h in a pattern of PHP with the flag u.
func IsBlank(r rune) bool {
	return r == token.CharTab || r == mongolianVowel || unicode.Is(unicode.Zs, r)
}

// IsSpace tells whether a character is \s in a pattern of PHP with the flag u.
func IsSpace(r rune) bool {
	return IsBlank(r) || r >= token.CharNewline && r <= token.CharCarriageReturn || r == nextLine || unicode.Is(unicode.Z, r)
}

// IsSpaceAt tells whether white space is at a place.
func IsSpaceAt(s string, i int) bool {
	size, _ := spaceSize(s, i)
	return size > 0
}

func HasSpace(s string) bool {
	for i := range s {
		if IsSpaceAt(s, i) {
			return true
		}
	}
	return false
}

func EndsWithSpace(s string) bool {
	_, size := utf8.DecodeLastRuneInString(s)
	return size > 0 && IsSpaceAt(s, len(s)-size)
}

func SkipSpaces(s string, i int) int {
	for i < len(s) {
		size, _ := spaceSize(s, i)
		if size == 0 {
			break
		}
		i += size
	}
	return i
}

// SkipBlanks skips the white space that is on the line.
func SkipBlanks(s string, i int) int {
	for i < len(s) {
		size, blank := spaceSize(s, i)
		if !blank {
			break
		}
		i += size
	}
	return i
}

// IsUseful tells whether the line says anything.
func (l Line) IsUseful() bool {
	s := string(l)
	if strings.TrimLeft(s, token.TextSpaces+nul+star+token.TextPathSeparator) == token.TextNone {
		return false
	}
	for i := range len(s) {
		if s[i] == token.CharAsterisk && SkipSpaces(s, i+1) < len(s) {
			return true
		}
	}
	return false
}

// HasTag tells whether an @ is the first thing on the line.
func (l Line) HasTag() bool {
	s := string(l)
	for i := range len(s) {
		if s[i] == token.CharAsterisk {
			if at := SkipSpaces(s, i+1); at < len(s) && s[at] == token.CharAt {
				return true
			}
		}
	}
	return false
}

func (l Line) IsStart() bool {
	return strings.Contains(string(l), firstLine)
}

func (l Line) IsEnd() bool {
	return strings.Contains(string(l), token.TextBlockCommentEnd)
}

// WithBlank gives the line with an empty one after it.
func (l Line) WithBlank() Line {
	s := string(l)
	at := SkipBlanks(s, 0)
	if at == len(s) || s[at] != token.CharAsterisk {
		return l
	}
	end := strings.IndexAny(s, newlines)
	if end < 0 {
		return l
	}
	newline := token.TextNewline
	if strings.HasPrefix(s[end:], token.TextCRLF) {
		newline = token.TextCRLF
	}
	if rest := s[end:]; rest != newline && rest != newline+token.TextNewline {
		return l
	}
	return Line(s + s[:at+1] + newline)
}

func (b *Block) IsMultiLine() bool {
	return len(b.Lines) != 1
}

// MakeMultiLine puts what is on the only line on one between the start and the end.
func (b *Block) MakeMultiLine(indent, newline string) {
	if b.IsMultiLine() {
		return
	}
	middle := indent + emptyLine + newline
	if entry := entry(b.Lines[0]); entry != token.TextNone {
		middle = indent + contentLine + entry + newline
	}
	b.Lines = []Line{Line(firstLine + newline), Line(middle), Line(indent + lastLine)}
	b.reset()
}

// MakeSingleLine puts all on one line when no more than one line says anything.
func (b *Block) MakeSingleLine() {
	if !b.IsMultiLine() {
		return
	}
	text := token.TextNone
	found := false
	for _, l := range b.Lines {
		if !l.IsUseful() {
			continue
		}
		if found {
			return
		}
		found = true
		text = entry(l)
	}
	b.Lines = []Line{Line(firstLine + spaced + text + lastLine)}
	b.reset()
}

func entry(l Line) string {
	s := strings.Trim(strings.ReplaceAll(string(l), token.TextBlockCommentEnd, token.TextNone), tokens.Blanks)
	if rest, ok := strings.CutPrefix(s, firstLine); ok {
		s = rest
	} else {
		s = strings.TrimPrefix(s, star)
	}
	return strings.Trim(s, tokens.Blanks)
}

func (b *Block) reset() {
	b.annotations = nil
	b.read = false
}

// Annotations gives the tags with all that belongs to each. They stay those of the first call, so that
// a rule may change lines as it goes over them.
func (b *Block) Annotations() []*Annotation {
	if b.read {
		return b.annotations
	}
	b.read = true
	tags := 0
	for _, l := range b.Lines {
		if l.HasTag() {
			tags++
		}
	}
	if tags == 0 {
		return nil
	}
	all := make([]Annotation, 0, tags)
	b.annotations = make([]*Annotation, 0, tags)
	for i := 0; i < len(b.Lines); i++ {
		if !b.Lines[i].HasTag() {
			continue
		}
		all = append(all, Annotation{block: b, Start: i, End: b.annotationEnd(i)})
		a := &all[len(all)-1]
		b.annotations = append(b.annotations, a)
		i = a.End
	}
	return b.annotations
}

func (b *Block) annotationEnd(start int) int {
	i := start + 1
	for ; i < len(b.Lines); i++ {
		if b.Lines[i].HasTag() {
			break
		}
		if !b.Lines[i].IsUseful() {
			if i+1 == len(b.Lines) || !b.Lines[i+1].IsUseful() || b.Lines[i+1].HasTag() {
				break
			}
		}
	}
	return i - 1
}

// Tagged gives the annotations whose tag has one of the names.
func (b *Block) Tagged(names ...string) []*Annotation {
	var all []*Annotation
	for _, a := range b.Annotations() {
		if slices.Contains(names, a.Tag()) {
			all = append(all, a)
		}
	}
	return all
}

// SummaryEnd gives the number of the last line of the text that a docblock starts with, or -1.
func (b *Block) SummaryEnd() int {
	reached := false
	for i, l := range b.Lines {
		tag := l.HasTag()
		useful := l.IsUseful()
		if reached && (tag || !useful) {
			return i - 1
		}
		if tag {
			return tokens.None
		}
		if useful {
			reached = true
		}
	}
	return tokens.None
}
