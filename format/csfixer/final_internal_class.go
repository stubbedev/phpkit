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
	entityAttributes = `entity orm\entity orm\mapping\entity mapping\entity document odm\document`
	optionsTogether  = "%s and %s are both given"
	namesInBoth      = "%v is in both " + optionInclude + " and " + optionExclude
)

var (
	markedInternal = []string{tagInternal}
	markedNotFinal = append([]string{token.TextFinal}, strings.Fields(entityAttributes)...)
	beforeClass    = tokens.SetOf(tokens.AttributeClose, token.DocComment, token.Comment, token.Readonly)
	finalClass     = finalInternalClass{onKind: onKind(token.Class), exclude: markedNotFinal, unmarked: true, attributes: true}
)

// finalInternalClass makes classes final by the tags and attributes that they have.
type finalInternalClass struct {
	onKind
	// include are names of which a class has at least one, unless there are none, and exclude those of
	// which it has none. Both are in lower case.
	include, exclude []string
	// unmarked tells that classes with neither a docblock nor an attribute become final too.
	unmarked   bool
	attributes bool
}

func newFinalInternalClass(o *options) fixer {
	r := finalInternalClass{
		onKind:     onKind(token.Class),
		unmarked:   o.flag(optionConsiderAbsentDocblockAsInternalClass, false),
		attributes: true,
	}
	var oldInclude, oldExclude bool
	r.include, oldInclude = o.classMarks(optionInclude, optionAnnotationInclude, markedInternal)
	r.exclude, oldExclude = o.classMarks(optionExclude, optionAnnotationExclude, markedNotFinal)
	r.attributes = !oldInclude && !oldExclude
	both := slices.DeleteFunc(slices.Clone(r.include), func(name string) bool { return !slices.Contains(r.exclude, name) })
	if len(both) > 0 {
		o.refuse(namesInBoth, both)
	}
	return r
}

// classMarks gives the names of an option that has a deprecated name too, and whether they are from that.
func (o *options) classMarks(name, deprecated string, otherwise []string) (marks []string, old bool) {
	marks, was := o.markNames(name, otherwise), o.markNames(deprecated, otherwise)
	if slices.Equal(was, otherwise) {
		return marks, false
	}
	if !slices.Equal(marks, otherwise) {
		o.refuse(optionsTogether, name, deprecated)
	}
	return was, true
}

func (o *options) markNames(option string, otherwise []string) []string {
	var names []string
	for _, given := range o.texts(option, otherwise, nil) {
		if given == token.TextNone {
			o.refuse(optionIs, option, given)
		}
		name := token.ToLowerASCII(strings.TrimPrefix(given, phpdoc.TextTagMark))
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func (r finalInternalClass) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(token.Class) && r.wants(f, i) {
			f.Insert(i, tokens.Of(token.Final), tokens.Space(oneSpace))
		}
	}
}

func (r finalInternalClass) wants(f *file, class int) bool {
	if m := f.ClassModifiers(class); f.IsAnonymousClass(class) || m.Final != tokens.None || m.Abstract != tokens.None {
		return false
	}
	marked, included := false, false
	for i := f.PrevNonSpace(class); f.At(i).In(beforeClass); i = f.PrevNonSpace(i) {
		var names []string
		switch t := f.At(i); {
		case t.Is(tokens.AttributeClose) && r.attributes:
			end := i
			i = f.BlockStart(i)
			names = f.attributeNames(i, end)
		case t.Is(token.DocComment):
			names = classTags(t.Text)
		default:
			continue
		}
		if containsAny(names, r.exclude) {
			return false
		}
		marked = true
		included = included || len(r.include) == 0 || containsAny(names, r.include)
	}
	return included || !marked && r.unmarked
}

func containsAny(names, of []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(of, name) })
}

// classTags gives what follows the first @ of each annotation, up to white space or a parenthesis, in
// lower case.
func classTags(doc string) []string {
	var tags []string
	for _, a := range docs.Parse(doc).Annotations() {
		if tag := firstTag(a.String()); tag != token.TextNone {
			tags = append(tags, token.ToLowerASCII(tag))
		}
	}
	return tags
}

func firstTag(text string) string {
	for {
		at := strings.IndexByte(text, token.CharAt)
		if at < 0 {
			return token.TextNone
		}
		text = text[at+1:]
		end := 0
		for end < len(text) && text[end] != token.CharLeftParen && !docs.IsSpaceAt(text, end) {
			end++
		}
		if end > 0 {
			return text[:end]
		}
	}
}

// attributeNames gives all names between two places as they are written, but in lower case.
func (f *file) attributeNames(start, end int) []string {
	var names []string
	var name strings.Builder
	for i := f.Next(start); i != tokens.None && i <= end; i = f.Next(i) {
		if t := f.At(i); t.In(nameKinds) {
			name.WriteString(token.ToLowerASCII(t.Text))
		} else if name.Len() > 0 {
			names = append(names, name.String())
			name.Reset()
		}
	}
	return names
}
