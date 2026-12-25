package main

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	attributeNamespace = `JetBrains\PhpStorm`
	attributeTypeAware = attributeNamespace + `\Internal\LanguageLevelTypeAware`
	attributeAvailable = attributeNamespace + `\Internal\PhpStormStubsElementAvailable`
	attributeTentative = attributeNamespace + `\Internal\TentativeType`
	attributeDeprecate = attributeNamespace + `\Deprecated`
	deprecatedAlways   = token.TextAttribute + token.TextNamespaceSeparator + token.TextDeprecatedClass + closeAttribute
	deprecatedSince    = token.TextAttribute + token.TextNamespaceSeparator + token.TextDeprecatedClass + token.TextLeftParen + token.TextSince + typeSep + singleQuote + "%s" + singleQuote + closeParen + closeAttribute
	attributeSince     = "Since"
	attributeUntil     = "Until"
	argFrom            = "from"
	argTo              = "to"
	argDefault         = "default"
	argTypeMap         = "languageLevelTypeMap"
	argVersion         = "version"
	extendsClause      = space + token.TextExtends + space
	implementsClause   = space + token.TextImplements + space
	willChange         = token.TextAttribute + token.TextNamespaceSeparator + token.TextReturnTypeChange + closeAttribute + space
	errSyntax          = "%s:%d: %s"
)

var tagRoles = map[phpdoc.TagKind]role{
	phpdoc.TagParam: roleParam, phpdoc.TagParamOut: roleOut, phpdoc.TagReturn: roleReturn,
	phpdoc.TagThrows: roleTail, phpdoc.TagAssert: roleTail, phpdoc.TagAssertIfTrue: roleTail, phpdoc.TagAssertIfFalse: roleTail,
	phpdoc.TagSelfOut: roleTail, phpdoc.TagInternal: roleTail, phpdoc.TagFinal: roleTail,
	phpdoc.TagImmutable: roleTail, phpdoc.TagNoNamedArguments: roleTail, phpdoc.TagReadonly: roleTail, phpdoc.TagPure: roleTail,
}

var (
	availableParams = [...]string{argFrom, argTo}
	typeAwareParams = [...]string{argTypeMap, argDefault}
	versionParams   = [...]string{argVersion}
)

type reader struct {
	version     token.Version
	unversioned bool
	src         string
	tree        *ast.File
	names       *names.Table
	eval        consteval.Evaluator
	doc         phpdoc.Doc
	namespace   string
	uses        []string
	templates   []string
	out         []*decl
}

func readStubs(path, src string, version token.Version) ([]*decl, error) {
	r := &reader{version: version, unversioned: strings.HasPrefix(path, stormUnversioned), src: src}
	var syntax error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		if i := slices.IndexFunc(tree.Errors, func(e ast.Error) bool { return parser.BreaksSyntax(e) && !reservedName(src, e) }); i >= 0 {
			e := tree.Errors[i]
			syntax = fmt.Errorf(errSyntax, path, e.Start, e.Message)
			return
		}
		r.tree = tree
		r.names = names.Resolve(tree, src)
		r.eval = consteval.New(src, r.names, consteval.Symbolic(consteval.IndexRuleFor(version)))
		for s := range tree.Program().TopLevel() {
			r.stmt(s)
		}
	})
	if err != nil {
		return nil, parser.FileError(path, err)
	}
	return r.out, syntax
}

func reservedName(src string, e ast.Error) bool {
	var prev token.Kind
	for _, t := range lexer.Lex(src[:e.End], target) {
		switch {
		case t.Start == e.Start:
			return prev == token.Function && t.Kind != token.Identifier && t.Kind.IsSemiReserved()
		case !t.Kind.IsTrivia():
			prev = t.Kind
		}
	}
	return false
}

func (r *reader) text(n interface{ Span() ast.Span }) string { return n.Span().Text(r.src) }

