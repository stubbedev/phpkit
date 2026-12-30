package stub

import (
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// comment is a docblock, which opens with its first line.
type comment struct {
	*writer
	open bool
}

func (w *writer) doc() *comment { return &comment{writer: w} }

func (d *comment) line(parts ...string) {
	if !d.open {
		d.open = true
		d.add(d.indent, docOpens)
	}
	d.add(d.indent, docLine)
	d.add(parts...)
}

func (d *comment) end() { d.add(token.TextNewline) }

func (d *comment) close() {
	if d.open {
		d.add(d.indent, docCloses)
	}
}

// typed writes a tag with a type, unless there is none, and what stands after it.
func (d *comment) typed(tag phpdoc.TagKind, t types.Type, after string) {
	if t.IsNil() {
		return
	}
	d.line(tag.Written(), between)
	d.typ(t)
	d.add(after)
	d.end()
}

var flagTags = [...]struct {
	flag codex.DocFlags
	tag  phpdoc.TagKind
}{
	{codex.Deprecated, phpdoc.TagDeprecated},
	{codex.Internal, phpdoc.TagInternal},
	{codex.Final, phpdoc.TagFinal},
	{codex.Immutable, phpdoc.TagImmutable},
	{codex.Readonly, phpdoc.TagReadonly},
	{codex.Pure, phpdoc.TagPure},
	{codex.ConsistentConstructor, phpdoc.TagConsistentConstructor},
	{codex.Impure, phpdoc.TagImpure},
	{codex.AllowPrivateMutation, phpdoc.TagAllowPrivateMutation},
	{codex.AllMethodsPure, phpdoc.TagAllMethodsPure},
	{codex.AllMethodsImpure, phpdoc.TagAllMethodsImpure},
	{codex.MutationFree, phpdoc.TagMutationFree},
}

func (d *comment) tags(f codex.DocFlags) {
	for _, known := range flagTags {
		if f&known.flag != 0 {
			d.line(known.tag.Written())
			d.end()
		}
	}
}

var variances = [...]phpdoc.Variance{types.Invariant: phpdoc.Invariant, types.Covariant: phpdoc.Covariant, types.Contravariant: phpdoc.Contravariant}

func (d *comment) template(t codex.Template) {
	d.line(phpdoc.TemplateWritten(variances[t.Variance()]), between, t.Name())
	for _, part := range [...]struct {
		before string
		typ    types.Type
	}{{ofBound, t.Bound()}, {superBound, t.Lower()}, {assigned, t.Default()}} {
		if !part.typ.IsNil() {
			d.add(part.before)
			d.typ(part.typ)
		}
	}
	d.end()
}

var inheritTags = map[codex.InheritKind]phpdoc.TagKind{
	codex.InheritExtends: phpdoc.TagExtends, codex.InheritImplements: phpdoc.TagImplements, codex.InheritUse: phpdoc.TagUse,
	codex.InheritRequireExtends: phpdoc.TagRequireExtends, codex.InheritRequireImplements: phpdoc.TagRequireImplements, codex.InheritSealed: phpdoc.TagSealed,
}

func (w *writer) classDoc(c codex.ClassLike) {
	d := w.doc()
	for t := range c.Templates() {
		d.template(t)
	}
	for h := range c.Inherits() {
		d.line(inheritTags[h.Kind()].Written(), between, token.TextNamespaceSeparator, h.Name())
		for i, arg := range numbered(h.Args()) {
			if i == 0 {
				d.add(opensArguments)
			} else {
				d.add(listed)
			}
			d.typ(arg)
		}
		if h.NumArgs() > 0 {
			d.add(closesArguments)
		}
		d.end()
	}
	for m := range c.Mixins() {
		d.typed(phpdoc.TagMixin, m, token.TextNone)
	}
	for m := range c.Members(codex.Unnoted{}) {
		if tag, told := pseudoTags[m.Origin()]; told {
			d.line(tag.Written(), between)
			d.pseudo(m)
			d.end()
		}
	}
	d.tags(c.Doc())
	d.close()
}

var pseudoTags = map[codex.Origin]phpdoc.TagKind{
	codex.PseudoProperty: phpdoc.TagProperty, codex.PseudoPropertyRead: phpdoc.TagPropertyRead, codex.PseudoPropertyWrite: phpdoc.TagPropertyWrite,
	codex.PseudoMethod: phpdoc.TagMethod,
}

func (d *comment) pseudo(m codex.Member) {
	d.flags(m.Flags() & symbols.Static)
	if !m.Type().IsNil() {
		d.typ(m.Type())
		d.add(between)
	}
	if m.Kind() == symbols.Property {
		d.add(token.TextVariablePrefix)
	}
	d.text.members[keyOf(m.Kind(), m.Name())] = d.named(m.Name())
	if m.Kind() == symbols.Method {
		d.params(m, codex.Param.Type)
	}
}

var assertTags = [...]phpdoc.TagKind{codex.Asserts: phpdoc.TagAssert, codex.AssertsIfTrue: phpdoc.TagAssertIfTrue, codex.AssertsIfFalse: phpdoc.TagAssertIfFalse}

func (w *writer) memberDoc(m codex.Member) {
	d := w.doc()
	for t := range m.Templates() {
		d.template(t)
	}
	for p := range m.Params() {
		named := between + token.TextVariablePrefix + p.Name()
		d.typed(phpdoc.TagParam, p.DocType(), named)
		d.typed(phpdoc.TagParamOut, p.Out(), named)
		d.typed(phpdoc.TagParamClosureThis, p.ClosureThis(), named)
		for _, known := range paramTags {
			if p.Doc()&known.flag != 0 {
				d.line(known.tag.Written(), named)
				d.end()
			}
		}
	}
	returns := phpdoc.TagVar
	if m.Kind() == symbols.Method {
		returns = phpdoc.TagReturn
	}
	d.typed(returns, m.DocType(), token.TextNone)
	for t := range m.Throws() {
		d.typed(phpdoc.TagThrows, t, token.TextNone)
	}
	for a := range m.Assertions() {
		d.assertion(a)
	}
	d.typed(phpdoc.TagSelfOut, m.SelfOut(), token.TextNone)
	d.typed(phpdoc.TagIfThisIs, m.IfThisIs(), token.TextNone)
	if m.Flags()&symbols.Positional != 0 {
		d.line(phpdoc.TagNoNamedArguments.Written())
		d.end()
	}
	d.tags(m.Doc())
	d.close()
}

var paramTags = [...]struct {
	flag codex.ParamDocFlags
	tag  phpdoc.TagKind
}{
	{codex.ImmediatelyInvoked, phpdoc.TagParamImmediatelyInvokedCallable},
	{codex.LaterInvoked, phpdoc.TagParamLaterInvokedCallable},
	{codex.PureUnlessCallableIsImpure, phpdoc.TagPureUnlessCallableIsImpure},
	{codex.PureUnlessParameterPassed, phpdoc.TagPureUnlessParameterPassed},
}

func (d *comment) assertion(a codex.Assertion) {
	d.line(assertTags[a.Kind()].Written(), between)
	if a.Negated() {
		d.add(negated)
	}
	if a.Equality() {
		d.add(equality)
	}
	d.typ(a.Type())
	d.add(between, token.TextVariablePrefix, a.Target())
	if a.Member() != token.TextNone {
		d.add(member, a.Member())
		if a.Call() {
			d.add(token.TextLeftParen, token.TextRightParen)
		}
	}
	d.end()
}
