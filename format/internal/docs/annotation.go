package docs

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// OtherTag is the name of a tag that has none which can be read.
const OtherTag = "other"

const (
	msgTypeLines = "a type that is replaced has other lines than before"
	errTypeLines = "%w: %q by %q"
)

// ErrTypeLines is what a rule stops with that gives an annotation a type of more or fewer lines.
var ErrTypeLines = errors.New(msgTypeLines)

// Annotation is a tag with all lines that belong to it, from Start up to and with End.
type Annotation struct {
	block      *Block
	Start, End int
	tag        string
	types      string
	typesRead  bool
	typed      bool
}

func (a *Annotation) Lines() []Line {
	return a.block.Lines[a.Start : a.End+1]
}

func (a *Annotation) String() string {
	if a.Start == a.End {
		return string(a.block.Lines[a.Start])
	}
	return (&Block{Lines: a.Lines()}).String()
}

// Tag gives the name of the tag without its @.
func (a *Annotation) Tag() string {
	if a.tag == token.TextNone {
		a.tag = TagName(string(a.block.Lines[a.Start]))
	}
	return a.tag
}

func isTagChar(c byte) bool {
	return c >= token.CharLowerA && c <= token.CharLowerZ || c >= token.CharUpperA && c <= token.CharUpperZ ||
		c >= token.CharDigitZero && c <= token.CharDigitNine || c == token.CharUnderscore || c == token.CharMinus
}

// TagName gives the name of the first tag of a line that white space or the end follows, or OtherTag.
func TagName(line string) string {
	for i := range len(line) {
		if line[i] != token.CharAt {
			continue
		}
		end := i + 1
		for end < len(line) && isTagChar(line[end]) {
			end++
		}
		if end > i+1 && (end == len(line) || IsSpaceAt(line, end)) {
			return line[i+1 : end]
		}
	}
	return OtherTag
}

// Rename gives the tag another name.
func (a *Annotation) Rename(name string) {
	line := &a.block.Lines[a.Start]
	*line = Line(strings.Replace(string(*line), phpdoc.TextTagMark+a.Tag(), phpdoc.TextTagMark+name, 1))
	a.tag = name
}

// HasTypes tells whether the tag is one that a type may follow.
func (a *Annotation) HasTypes() bool {
	return typedTags[a.Tag()]
}

// Types gives the type of the annotation as it is written, and false when it has none that can be
// read.
func (a *Annotation) Types() (string, bool) {
	if !a.typesRead {
		a.typesRead = true
		a.types, a.typed = a.readTypes()
	}
	return a.types, a.typed
}

func (a *Annotation) readTypes() (string, bool) {
	if !a.HasTypes() {
		return token.TextNone, false
	}
	s := a.String()
	at := 0
	if strings.HasPrefix(s, firstLine) {
		at = len(firstLine)
	} else {
		at = SkipBlanks(s, 0)
		if at == len(s) || s[at] != token.CharAsterisk {
			return token.TextNone, false
		}
		at++
	}
	for at = SkipBlanks(s, at); at < len(s) && s[at] == token.CharAsterisk; {
		at = SkipBlanks(s, at+1)
	}
	tag := phpdoc.TextTagMark + a.Tag()
	if len(s) < at+len(tag) || !token.EqualFoldASCII(s[at:at+len(tag)], tag) {
		return token.TextNone, false
	}
	at += len(tag)
	start := SkipBlanks(s, at)
	if start == at {
		return token.TextNone, false
	}
	end := TypesEnd(s, start, func(end int) bool { return endsTypes(s[end:]) })
	if end < 0 {
		return token.TextNone, false
	}
	return s[start:end], true
}

// endsTypes tells whether a type may end before the text.
func endsTypes(rest string) bool {
	if rest == token.TextNone || rest == token.TextNewline || rest[0] == token.CharAsterisk || IsSpaceAt(rest, 0) {
		return true
	}
	if rest[0] == token.CharAmpersand {
		rest = rest[1:]
	}
	return rest != token.TextNone && (rest[0] == token.CharDot || rest[0] == token.CharDollar || IsSpaceAt(rest, 0))
}

// Type gives the type of the annotation, or nil when it has none that can be read.
func (a *Annotation) Type() *Type {
	types, ok := a.Types()
	if !ok {
		return nil
	}
	t := ParseType(types)
	return &t
}

// TypeList gives the parts of a union or an intersection, or the only type.
func (a *Annotation) TypeList() []string {
	t := a.Type()
	if t == nil {
		return nil
	}
	return t.Types()
}

// NormalizedTypes gives TypeList in lower case and sorted, also within each.
func (a *Annotation) NormalizedTypes() []string {
	t := a.Type()
	if t == nil {
		return nil
	}
	lower := t.Map(func(t Type) Type { return ParseType(token.ToLowerASCII(t.Text)) })
	sorted := lower.Sort(func(a, b Type) int { return strings.Compare(a.Text, b.Text) })
	return sorted.Types()
}