func (r *reader) stmt(s ast.Stmt) {
	if ns := r.names.Namespace(s.Span().Start); ns != r.namespace {
		r.namespace, r.uses = ns, nil
	}
	if decl, ok := symbols.ClassDeclOf(ast.Narrow[ast.Node](s)); ok {
		if !decl.Name.IsNil() {
			r.class(decl)
		}
		return
	}
	switch s.Kind() {
	case ast.KindUse:
		if text := r.text(s); !strings.Contains(text, attributeNamespace) {
			r.uses = append(r.uses, text)
		}
	case ast.KindFunctionDecl:
		f := ast.Narrow[ast.FunctionDecl](s)
		if !r.available(f.Attrs(), f.Doc()) {
			return
		}
		r.templates = r.templates[:0]
		fn := r.callable(signature{name: f.Name(), doc: f.Doc(), attrs: f.Attrs(), byRef: f.ByRef(), params: f.Params(), returns: f.ReturnType(), body: f.Body()})
		r.add(r.declared(f.Name()), &decl{fn: &fn})
	case ast.KindConst:
		c := ast.Narrow[ast.Const](s)
		if !r.available(c.Attrs(), c.Doc()) {
			return
		}
		for _, item := range c.Items().All() {
			text := token.TextConst + space + r.text(item) + statementEnd
			r.add(r.declared(item.Name()), &decl{other: &member{kind: symbols.Constant, text: text, deprecated: r.deprecation(c.Attrs(), c.Doc())}})
		}
	case ast.KindExprStmt:
		r.define(ast.Narrow[ast.ExprStmt](s))
	}
}

func (r *reader) add(name string, d *decl) {
	d.namespace, d.uses, d.key = r.namespace, slices.Clone(r.uses), strings.ToLower(name)
	r.out = append(r.out, d)
}

func (r *reader) declared(id ast.Identifier) string {
	if res, ok := r.names.Lookup(id.ID()); ok {
		return res.Name
	}
	return r.text(id)
}

func (r *reader) define(s ast.ExprStmt) {
	call, ok := ast.As[ast.Call](s.Expr())
	if !ok || call.Args().Args().Len() < 2 {
		return
	}
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok || !strings.EqualFold(r.text(fetch.Name()), token.TextDefine) {
		return
	}
	name, ok := ast.StringValue(call.Args().Args().At(0).Value(), r.src)
	if !ok {
		return
	}
	doc, _ := r.tree.DocBefore(s.Span().Start)
	if !r.available(ast.Nodes[ast.AttributeGroup]{}, doc) {
		return
	}
	name = lexer.TrimLeadingSeparator(name)
	r.add(name, &decl{other: &member{
		kind: symbols.Constant, text: r.text(s), deprecated: r.deprecation(ast.Nodes[ast.AttributeGroup]{}, doc),
		defined: token.TextConst + space + name + assign + r.text(call.Args().Args().At(1).Value()) + statementEnd,
	}})
}

func (r *reader) class(d symbols.ClassDecl) {
	if token.IsReservedClassName(r.text(d.Name), target) {
		return
	}
	name := r.declared(d.Name)
	r.templates = r.templates[:0]
	c := &class{header: r.header(d), concrete: d.Kind == symbols.Class && !hasModifier(d.Modifiers, token.Abstract), parents: r.parents(d)}
	if !d.Parent.IsNil() {
		c.extends = r.className(d.Parent)
	}
	c.tags = r.tags(d.Doc, nil)
	classTemplates := len(r.templates)
	seen := map[string]bool{}
	for _, m := range d.Members.All() {
		r.templates = r.templates[:classTemplates]
		r.classMember(c, m, seen)
	}
	if !seen[token.TextCall] {
		c.tags = slices.DeleteFunc(c.tags, namesUnansweredMethod)
	}
	r.add(name, &decl{class: c})
}

func namesUnansweredMethod(t tag) bool {
	return t.kind == phpdoc.TagMethod && !strings.Contains(t.text, token.TextMagicPrefix)
}

