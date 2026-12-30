package codeception

import (
	"iter"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/doctags"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	attributes = `Codeception\Attribute\`

	markGroup      = "group"
	markDepends    = "depends"
	markProvider   = "dataprovider"
	markExample    = "example"
	markExamples   = "examples"
	markExampleRow = "examplerow"

	commentTags = `@(group|depends)[ \t]+([^\r\n]*?)[ \t]*(?:\*/)?\r?(?:\n|$)`
)

var commentTag = regexp.MustCompile(commentTags)

// marker reads the attributes of Codeception and the tags that it takes in their place.
type marker struct {
	cb    *codex.Codebase
	files tests.Files
	doc   phpdoc.Doc
	arena *types.Arena
}

// given tells which kinds of data the attributes of a method give, whose tags then count no more.
type given struct{ examples, provider bool }

// read adds what is said at the class and at the method of a test.
func (m *marker) read(dst *tests.Table, test *tests.Test, k codex.Class, look codex.Lookup) error {
	decl := k.Decl()
	var by given
	for attr := range decl.Attributes() {
		m.attribute(dst, test, attr, &by)
	}
	if err := m.tags(test, tests.Place{File: decl.File().Path(), Span: decl.Span()}, given{}); err != nil {
		return err
	}
	by = given{}
	for attr := range look.Member().Attributes() {
		m.attribute(dst, test, attr, &by)
	}
	return m.tags(test, placeOf(look), by)
}

func (m *marker) attribute(dst *tests.Table, test *tests.Test, attr codex.Attribute, by *given) {
	if !token.HasPrefixFold(attr.Name(), attributes) {
		return
	}
	kind := token.ToLowerASCII(attr.Name()[len(attributes):])
	switch kind {
	case markExamples, markExampleRow:
		test.Data = append(test.Data, tests.Data{Place: test.Place, Kind: tests.DataList})
		by.examples = by.examples || kind == markExamples
		return
	case markProvider:
		by.provider = true
	case markGroup, markDepends:
	default:
		return
	}
	m.arena.Reset()
	for item := range attr.Args().Elems() {
		value := item.Value()
		if value.Kind() == types.KindClassConst {
			value = m.cb.Expand(m.arena, value)
		}
		text, ok := value.StringValue()
		if !ok {
			dst.Unread = append(dst.Unread, tests.Unread{Place: test.Place, Part: partOf(kind)})
			continue
		}
		m.say(test, kind, strings.Clone(text))
	}
}

func partOf(kind string) tests.Part {
	switch kind {
	case markGroup:
		return tests.PartGroup
	case markDepends:
		return tests.PartNeed
	}
	return tests.PartData
}

func (m *marker) tags(test *tests.Test, at tests.Place, by given) error {
	file, err := m.files.File(at.File)
	if err != nil {
		return err
	}
	for tag, value := range doctags.At(&m.doc, file, at.Span) {
		switch kind := token.ToLowerASCII(tag); kind {
		case markExample:
			if !by.examples {
				test.Data = append(test.Data, tests.Data{Place: test.Place, Kind: tests.DataList})
			}
		case markProvider:
			if !by.provider {
				m.say(test, kind, value)
			}
		case markGroup, markDepends:
			m.say(test, kind, value)
		}
	}
	return nil
}

func (m *marker) say(test *tests.Test, kind, value string) {
	if kind != markProvider {
		noted(test, kind, value)
		return
	}
	class, method, ok := strings.Cut(value, token.TextDoubleColon)
	if !ok {
		class, method = token.TextNone, value
	}
	if class = lexer.TrimLeadingSeparator(class); class == token.TextNone {
		class = test.Class
	}
	data := tests.Data{Class: class, Name: method, Kind: tests.DataMethod}
	if from, ok := m.cb.Class(class); ok {
		if look, ok := from.Method(method); ok {
			data.Place = placeOf(look)
		}
	}
	if !slices.Contains(test.Data, data) {
		test.Data = append(test.Data, data)
	}
}

// noted adds a group or a test that is needed, which is named as in its ID or by its method alone.
func noted(test *tests.Test, kind, value string) {
	if kind == markGroup {
		if !slices.Contains(test.Groups, value) {
			test.Groups = append(test.Groups, value)
		}
		return
	}
	need := tests.Need{Class: test.Class, Name: value}
	if class, method, ok := strings.Cut(value, idMark); ok {
		need = tests.Need{Class: lexer.TrimLeadingSeparator(class), Name: strings.TrimPrefix(method, idMark)}
	}
	if !slices.Contains(test.Needs, need) {
		test.Needs = append(test.Needs, need)
	}
}

// commented adds what the comments of a script say.
func commented(test *tests.Test, src string, version token.Version) {
	for comment := range comments(src, version) {
		for _, found := range commentTag.FindAllStringSubmatch(comment, -1) {
			noted(test, found[1], found[2])
		}
	}
}

func comments(src string, version token.Version) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, t := range lexer.Lex(src, version) {
			if (t.Kind == token.Comment || t.Kind == token.DocComment) && !yield(t.Text(src)) {
				return
			}
		}
	}
}
