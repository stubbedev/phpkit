package stub_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/stub"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	errStub    = "PHP %s: the stub of %s: %v\n%s"
	errTells   = "PHP %s: the stub of %s tells\n%s\nnot\n%s\n%s"
	errNamedAt = "PHP %s: %s has its name at %q"
	lineHead   = "%s %s %s parent=%s interfaces=%v doc=%d"
	lineOf     = "%s %s %s native=%s doc=%s value=%s flags=%s set=%s %d"
	ofAnything = "<mixed, mixed>"
	examples   = "testdata/examples.txt"
	kept       = codex.Deprecated | codex.Pure | codex.Impure
)

func written(t types.Type) string {
	if t.IsNil() {
		return token.TextNone
	}
	return string(t.AppendSource(nil))
}

func templates(lines []string, of func(func(codex.Template) bool)) []string {
	for t := range of {
		lines = append(lines, fmt.Sprint(t.Name(), written(t.Bound()), written(t.Lower()), written(t.Default()), t.Variance()))
	}
	return lines
}

// native leaves out what a declaration does not tell.
func native(m codex.Member) string {
	if m.Name() == token.TextConstructor || m.Name() == token.TextDestructor {
		return token.TextNone
	}
	return strings.ReplaceAll(written(m.Native()), ofAnything, token.TextNone)
}

func toldOfMember(m codex.Member) []string {
	lines := []string{fmt.Sprintf(lineOf, m.Kind(), m.Name(), m.Visibility(), native(m), written(m.DocType()), written(m.Value()), m.Flags(), m.SetVisibility(), m.Doc()&kept)}
	lines = templates(lines, m.Templates())
	for p := range m.Params() {
		lines = append(lines, fmt.Sprint(p.Name(), p.Flags(), written(p.Native()), written(p.DocType()), written(p.Out()), written(p.ClosureThis()), written(p.Default())))
	}
	for t := range m.Throws() {
		lines = append(lines, written(t))
	}
	for a := range m.Assertions() {
		lines = append(lines, fmt.Sprint(a.Kind(), a.Target(), a.Member(), a.Call(), written(a.Type()), a.Negated(), a.Equality()))
	}
	return append(lines, written(m.SelfOut()), written(m.IfThisIs()))
}

func toldOfClass(c codex.ClassLike) []string {
	lines := []string{fmt.Sprintf(lineHead, c.Kind(), c.Name(), c.Flags(), c.Parent(), slices.Collect(c.Interfaces()), c.Doc()&kept)}
	lines = templates(lines, c.Templates())
	for h := range c.Inherits() {
		lines = append(lines, h.Name(), fmt.Sprint(h.Kind()))
		for arg := range h.Args() {
			lines = append(lines, written(arg))
		}
	}
	var members []string
	for m := range c.Members(codex.Unnoted{}) {
		members = append(members, fmt.Sprint(m.Origin(), toldOfMember(m)))
	}
	slices.Sort(members)
	return append(lines, members...)
}

type checking struct {
	*testing.T
	v token.Version
}

// scanned reads a stub back.
func (c checking) scanned(name string, text stub.Text, use func(*codex.File)) {
	c.Helper()
	tree, err := parser.Parse(text.Src, builtins.Syntax)
	if err == nil {
		err = tree.Err(name, text.Src)
	}
	if err != nil {
		c.Errorf(errStub, c.v, name, err, text.Src)
		return
	}
	resolved := names.Resolve(tree, text.Src)
	use(codex.Scan(builtins.Path, tree, text.Src, resolved, symbols.BuildFor(c.v, tree, text.Src, resolved)))
}

func (c checking) same(name string, got, want []string, src string) {
	c.Helper()
	if !slices.Equal(got, want) {
		c.Errorf(errTells, c.v, name, strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline), src)
	}
}

func (c checking) at(text stub.Text, at ast.Span, name string) {
	c.Helper()
	if got := at.Text(text.Src); got != lexer.LastSegment(name) {
		c.Errorf(errNamedAt, c.v, name, got)
	}
}

// TestStubsTellTheSame reads back the stub of all that PHP declares.
func TestStubsTellTheSame(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		t.Run(v.String(), func(t *testing.T) {
			t.Parallel()
			c, f := checking{t, v}, codex.Builtins(v)
			for class := range f.Classes() {
				text := stub.Class(class)
				c.at(text, text.Name, class.Name())
				for m := range class.Members(codex.Unnoted{}) {
					at, _ := text.Member(m.Kind(), m.Name())
					c.at(text, at, m.Name())
				}
				c.scanned(class.Name(), text, func(f *codex.File) {
					for got := range f.Classes() {
						c.same(class.Name(), toldOfClass(got), toldOfClass(class), text.Src)
					}
				})
			}
			for fn := range f.Functions() {
				text := stub.Function(fn)
				c.at(text, text.Name, fn.Name())
				c.scanned(fn.Name(), text, func(f *codex.File) {
					for got := range f.Functions() {
						c.same(fn.Name(), toldOfMember(got), toldOfMember(fn), text.Src)
					}
				})
			}
			for constant := range f.Constants() {
				text := stub.Constant(constant)
				c.at(text, text.Name, constant.Name())
				c.scanned(constant.Name(), text, func(*codex.File) {})
			}
		})
	}
}

func TestExamples(t *testing.T) {
	f := codex.Builtins(token.PHP85)
	var out strings.Builder
	for class := range f.Classes() {
		if slices.Contains(shown[:], class.Name()) {
			out.WriteString(stub.Class(class).Src)
		}
	}
	for fn := range f.Functions() {
		if slices.Contains(shown[:], fn.Name()) {
			out.WriteString(stub.Function(fn).Src)
		}
	}
	golden.Check(t, examples, out.String())
}

const (
	shownClass    = "ArrayObject"
	shownDom      = `Dom\Attr`
	shownEnum     = "RoundingMode"
	shownFunction = "array_filter"
	shownPattern  = "preg_match"
)

var shown = [...]string{shownClass, shownDom, shownEnum, shownFunction, shownPattern}