func (r *reader) parents(d symbols.ClassDecl) []string {
	list := d.Implements
	if d.Kind == symbols.Interface {
		list = d.Extends
	}
	var out []string
	for _, n := range list.All() {
		out = append(out, r.className(n))
	}
	return out
}

func (r *reader) className(n ast.Name) string {
	return strings.ToLower(names.NameOf(r.names, n, r.src))
}

func (r *reader) header(d symbols.ClassDecl) string {
	var b strings.Builder
	for _, m := range d.Modifiers.All() {
		b.WriteString(r.text(m) + space)
	}
	b.WriteString(d.Kind.String() + space + r.text(d.Name))
	if !d.Backing.IsNil() {
		b.WriteString(typeSep + r.text(d.Backing))
	}
	if !d.Parent.IsNil() {
		b.WriteString(extendsClause + r.text(d.Parent))
	}
	r.nameList(&b, extendsClause, d.Extends)
	r.nameList(&b, implementsClause, d.Implements)
	return b.String()
}

func (r *reader) nameList(b *strings.Builder, clause string, ns ast.Nodes[ast.Name]) {
	for i, n := range ns.All() {
		if i == 0 {
			b.WriteString(clause)
		} else {
			b.WriteString(listSep)
		}
		b.WriteString(r.text(n))
	}
}

func (r *reader) classMember(c *class, m ast.Member, seen map[string]bool) {
	switch m.Kind() {
	case ast.KindMethod:
		method := ast.Narrow[ast.Method](m)
		key := strings.ToLower(r.text(method.Name()))
		if seen[key] || !r.available(method.Attrs(), method.Doc()) {
			return
		}
		seen[key] = true
		c.methods = append(c.methods, r.callable(signature{
			name: method.Name(), doc: method.Doc(), attrs: method.Attrs(), mods: method.Modifiers(),
			byRef: method.ByRef(), params: method.Params(), returns: method.ReturnType(), body: method.Body(),
			uncallable: c.concrete && hasModifier(method.Modifiers(), token.Abstract),
		}))
	case ast.KindProperty:
		p := ast.Narrow[ast.Property](m)
		if !r.available(p.Attrs(), p.Doc()) || !r.introduced(p.Doc()) {
			return
		}
		var b strings.Builder
		r.modifiers(&b, p.Modifiers())
		if typ := r.nativeType(p.Attrs(), p.Type()); typ != token.TextNone {
			b.WriteString(typ + space)
		}
		for i, item := range p.Items().All() {
			if i > 0 {
				b.WriteString(listSep)
			}
			b.WriteString(r.text(item))
		}
		b.WriteString(statementEnd)
		first := p.Items().At(0)
		c.members = append(c.members, member{kind: symbols.Property, name: ast.VariableName(r.src, first.Var()), text: b.String(), private: hasModifier(p.Modifiers(), token.Private), deprecated: r.deprecation(p.Attrs(), p.Doc()), tags: r.tags(p.Doc(), nil)})
	case ast.KindClassConst:
		k := ast.Narrow[ast.ClassConst](m)
		if !r.available(k.Attrs(), k.Doc()) || !r.introduced(k.Doc()) {
			return
		}
		var b strings.Builder
		r.modifiers(&b, k.Modifiers())
		b.WriteString(token.TextConst + space)
		if typ := r.nativeType(k.Attrs(), k.Type()); typ != token.TextNone {
			b.WriteString(typ + space)
		}
		head, private, deprecated, tags := b.String(), hasModifier(k.Modifiers(), token.Private), r.deprecation(k.Attrs(), k.Doc()), r.tags(k.Doc(), nil)
		for _, item := range k.Items().All() {
			c.members = append(c.members, member{kind: symbols.Constant, name: r.text(item.Name()), text: head + r.text(item) + statementEnd, private: private, deprecated: deprecated, tags: slices.Clone(tags)})
		}
	case ast.KindEnumCase:
		e := ast.Narrow[ast.EnumCase](m)
		text := token.TextCase + space + r.text(e.Name())
		if !e.Value().IsNil() {
			text += assign + r.text(e.Value())
		}
		c.members = append(c.members, member{kind: symbols.Case, name: r.text(e.Name()), text: text + statementEnd})
	case ast.KindTraitUse:
		c.members = append(c.members, member{text: r.text(m)})
	}
}

