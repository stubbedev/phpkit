package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	paramAnnotation = phpdoc.TextTagMark + docs.TagParam
	leftBraceText   = string(rune(token.CharLeftBrace))
	rightBraceText  = string(rune(token.CharRightBrace))
	ampersandText   = string(rune(token.CharAmpersand))
)

type phpdocParamOrder struct{ onKind }

func (phpdocParamOrder) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.DocComment) {
			continue
		}
		open := f.NextOf(i, leftParen)
		if f.NextOf(i, tokens.Functions) == tokens.None || open == tokens.None {
			return
		}
		b := docs.Parse(f.At(i).Text)
		if params := b.Tagged(docs.TagParam); len(params) > 0 {
			orderParams(b, params, f.variablesIn(open, f.BlockEnd(open)))
			f.SetText(i, b.String())
		}
	}
}

var variables = tokens.SetOf(token.Variable)

func (f *file) variablesIn(open, end int) []string {
	var names []string
	for i := f.NextOf(open, variables); i != tokens.None && i < end; i = f.NextOf(i, variables) {
		names = append(names, f.At(i).Text)
	}
	return names
}

// orderParams puts the annotations of parameters in the order of the names, then those of no parameter
// and last what is between them.
func orderParams(b *docs.Block, params []*docs.Annotation, names []string) {
	texts := make([]string, len(params))
	for i, p := range params {
		texts[i] = p.String()
	}
	ordered := make([]string, 0, len(texts))
	placed := make([]bool, len(texts))
	for _, name := range names {
		for _, i := range paramsNamed(texts, name) {
			if !placed[i] {
				placed[i] = true
				ordered = append(ordered, texts[i])
			}
		}
	}
	for i, text := range texts {
		if !placed[i] {
			ordered = append(ordered, text)
		}
	}
	start, end := params[0].Start, params[len(params)-1].End
	between := slices.DeleteFunc(slices.Clone(b.Annotations()), func(a *docs.Annotation) bool {
		return a.Start < start || a.End > end
	})
	for _, a := range between {
		if a.Tag() != docs.TagParam {
			ordered = append(ordered, a.String())
		}
	}
	for i, a := range between {
		a.Remove()
		b.Lines[a.Start] = docs.Line(ordered[i])
	}
}

// paramsNamed gives the numbers of the annotations of a parameter: one, or all of a block in braces that
// starts with it.
func paramsNamed(texts []string, name string) []int {
	level := 0
	var block []int
	for i, text := range texts {
		opens := strings.Contains(text, leftBraceText)
		if level == 0 && isParamNamed(text, name) {
			if !opens {
				return []int{i}
			}
			block = []int{}
		}
		if opens {
			level++
		}
		level -= strings.Count(text, rightBraceText)
		if block != nil {
			block = append(block, i)
			if level == 0 {
				return block
			}
		}
	}
	return nil
}

func isParamNamed(text, name string) bool {
	named := func(at int) bool {
		rest, ok := strings.CutPrefix(strings.TrimPrefix(text[docs.SkipBlanks(text, at):], ampersandText), name)
		return ok && wordEnd(rest, 0) == 0
	}
	for i := range len(text) {
		if text[i] != token.CharAsterisk {
			continue
		}
		tag := docs.SkipBlanks(text, i+1)
		if !strings.HasPrefix(text[tag:], paramAnnotation) {
			continue
		}
		start := docs.SkipBlanks(text, tag+len(paramAnnotation))
		if named(start) || docs.TypesEnd(text, start, named) >= 0 {
			return true
		}
	}
	return false
}
