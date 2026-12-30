package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	rulePintTypeAnnotationsOnly = "Pint/phpdoc_type_annotations_only"
	configDir                   = "config/"
	annotationMark              = string(rune(token.CharAt))
	docStart                    = token.TextDocCommentStart + token.TextNewline
	docIndent                   = oneSpace
)

// pintTypeAnnotationsOnly is the rule that Laravel Pint adds to those of PHP CS Fixer. It takes out the
// comments without an annotation, and of a docblock the lines without one.
type pintTypeAnnotationsOnly struct{ onAny }

func (pintTypeAnnotationsOnly) fix(f *file) {
	path := strings.ReplaceAll(f.path, token.TextNamespaceSeparator, token.TextPathSeparator)
	if strings.HasPrefix(path, configDir) || strings.Contains(path, token.TextPathSeparator+configDir) {
		return
	}
	for i := f.Len() - 1; i >= 0; i-- {
		switch t := f.At(i); {
		case t.Is(token.DocComment) && strings.Contains(t.Text, token.TextNewline):
			f.keepAnnotations(i)
		case !t.IsComment() || strings.Contains(t.Text, annotationMark):
		case t.Is(token.Comment) && f.At(f.PrevNonSpace(i)).Is(token.LeftBrace) && f.At(f.NextNonSpace(i)).Is(token.RightBrace):
			f.emptyComment(i)
		default:
			f.removeComment(i)
		}
	}
}

// emptyComment leaves the comment that is all of a body, without what it says.
func (f *file) emptyComment(i int) {
	if f.At(i).CommentStyle() == tokens.CommentHash {
		f.SetText(i, textHashComment)
		return
	}
	f.SetText(i, token.TextLineComment)
}

func (f *file) keepAnnotations(i int) {
	doc := f.At(i).Text
	var kept strings.Builder
	depth, indent, known := 0, docIndent, false
	for line := range strings.SplitSeq(doc, token.TextNewline) {
		if before, _, isLine := strings.Cut(line, string(rune(token.CharAsterisk))); !known && isLine &&
			before != token.TextNone && strings.Trim(before, token.TextSpaces) == token.TextNone {
			indent, known = before, true
		}
		if depth <= 0 && !strings.Contains(line, annotationMark) {
			continue
		}
		depth += strings.Count(line, string(rune(token.CharLeftBrace))) - strings.Count(line, string(rune(token.CharRightBrace)))
		kept.WriteString(line)
		kept.WriteByte(token.CharNewline)
	}
	if kept.Len() == 0 {
		f.removeComment(i)
		return
	}
	f.SetText(i, docStart+kept.String()+indent+token.TextBlockCommentEnd)
}

// removeComment clears a comment, and leaves one empty line in its place only when one was before it.
func (f *file) removeComment(i int) {
	prev, next := f.PrevNonSpace(i), f.NextNonSpace(i)
	emptyBefore := false
	for at := prev + 1; at < i; at++ {
		emptyBefore = emptyBefore || strings.Count(f.At(at).Text, token.TextNewline) > 1
	}
	f.ClearMerging(i)
	if prev == tokens.None || next == tokens.None {
		return
	}
	for at := prev + 1; at < next; at++ {
		space := f.At(at)
		if !space.Is(token.Whitespace) {
			continue
		}
		if strings.Count(space.Text, token.TextNewline) > 1 {
			end := space.Text[strings.LastIndexByte(space.Text, token.CharNewline):]
			if emptyBefore {
				end = token.TextNewline + end
			}
			f.SetText(at, end)
		}
		return
	}
}
