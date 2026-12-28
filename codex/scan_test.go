package codex_test

import (
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	scanDir      = "testdata/scan"
	sourceGlob   = "*.php"
	goldenExt    = ".txt"
	listSep      = ", "
	flagSep      = ","
	indent       = "  "
	errGlob      = "no sources in %s"
	lineClass    = "%s %s [%s] doc=%s parent=%q interfaces=%v traits=%v backing=%s"
	lineTemplate = "%stemplate %s of %s super %s = %s variance=%d"
	lineInherit  = "%sinherit %d %s<%s>"
	lineAlias    = "%salias %s = %s"
	lineMixin    = "%smixin %s"
	lineAttr     = "%sattribute %s %s"
	lineAdapt    = "%sadapt %s::%s as %q insteadof %v visibility=%s changes=%v"
	lineMember   = "%s%s %s %s/%s [%s] doc=%s origin=%d native=%s doc-type=%s value=%s self-out=%s throws=%s"
	lineParam    = "%sparam $%s [%s] native=%s doc-type=%s out=%s default=%s doc=%s"
	lineAssert   = "%sassert %d %s->%s %s negated=%v call=%v"
	lineFunction = "function"
	lineConstant = "const %s value=%s doc-type=%s doc=%s"
	lineIssue    = "issue %q: %s"
	lineStrict   = "strict_types"
	textNone     = "-"
)

var (
	flagNames    = [...]string{flagAbstract, flagFinal, flagReadonly, flagStatic, flagByRef, flagVariadic, flagPromoted, flagOptional, token.TextNone, token.TextNone, flagUnreadable, flagUnwritable, flagPositional}
	docFlagNames = [...]string{
		docDeprecated, docInternal, docFinal, docImmutable, docReadonly, docPure, docConsistentConstructor, docImpure, docNoDiscard,
		docAllowPrivateMutation, docAllMethodsPure, docAllMethodsImpure, docMutationFree, token.TextNone, docReadsStateOnly, docReturnTypeWillChange,
	}
	paramDocFlagNames = [...]string{paramImmediatelyInvoked, paramLaterInvoked, paramPureUnlessCallableIsImpure, paramPureUnlessParameterPassed, paramTypedByProperty, paramKeptByReference, paramKeptUntyped, paramHandedOn, paramOnlyCalled}
)

const (
	flagAbstract             = "abstract"
	flagFinal                = "final"
	flagReadonly             = "readonly"
	flagStatic               = "static"
	flagByRef                = "byref"
	flagVariadic             = "variadic"
	flagPromoted             = "promoted"
	flagOptional             = "optional"
	flagUnreadable           = "unreadable"
	flagUnwritable           = "unwritable"
	flagPositional           = "positional"
	docDeprecated            = "deprecated"
	docInternal              = "internal"
	docFinal                 = "final"
	docImmutable             = "immutable"
	docReadonly              = "readonly"
	docPure                  = "pure"
	docConsistentConstructor = "consistent-constructor"
	docImpure                = "impure"
	docNoDiscard             = "no-discard"
	docAllowPrivateMutation  = "allow-private-mutation"
	docAllMethodsPure        = "all-methods-pure"
	docAllMethodsImpure      = "all-methods-impure"
	docMutationFree          = "mutation-free"
	docReadsStateOnly        = "reads-state-only"
	docReturnTypeWillChange  = "return-type-will-change"

	paramImmediatelyInvoked         = "immediately-invoked"
	paramLaterInvoked               = "later-invoked"
	paramPureUnlessCallableIsImpure = "pure-unless-callable-is-impure"
	paramPureUnlessParameterPassed  = "pure-unless-parameter-passed"
	paramTypedByProperty            = "typed-by-property"
	paramKeptByReference            = "kept-by-reference"
	paramKeptUntyped                = "kept-untyped"
	paramHandedOn                   = "handed-on"
	paramOnlyCalled                 = "only-called"
)

func setNames(set uint16, words []string) string {
	var out []string
	for i, w := range words {
		if w != token.TextNone && set&(1<<i) != 0 {
			out = append(out, w)
		}
	}
	return strings.Join(out, flagSep)
}

func show(t types.Type) string {
	if t.IsNil() {
		return textNone
	}
	return t.String()
}