func hasModifier(ms ast.Nodes[ast.Modifier], kind token.Kind) bool {
	for _, m := range ms.All() {
		if m.Token() == kind {
			return true
		}
	}
	return false
}

func (r *reader) modifiers(b *strings.Builder, ms ast.Nodes[ast.Modifier]) {
	for _, m := range ms.All() {
		b.WriteString(r.text(m) + space)
	}
}

type signature struct {
	name       ast.Identifier
	doc        ast.Span
	attrs      ast.Nodes[ast.AttributeGroup]
	mods       ast.Nodes[ast.Modifier]
	byRef      bool
	params     ast.Nodes[ast.Param]
	returns    ast.Type
	body       ast.Block
	uncallable bool
}

func (r *reader) callable(sig signature) callable {
	var head strings.Builder
	for range r.attributes(sig.attrs, token.TextReturnTypeChange) {
		head.WriteString(willChange)
	}
	if sig.uncallable {
		head.WriteString(token.TextPrivate + space)
	} else {
		r.modifiers(&head, sig.mods)
	}
	head.WriteString(token.TextFunction + space)
	if sig.byRef {
		head.WriteString(ampersand)
	}
	head.WriteString(r.text(sig.name))
	c := callable{
		name: r.text(sig.name), head: head.String(), documented: sig.doc.End != sig.doc.Start,
		private: sig.uncallable || hasModifier(sig.mods, token.Private), introduced: r.introduced(sig.doc), deprecated: r.deprecation(sig.attrs, sig.doc),
	}
	for range r.attributes(sig.attrs, attributeTentative) {
		c.tentative = true
	}
	for _, p := range sig.params.All() {
		if r.available(p.Attrs(), p.Doc()) {
			c.params = append(c.params, r.param(p))
		}
	}
	if typ := r.nativeType(sig.attrs, sig.returns); typ != token.TextNone {
		c.tail = typeSep + typ
		c.native = typ
	}
	if sig.body.IsNil() && !sig.uncallable {
		c.tail += statementEnd
	} else {
		c.tail += emptyBody
	}
	c.tags = r.tags(sig.doc, c.params)
	return c
}

func (r *reader) param(p ast.Param) param {
	var b strings.Builder
	r.modifiers(&b, p.Modifiers())
	native := r.nativeType(p.Attrs(), p.Type())
	if native != token.TextNone {
		b.WriteString(native + space)
	}
	if p.ByRef() {
		b.WriteString(ampersand)
	}
	if p.Variadic() {
		b.WriteString(token.TextEllipsis)
	}
	b.WriteString(r.text(p.Var()))
	if !p.Default().IsNil() {
		b.WriteString(assign + r.text(p.Default()))
	}
	return param{name: ast.VariableName(r.src, p.Var()), native: native, text: b.String(), variadic: p.Variadic(), byRef: p.ByRef()}
}

func (r *reader) attributes(groups ast.Nodes[ast.AttributeGroup], name string) iter.Seq[ast.Attribute] {
	return func(yield func(ast.Attribute) bool) {
		for _, g := range groups.All() {
			for _, a := range g.Attrs().All() {
				if res, ok := r.names.Lookup(a.Name().ID()); ok && res.Name == name && !yield(a) {
					return
				}
			}
		}
	}
}

func (r *reader) args(a ast.Attribute, positional []string) map[string]consteval.Value {
	out := map[string]consteval.Value{}
	for i, arg := range a.Args().Args().All() {
		v := r.eval.Eval(arg.Value())
		switch {
		case !v.Known():
		case !arg.Name().IsNil():
			out[r.text(arg.Name())] = v
		case i < len(positional):
			out[positional[i]] = v
		}
	}
	return out
}