// SetTypes writes other types where the ones of the annotation are.
func (a *Annotation) SetTypes(types []string) {
	was, _ := a.Types()
	glue := unionGlue
	if t := a.Type(); t.Glue != token.TextNone {
		glue = t.Glue
	}
	now := strings.Join(types, glue)
	if was == now {
		return
	}
	before, after := splitLines(was), splitLines(now)
	if len(before) != len(after) {
		panic(fmt.Errorf(errTypeLines, ErrTypeLines, was, now))
	}
	for i, l := range after {
		line := &a.block.Lines[a.Start+i]
		*line = Line(strings.Replace(string(*line), string(before[i]), string(l), 1))
	}
	a.typesRead = false
}

// Variable gives the variable that the annotation is about with its $, or nothing.
func (a *Annotation) Variable() string {
	types, _ := a.Types()
	s := a.String()
	tag := phpdoc.TextTagMark + a.Tag()
	for from := 0; ; {
		at := strings.Index(s[from:], tag)
		if at < 0 {
			return token.TextNone
		}
		from += at + len(tag)
		start := SkipSpaces(s, from)
		if start == from {
			continue
		}
		if strings.HasPrefix(s[start:], types) {
			if name := variableAt(s, SkipSpaces(s, start+len(types))); name != token.TextNone {
				return name
			}
		}
		if name := variableAt(s, start); name != token.TextNone {
			return name
		}
	}
}

func variableAt(s string, i int) string {
	if i < len(s) && s[i] == token.CharAmpersand {
		i = SkipSpaces(s, i+1)
	}
	if strings.HasPrefix(s[i:], token.TextEllipsis) {
		i = SkipSpaces(s, i+len(token.TextEllipsis))
	}
	if i == len(s) || s[i] != token.CharDollar {
		return token.TextNone
	}
	end := IdentifierEnd(s, i+1)
	if end < 0 {
		return token.TextNone
	}
	return s[i:end]
}

// Remove takes the annotation out of the docblock.
func (a *Annotation) Remove() {
	for i := range a.Lines() {
		line := &a.block.Lines[a.Start+i]
		switch s := string(*line); {
		case line.IsStart() && !line.IsEnd():
			*line = Line(keepStart(s))
		case line.IsEnd() && !line.IsStart():
			*line = Line(keepEnd(s))
		default:
			*line = token.TextNone
		}
	}
	a.typesRead = false
}

func keepStart(s string) string {
	end := strings.Index(s, firstLine) + len(firstLine)
	return s[:end] + s[lineEnd(s, end):]
}

// lineEnd gives where the line that a place is on ends, before its \n.
func lineEnd(s string, from int) int {
	if end := strings.IndexByte(s[from:], token.CharNewline); end >= 0 {
		return from + end
	}
	return len(s)
}

func keepEnd(s string) string {
	start := SkipSpaces(s, 0)
	end := strings.LastIndex(s[:lineEnd(s, start)], token.TextBlockCommentEnd)
	if end <= start {
		return s
	}
	return s[:start] + s[end:]
}

var typedTags = func() map[string]bool {
	tags := make(map[string]bool, len(TagsWithTypes))
	for _, t := range TagsWithTypes {
		tags[t] = true
	}
	return tags
}()

// TagsWithTypes are the tags that a type follows, in the order of PHP CS Fixer.
var TagsWithTypes = []string{
	TagExtends, TagImplements, TagMethod, TagParam, TagParamOut, TagPHPStanImport, TagPHPStanType, tagPHPStanVar,
	TagProperty, TagPropertyRead, TagPropertyWrite, TagPsalmImport, TagPsalmType, tagPsalmVar, TagReturn, TagThrows,
	TagType, TagVar,
}

// The names of tags, without their @.
const (
	TagExtends       = "extends"
	TagImplements    = "implements"
	TagMethod        = "method"
	TagParam         = "param"
	TagParamOut      = "param-out"
	TagProperty      = "property"
	TagPropertyRead  = "property-read"
	TagPropertyWrite = "property-write"
	TagReturn        = "return"
	TagThrows        = "throws"
	TagType          = "type"
	TagVar           = "var"
	TagPHPStanImport = "phpstan-import-type"
	TagPHPStanType   = "phpstan-type"
	tagPHPStanVar    = "phpstan-var"
	TagPsalmImport   = "psalm-import-type"
	TagPsalmType     = "psalm-type"
	tagPsalmVar      = "psalm-var"
)

// Together tells whether two tags are of one of the groups.
func Together(first, second string, groups [][]string) bool {
	return first == second || slices.ContainsFunc(groups, func(g []string) bool {
		return slices.Contains(g, first) && slices.Contains(g, second)
	})
}