func shows(ts iter.Seq[types.Type]) string {
	var out []string
	for t := range ts {
		out = append(out, show(t))
	}
	return strings.Join(out, listSep)
}

func scan(tb testing.TB, path, src string) *codex.File {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	resolved := names.Resolve(tree, src)
	return codex.Scan(path, tree, src, resolved, symbols.Build(tree, src, resolved))
}

type description []string

func (d *description) add(format string, args ...any) { *d = append(*d, fmt.Sprintf(format, args...)) }

func flags(fl symbols.Flags) string { return setNames(uint16(fl), flagNames[:]) }

func docs(f codex.DocFlags) string { return setNames(uint16(f), docFlagNames[:]) }

func paramDocs(f codex.ParamDocFlags) string { return setNames(uint16(f), paramDocFlagNames[:]) }

func (d *description) member(prefix, kind string, m codex.Member) {
	d.add(lineMember, prefix, kind, m.Name(), m.Visibility(), m.SetVisibility(), flags(m.Flags()), docs(m.Doc()), m.Origin(),
		show(m.Native()), show(m.DocType()), show(m.Value()), show(m.SelfOut()), shows(m.Throws()))
	for a := range m.Attributes() {
		d.add(lineAttr, prefix+indent, a.Name(), show(a.Args()))
	}
	for t := range m.Templates() {
		d.add(lineTemplate, prefix+indent, t.Name(), show(t.Bound()), show(t.Lower()), show(t.Default()), t.Variance())
	}
	for p := range m.Params() {
		d.add(lineParam, prefix+indent, p.Name(), flags(p.Flags()), show(p.Native()), show(p.DocType()), show(p.Out()), show(p.Default()),
			paramDocs(p.Doc()))
	}
	for a := range m.Assertions() {
		d.add(lineAssert, prefix+indent, a.Kind(), a.Target(), a.Member(), show(a.Type()), a.Negated(), a.Call())
	}
}

func (d *description) class(c codex.ClassLike) {
	d.add(lineClass, c.Kind(), c.Name(), flags(c.Flags()), docs(c.Doc()), c.Parent(), slices.Collect(c.Interfaces()),
		slices.Collect(c.Traits()), show(c.Backing()))
	for t := range c.Templates() {
		d.add(lineTemplate, indent, t.Name(), show(t.Bound()), show(t.Lower()), show(t.Default()), t.Variance())
	}
	for h := range c.Inherits() {
		d.add(lineInherit, indent, h.Kind(), h.Name(), shows(h.Args()))
	}
	for a := range c.Aliases() {
		d.add(lineAlias, indent, a.Name(), show(a.Type()))
	}
	for m := range c.Mixins() {
		d.add(lineMixin, indent, show(m))
	}
	for a := range c.Attributes() {
		d.add(lineAttr, indent, a.Name(), show(a.Args()))
	}
	for a := range c.Adaptations() {
		v, changes := a.Visibility()
		d.add(lineAdapt, indent, a.Trait(), a.Method(), a.Alias(), slices.Collect(a.InsteadOf()), v, changes)
	}
	for m := range c.Members(codex.Unnoted{}) {
		d.member(indent, m.Kind().String(), m)
	}
}

func describe(f *codex.File, src string) []string {
	d := describeDecls(f)
	for i := range f.Issues() {
		d.add(lineIssue, i.Span().Text(src), i.Message())
	}
	return d
}

func describeDecls(f *codex.File) description {
	var d description
	if f.StrictTypes() {
		d.add(lineStrict)
	}
	for c := range f.Classes() {
		d.class(c)
	}
	for fn := range f.Functions() {
		d.member(token.TextNone, lineFunction, fn)
	}
	for c := range f.Constants() {
		d.add(lineConstant, c.Name(), show(c.Value()), show(c.DocType()), docs(c.Doc()))
	}
	return d
}

func TestScan(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join(scanDir, sourceGlob))
	if err != nil || len(sources) == 0 {
		t.Fatalf(errGlob, scanDir)
	}
	for _, path := range sources {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(describe(scan(t, path, string(src)), string(src)), token.TextNewline) + token.TextNewline
		golden.Check(t, strings.TrimSuffix(path, token.TextSourceExtension)+goldenExt, codextest.SlashPaths(got, path))
	}
}