func (r *reader) available(groups ast.Nodes[ast.AttributeGroup], doc ast.Span) bool {
	if doc.End != doc.Start {
		r.doc.Parse(r.src, doc)
		if removed, ok := r.taggedVersion(phpdoc.TagRemoved); ok && removed <= r.version {
			return false
		}
	}
	for a := range r.attributes(groups, attributeAvailable) {
		args := r.args(a, availableParams[:])
		if from, ok := version(args[argFrom]); ok && from.after(r.version) {
			return false
		}
		if to, ok := version(args[argTo]); ok && to.before(r.version) {
			return false
		}
	}
	for a := range r.attributes(groups, attributeSince) {
		if since, ok := version(r.args(a, versionParams[:])[argVersion]); ok && since.after(r.version) {
			return false
		}
	}
	for a := range r.attributes(groups, attributeUntil) {
		if until, ok := version(r.args(a, versionParams[:])[argVersion]); ok && !until.after(r.version) {
			return false
		}
	}
	return true
}

func (r *reader) deprecation(groups ast.Nodes[ast.AttributeGroup], doc ast.Span) string {
	for _, name := range [...]string{attributeDeprecate, token.TextDeprecatedClass} {
		for a := range r.attributes(groups, name) {
			since, ok := version(r.args(a, nil)[token.TextSince])
			return deprecatedFrom(since, ok)
		}
	}
	if doc.End == doc.Start {
		return token.TextNone
	}
	r.doc.Parse(r.src, doc)
	for range r.doc.TagsOf(phpdoc.TagDeprecated) {
		since, ok := r.taggedVersion(phpdoc.TagDeprecated)
		return deprecatedFrom(stubVersion{at: since}, ok)
	}
	return token.TextNone
}

func deprecatedFrom(since stubVersion, stated bool) string {
	switch {
	case since.future:
		return token.TextNone
	case !stated:
		return deprecatedAlways
	}
	return fmt.Sprintf(deprecatedSince, since.at)
}

func (r *reader) introduced(doc ast.Span) bool {
	if r.unversioned || doc.End == doc.Start {
		return true
	}
	r.doc.Parse(r.src, doc)
	since, ok := r.taggedVersion(phpdoc.TagSince)
	return !ok || since <= r.version
}

func (r *reader) taggedVersion(kind phpdoc.TagKind) (token.Version, bool) {
	for t := range r.doc.TagsOf(kind) {
		for text := range strings.FieldsSeq(t.Description.Text(r.src)) {
			if v, err := token.ParseVersion(text); err == nil {
				return v, true
			}
			break
		}
	}
	return 0, false
}

func (r *reader) nativeType(groups ast.Nodes[ast.AttributeGroup], declared ast.Type) string {
	for a := range r.attributes(groups, attributeTypeAware) {
		args := r.args(a, typeAwareParams[:])
		best, found := token.TextNone, false
		var bestVersion token.Version
		for _, item := range args[argTypeMap].Items().All() {
			v, ok := version(item.Key)
			text, isText := item.Value.Text()
			if ok && isText && !v.after(r.version) && (!found || v.at >= bestVersion) {
				best, bestVersion, found = text, v.at, true
			}
		}
		if found {
			return best
		}
		text, _ := args[argDefault].Text()
		return text
	}
	if declared.IsNil() {
		return token.TextNone
	}
	return r.text(declared)
}

type stubVersion struct {
	at     token.Version
	future bool
}

func (s stubVersion) after(v token.Version) bool { return s.future || s.at > v }

func (s stubVersion) before(v token.Version) bool { return !s.future && s.at < v }

func version(v consteval.Value) (stubVersion, bool) {
	text, ok := v.Text()
	if !ok {
		return stubVersion{}, false
	}
	parsed, err := token.ParseVersion(text)
	if errors.Is(err, token.ErrFutureVersion) {
		return stubVersion{future: true}, true
	}
	return stubVersion{at: parsed}, err == nil
}
