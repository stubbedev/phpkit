package main

import (
	"cmp"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	publicMethod       = token.TextPublic + space + token.TextFunction + space
	publicStaticMethod = token.TextPublic + space + token.TextStatic + space + token.TextFunction + space
)

type base struct {
	functions map[string]codex.Member
	classes   map[string]codex.ClassLike
}

func newBase(files ...*codex.File) base {
	b := base{functions: map[string]codex.Member{}, classes: map[string]codex.ClassLike{}}
	for _, f := range files {
		for m := range f.Functions() {
			if key := strings.ToLower(m.Name()); b.functions[key].File() == nil {
				b.functions[key] = m
			}
		}
		for c := range f.Classes() {
			if key := strings.ToLower(c.Name()); b.classes[key].File() == nil {
				b.classes[key] = c
			}
		}
	}
	return b
}

func declaredMember(c codex.ClassLike, kind symbols.MemberKind, name string) (codex.Member, bool) {
	for m := range c.Members() {
		if m.Kind() == kind && m.Origin() == codex.Declared && strings.EqualFold(m.Name(), name) {
			return m, true
		}
	}
	return codex.Member{}, false
}

type overlayStats struct {
	functions, methods, properties, classDocs, missing int
}

func useful(tags []tag) bool {
	return slices.ContainsFunc(tags, func(t tag) bool { return !t.dropped && t.role != roleHead })
}

func (c *callable) useful() bool { return c.added || c.readsState || useful(c.tags) }

func live(tags []tag) bool {
	return slices.ContainsFunc(tags, func(t tag) bool { return !t.dropped })
}

func prune(decls []*decl, stats *overlayStats) []*decl {
	return slices.DeleteFunc(decls, func(d *decl) bool {
		if d.fn != nil {
			if !d.fn.useful() {
				return true
			}
			stats.functions++
			return false
		}
		c := d.class
		c.methods = slices.DeleteFunc(c.methods, func(m callable) bool { return !m.useful() })
		c.members = slices.DeleteFunc(c.members, func(m member) bool { return !m.added && !live(m.tags) })
		stats.methods += len(c.methods)
		stats.properties += len(c.members)
		if live(c.tags) {
			stats.classDocs++
		}
		return len(c.methods) == 0 && len(c.members) == 0 && !live(c.tags)
	})
}

type sources struct {
	fm     functionMap
	docs   php8Docs
	throws throwTags
	storm  stormMethods
	stubs  []*decl
	added  []*decl
	at     base
}

type overlays struct {
	base    base
	src     sources
	groups  stormMap
	ranker  narrower
	used    map[string]bool
	added   map[string]bool
	classes map[string]*decl
	decls   []*decl
	stats   overlayStats
	err     error
}

func buildOverlays(b base, g stormMap, src sources, n narrower) ([]*decl, overlayStats, error) {
	o := &overlays{base: b, src: src, groups: g, ranker: n, used: map[string]bool{}, added: map[string]bool{}, classes: map[string]*decl{}}
	added := make([]*decl, len(src.added))
	for i, d := range src.added {
		added[i] = o.documentMethods(d)
	}
	for _, d := range src.stubs {
		switch {
		case d.fn != nil:
			o.function(d.key, d.fn)
		case d.class != nil:
			o.class(d.key, d.class)
		}
	}
	for _, d := range added {
		o.addMembers(d)
	}
	keys := slices.Concat(slices.Collect(maps.Keys(src.fm)), slices.Collect(maps.Keys(src.docs)), slices.Collect(maps.Keys(src.throws)))
	slices.Sort(keys)
	keys = slices.Compact(keys)
	for _, key := range keys {
		if o.used[key] {
			continue
		}
		class, method, isMethod := strings.Cut(key, token.TextDoubleColon)
		if !isMethod {
			o.function(key, nil)
			continue
		}
		cl, ok := o.base.classes[class]
		if !ok {
			o.stats.missing++
			continue
		}
		o.method(cl, method, nil)
	}
	decls := slices.Collect(maps.Values(o.classes))
	decls = append(decls, o.decls...)
	slices.SortStableFunc(decls, func(a, b *decl) int {
		return cmp.Or(strings.Compare(a.group, b.group), strings.Compare(a.owner(), b.owner()))
	})
	return decls, o.stats, o.err
}

func (o *overlays) function(key string, stub *callable) {
	m, ok := o.base.functions[key]
	if !ok {
		o.stats.missing++
		return
	}
	c := o.callable(m, key, stub, token.TextNone)
	if full, ok := o.completed(c, key, o.src.at.functions[key]); ok {
		o.decls = append(o.decls, &decl{namespace: namespaceOf(m.Name()), key: key, group: path.Join(codex.AddedStubs, o.groups.function(key)), fn: &full})
	}
	if !c.overlaid() {
		return
	}
	name := m.Name()
	o.decls = append(o.decls, &decl{namespace: namespaceOf(name), key: key, group: o.groups.function(key), fn: &c})
}

func (o *overlays) class(key string, stub *class) {
	cl, ok := o.base.classes[key]
	if !ok {
		o.stats.missing++
		return
	}
	d := o.classDecl(cl)
	if len(d.class.tags) == 0 {
		d.class.tags = headTags(stub.tags)
	}
	for i := range stub.methods {
		o.method(cl, strings.ToLower(stub.methods[i].name), &stub.methods[i])
	}
	for _, m := range stub.members {
		if m.kind != symbols.Property || len(m.tags) == 0 {
			continue
		}
		if o.base.has(cl, symbols.Property, m.name) && !d.class.has(m.kind, m.name) {
			d.class.members = append(d.class.members, member{kind: symbols.Property, name: m.name, text: token.TextPublic + space + token.TextVariablePrefix + m.name + statementEnd, tags: m.tags})
		}
	}
}

func (c *class) has(kind symbols.MemberKind, name string) bool {
	return slices.ContainsFunc(c.members, func(m member) bool { return m.kind == kind && m.name == name })
}

func (b base) has(cl codex.ClassLike, kind symbols.MemberKind, name string) bool {
	if _, ok := declaredMember(cl, kind, name); ok {
		return true
	}
	if parent, ok := b.classes[strings.ToLower(cl.Parent())]; ok && b.has(parent, kind, name) {
		return true
	}
	for parent := range cl.Interfaces() {
		if from, ok := b.classes[strings.ToLower(parent)]; ok && b.has(from, kind, name) {
			return true
		}
	}
	return false
}

func (o *overlays) documentMethods(d *decl) *decl {
	if len(d.class.methods) == 0 {
		return d
	}
	var p printer
	p.file([]*decl{d})
	f, err := scanRendered(d.key, d.group, p.b.String())
	if err != nil {
		o.err = errors.Join(o.err, err)
		return d
	}
	documented, out := *d.class, *d
	documented.methods = nil
	for cl := range f.Classes() {
		for i := range d.class.methods {
			documented.methods = append(documented.methods, o.addedMethod(cl, &d.class.methods[i]))
		}
	}
	out.class = &documented
	return &out
}

func (o *overlays) addedMethod(cl codex.ClassLike, storm *callable) callable {
	class := strings.ToLower(cl.Name())
	key := methodKey(class, storm.name)
	o.added[key] = true
	m, _ := declaredMember(cl, symbols.Method, storm.name)
	var stub *callable
	if !storm.inherited {
		stub = o.src.stubMethod(class, storm.name)
	}
	c := o.callable(m, key, stub, cl.Name())
	for i := range c.params {
		c.params[i].text = storm.params[i].text
	}
	entry := o.src.fm[key]
	for i, at := range match(mappedParams(entry), c.params) {
		if at >= 0 && entry.params[i].optional && !c.params[at].variadic && !c.params[at].optional {
			c.params[at].text += assign + builtins.UnknownDefault
		}
	}
	if stub == nil {
		o.narrowSignature(cl.Name(), &c, storm.tags)
	}
	_, resolved := declaredMember(o.base.classes[class], symbols.Method, storm.name)
	for _, t := range storm.tags {
		if t.kind == phpdoc.TagThrows && resolved || t.typesSignature() && c.has(t.role, t.index) {
			continue
		}
		c.tags = append(c.tags, t)
	}
	c.head, c.tail, c.deprecated, c.added = storm.head, storm.tail, storm.deprecated, true
	return c
}

func (o *overlays) narrowSignature(owner string, c *callable, docs []tag) {
	for i := range c.tags {
		signed := &c.tags[i]
		if !signed.typesSignature() {
			continue
		}
		doc := tagText(docs, signed.role, signed.index)
		if doc == token.TextNone {
			continue
		}
		narrower, err := o.ranker.prefers(owner, signed.text, doc)
		o.err = errors.Join(o.err, err)
		if narrower {
			signed.text = doc
		}
	}
}

func (s sources) stubClass(key string) *class {
	i := slices.IndexFunc(s.stubs, func(d *decl) bool { return d.class != nil && d.key == key })
	if i < 0 {
		return nil
	}
	return s.stubs[i].class
}

func (s sources) stubMethod(class, method string) *callable {
	c := s.stubClass(class)
	if c == nil {
		return nil
	}
	i := slices.IndexFunc(c.methods, func(m callable) bool { return strings.EqualFold(m.name, method) })
	if i < 0 {
		return nil
	}
	return &c.methods[i]
}

func (o *overlays) addMembers(d *decl) {
	added := *d.class
	if documented, ok := o.classes[d.key]; ok {
		added.members = slices.DeleteFunc(slices.Clone(added.members), func(m member) bool {
			return documented.class.has(m.kind, m.name)
		})
	}
	group := path.Join(codex.AddedStubs, o.groups.class(d.key))
	add := func(key string, one class) {
		o.decls = append(o.decls, &decl{namespace: d.namespace, uses: d.uses, key: d.key + token.TextDoubleColon + key, group: group, class: &one})
	}
	for _, m := range added.members {
		add(m.kind.String()+space+m.name, class{header: added.header, members: []member{m}})
	}
	for _, m := range added.methods {
		add(symbols.Method.String()+space+strings.ToLower(m.name), class{header: added.header, tags: added.tags, methods: []callable{o.signed(d, m)}})
	}
}

func (o *overlays) signed(cl *decl, c callable) callable {
	entry := o.src.fm[methodKey(cl.key, c.name)]
	if entry.kind == overloadedEntry || o.src.stubMethod(cl.key, c.name) != nil {
		return c
	}
	c.tags = slices.Clone(c.tags)
	for i, at := range match(mappedParams(entry), c.params) {
		if at >= 0 {
			o.sign(&c, tag{kind: phpdoc.TagParam, role: roleParam, index: at, text: entry.params[i].typ, decisive: true}, cl.key, entry.changes(i))
		}
	}
	o.sign(&c, tag{kind: phpdoc.TagReturn, role: roleReturn, text: entry.returns}, cl.key, false)
	return c
}

func (o *overlays) sign(c *callable, t tag, owner string, changed bool) {
	text, fromFM := o.rank(owner, tagText(c.tags, t.role, t.index), t.text, changed)
	if !fromFM {
		return
	}
	t.name, t.text = t.kind.String(), text
	c.tags = append(slices.DeleteFunc(c.tags, func(have tag) bool { return have.role == t.role && have.index == t.index }), t)
}

func headTags(tags []tag) []tag {
	return slices.DeleteFunc(slices.Clone(tags), func(t tag) bool { return t.role != roleHead })
}

func bareHeader(cl codex.ClassLike) string {
	return cl.Kind().String() + space + lexer.LastSegment(cl.Name())
}

func (o *overlays) classDecl(cl codex.ClassLike) *decl {
	key := strings.ToLower(cl.Name())
	if d, ok := o.classes[key]; ok {
		return d
	}
	d := &decl{namespace: namespaceOf(cl.Name()), key: key, group: o.groups.class(key), class: &class{header: bareHeader(cl)}}
	o.classes[key] = d
	return d
}

func (o *overlays) method(cl codex.ClassLike, name string, stub *callable) {
	key := methodKey(strings.ToLower(cl.Name()), name)
	if o.added[key] {
		return
	}
	m, ok := declaredMember(cl, symbols.Method, name)
	if !ok {
		o.stats.missing++
		return
	}
	if stub == nil {
		stub = o.src.implemented(strings.ToLower(cl.Name()), name)
	}
	c := o.callable(m, key, stub, cl.Name())
	if cl.Kind() != symbols.Interface {
		if full, ok := o.completed(c, key, o.src.at.method(cl.Name(), name)); ok {
			o.addMembers(&decl{namespace: namespaceOf(cl.Name()), key: strings.ToLower(cl.Name()), class: &class{header: bareHeader(cl), methods: []callable{full}}})
		}
	}
	if !c.overlaid() {
		return
	}
	if cl.Kind() == symbols.Interface {
		c.tail = statementEnd
	}
	d := o.classDecl(cl)
	if slices.ContainsFunc(d.class.methods, func(have callable) bool { return strings.EqualFold(have.name, c.name) }) {
		return
	}
	d.class.methods = append(d.class.methods, c)
}

func (o *overlays) completed(c callable, key string, reflected codex.Member) (callable, bool) {
	entry := o.src.fm[key]
	if reflected.File() == nil || entry.kind == unsignedEntry {
		return callable{}, false
	}
	params := slices.Clone(c.params)
	if entry.kind == signedEntry {
		params = params[:min(len(params), len(entry.params))]
	}
	if len(params) <= reflected.NumParams() || slices.ContainsFunc(params, func(p param) bool { return p.variadic }) && variadic(reflected) {
		return callable{}, false
	}
	for i := range params {
		optional := params[i].optional
		if entry.kind == signedEntry {
			optional = entry.params[i].optional
		}
		if optional && !params[i].variadic {
			params[i].text += assign + builtins.UnknownDefault
		}
	}
	c.params, c.added = params, true
	c.tags = slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool { return (t.role == roleParam || t.role == roleOut) && t.index >= len(params) })
	return c, true
}

func variadic(m codex.Member) bool {
	for p := range m.Params() {
		if p.Flags()&symbols.Variadic != 0 {
			return true
		}
	}
	return false
}

func (o *overlays) callable(m codex.Member, key string, stub *callable, owner string) callable {
	head := publicMethod
	switch {
	case owner == token.TextNone:
		head = token.TextFunction + space
	case m.Flags()&symbols.Static != 0:
		head = publicStaticMethod
	}
	c := callable{name: m.Name(), head: head + lexer.LastSegment(m.Name()), tail: emptyBody, base: m}
	for p := range m.Params() {
		next := param{name: p.Name(), text: token.TextVariablePrefix + p.Name(), variadic: p.Flags()&symbols.Variadic != 0, byRef: p.Flags()&symbols.ByRef != 0, optional: p.Flags()&symbols.Optional != 0}
		if next.variadic {
			next.text = token.TextEllipsis + next.text
		}
		if next.byRef {
			next.text = ampersand + next.text
		}
		c.params = append(c.params, next)
	}
	if stub != nil {
		c.tags = stubTags(stub, c.params)
	}
	if !slices.ContainsFunc(c.tags, func(t tag) bool { return t.kind == phpdoc.TagThrows }) {
		c.tags = append(c.tags, o.src.throws[key]...)
	}
	entry := o.src.fm[key]
	o.used[key] = true
	c.returnsAsStated = !o.nativeDecides(m, key, owner, c.has(roleReturn, 0))
	c.tags = append(c.tags, purityTags(entry.purity, c.params)...)
	if entry.purity.writesThis {
		c.tags = append(c.tags, tag{role: roleTail, name: phpdoc.TagWritesThis.String()})
	}
	c.tags = append(c.tags, voidTags(entry, m, o.src.docs[key])...)
	c.readsState = entry.purity.readsStateOnly
	if entry.kind == overloadedEntry {
		o.overloadTags(&c, entry, owner)
		if entry.returns != token.TextNone && !c.has(roleReturn, 0) {
			c.tags = append(c.tags, tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: qualifyGlobal(entry.returns)})
		}
		return c
	}
	var doc []tag
	if d, ok := o.src.docs[key]; ok {
		doc = slices.DeleteFunc(stubTags(d, c.params), func(t tag) bool {
			return t.role != roleParam && (t.role != roleReturn || entry.kind == signedEntry && d.native == token.TextNone)
		})
	}
	baseParams := slices.Collect(m.Params())
	fmAt := make([]int, len(c.params))
	for i := range fmAt {
		fmAt[i] = -1
	}
	for i, at := range match(mappedParams(entry), c.params) {
		if at < 0 {
			continue
		}
		fmAt[at] = i
		if entry.params[i].readWrite {
			c.tags = slices.DeleteFunc(c.tags, func(t tag) bool { return t.role == roleOut && t.index == at })
		}
		if p := entry.params[i]; p.writeOnly && !c.has(roleOut, at) && baseParams[at].Out().IsNil() {
			c.tags = append(c.tags, tag{kind: phpdoc.TagParamOut, role: roleOut, index: at, name: phpdoc.TagParamOut.String(), text: phpdoc.KeywordImplicitMixed})
		}
	}
	for at, i := range fmAt {
		if c.has(roleParam, at) {
			continue
		}
		fmType, changed, writeOnly := token.TextNone, false, false
		if i >= 0 {
			fmType, changed, writeOnly = entry.params[i].typ, entry.changes(i), entry.params[i].writeOnly
		}
		text, fromFM := o.rank(owner, tagText(doc, roleParam, at), fmType, changed)
		if text != token.TextNone && (!fromFM || !writeOnly) {
			c.tags = append(c.tags, tag{kind: phpdoc.TagParam, role: roleParam, index: at, name: phpdoc.TagParam.String(), text: text})
		}
	}
	text, fromFM := o.rank(owner, tagText(doc, roleReturn, 0), entry.returns, false)
	if fromFM && benevolent(entry.returns) && !benevolent(tagText(c.tags, roleReturn, 0)) {
		c.tags = slices.DeleteFunc(c.tags, func(t tag) bool { return t.role == roleReturn })
	}
	if text != token.TextNone && !c.has(roleReturn, 0) {
		c.tags = append(c.tags, tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: text})
	}
	if docs := o.src.storm[key].returns; stub == nil && len(docs) > 0 && !o.added[key] {
		o.documentedReturn(owner, &c, docs)
	}
	return c
}

func (o *overlays) overloadTags(c *callable, entry mapEntry, owner string) {
	params := slices.Collect(c.base.Params())
	for at := range min(len(entry.params), len(params)) {
		documented := params[at].DocType()
		if documented.IsNil() || !params[at].Native().IsNil() || c.has(roleParam, at) {
			continue
		}
		text := documented.String()
		for _, other := range entry.params[at].overloads {
			other = qualifyGlobal(other)
			covers, err := o.ranker.prefers(owner, text, other)
			o.err = errors.Join(o.err, err)
			if !covers {
				text += phpdoc.TextUnion + other
			}
		}
		if text != documented.String() {
			c.tags = append(c.tags, tag{kind: phpdoc.TagParam, role: roleParam, index: at, name: phpdoc.TagParam.String(), text: text})
		}
	}
	if d := entry.decided; d != nil && len(params) > 0 && params[0].Native().IsNil() && c.base.Native().IsNil() && !c.has(roleReturn, 0) {
		text := token.TextLeftParen + token.TextVariablePrefix + params[0].Name() + phpdoc.TextIs + d.argument + phpdoc.TextThen + d.returns + phpdoc.TextElse + d.otherwise + token.TextRightParen
		c.tags = append(c.tags, tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: qualifyGlobal(text)})
	}
}

func (o *overlays) documentedReturn(owner string, c *callable, docs []tag) {
	if native := c.base.Native(); native.Kind() == types.KindUnion || o.ranker.dropsNull(native, o.ranker.arena.Never()) {
		return
	}
	at := slices.IndexFunc(c.tags, func(t tag) bool { return t.role == roleReturn })
	if at < 0 {
		c.tags = append(c.tags, docs[0])
		return
	}
	if signed := c.tags[at].text; strings.Contains(signed, phpdoc.TextUnion) || signed[0] == token.CharQuestion {
		return
	}
	o.narrowSignature(owner, c, docs)
}

func mappedParams(entry mapEntry) []param {
	out := make([]param, len(entry.params))
	for i, p := range entry.params {
		out[i] = param{name: p.name, variadic: p.variadic}
	}
	return out
}

func tagText(tags []tag, r role, index int) string {
	for _, t := range tags {
		if t.role == r && t.index == index {
			return t.text
		}
	}
	return token.TextNone
}

// nativeDecides tells whether PHPStan adds the members of the native return type
// a doc type leaves out. A type of its own stubs and a signature of the function
// map without one of php-8-stubs beside it are taken as they are, and what
// php-8-stubs declares is taken over a wider type of ours.
func (o *overlays) nativeDecides(m codex.Member, key, owner string, stubbed bool) bool {
	if m.Native().IsNil() || stubbed && owner != token.TextNone {
		return false
	}
	documented, ok := o.src.docs[key]
	if !ok || documented.native == token.TextNone {
		return o.src.fm[key].kind == unsignedEntry
	}
	declared, err := o.ranker.nativeType(cmp.Or(owner, m.Name()), owner, documented.native)
	o.err = errors.Join(o.err, err)
	return err == nil && o.ranker.checker.Contains(declared, m.Native())
}

func (o *overlays) rank(owner, doc, fm string, changed bool) (string, bool) {
	if fm == token.TextNone {
		return doc, false
	}
	fm = qualifyGlobal(fm)
	if doc == token.TextNone || changed || doc == fm {
		return fm, true
	}
	prefers, err := o.ranker.prefers(owner, doc, fm)
	o.err = errors.Join(o.err, err)
	if prefers {
		return fm, true
	}
	return doc, false
}

func stubTags(stub *callable, params []param) []tag {
	at := match(stub.params, params)
	var from, to []string
	for i, b := range at {
		if b >= 0 && stub.params[i].name != params[b].name {
			from, to = append(from, stub.params[i].name), append(to, params[b].name)
		}
	}
	var out []tag
	for _, t := range stub.tags {
		if t.role == roleParam || t.role == roleOut {
			if at[t.index] < 0 {
				continue
			}
			t.index = at[t.index]
		}
		t.text = renameVariables(t.text, from, to)
		out = append(out, t)
	}
	return out
}

func (c *callable) has(r role, index int) bool {
	return slices.ContainsFunc(c.tags, func(t tag) bool { return t.role == r && t.index == index })
}

func match(from, to []param) []int {
	out := make([]int, len(from))
	for i, p := range from {
		out[i] = i
		if len(from) == len(to) {
			continue
		}
		out[i] = slices.IndexFunc(to, func(t param) bool { return strings.EqualFold(t.name, p.name) })
		if out[i] < 0 && i < len(to) && !p.variadic && !to[i].variadic {
			out[i] = i
		}
	}
	return out
}

func namespaceOf(name string) string {
	if namespace, _, ok := strings.CutLast(name, token.TextNamespaceSeparator); ok {
		return namespace
	}
	return token.TextNone
}

func qualifyGlobal(typ string) string {
	return resolveNames(typ, func(name string, _ uint32) string { return token.TextNamespaceSeparator + name })
}

func resolveNames(typ string, resolve func(name string, at uint32) string) string {
	src, span, doc := parseType(typ)
	if len(doc.Errors) > 0 {
		return typ
	}
	return docText{src: src, doc: doc, resolve: resolve}.qualify(span)
}

func genericArgs(typ string) (string, []string) {
	_, _, doc := parseType(typ)
	if len(doc.Tags) == 0 {
		return token.TextNone, nil
	}
	var args []string
	for arg := range doc.Tags[0].Type.Elems() {
		args = append(args, arg.Text())
	}
	return doc.Tags[0].Type.Base().Text(), args
}

func parseType(typ string) (string, ast.Span, *phpdoc.Doc) {
	src := token.TextDocCommentStart + space + string(rune(token.CharAt)) + phpdoc.TagReturn.String() + space
	start := len(src)
	src += typ + space + token.TextBlockCommentEnd
	doc := &phpdoc.Doc{}
	doc.Parse(src, ast.Span{Start: 0, End: uint32(len(src))})
	return src, ast.Span{Start: uint32(start), End: uint32(start + len(typ))}, doc
}

type inputs struct {
	fms    *functionMaps
	docs   [target + 1]php8Docs
	throws [target + 1]throwTags
	storm  [target + 1]stormMethods
	stubs  []*decl
	added  [target + 1][]*decl
	at     [target + 1]base
}

func buildVersioned(b base, g stormMap, in inputs, n narrower, rep *report) (versionedStubs, error) {
	var built [target + 1][]*decl
	for back := range target - token.PHP74 + 1 {
		v := target - back
		into := &report{}
		if v == target {
			into = rep
		}
		decls, stats, err := buildOverlays(b, g, sources{fm: in.fms[v], docs: in.docs[v], throws: in.throws[v], storm: in.storm[v], stubs: in.stubs, added: in.added[v], at: in.at[v]}, n)
		if err != nil {
			return nil, err
		}
		files, err := validateAll(decls, into)
		if err != nil {
			return nil, err
		}
		for i, d := range decls {
			into.narrowed += n.filter(d, files[i], in.at[v])
		}
		built[v] = prune(decls, &stats)
		into.overlay = stats
	}
	out := splitByVersion(&built)
	rep.versioned = out.limited()
	return out, nil
}

func benevolent(t string) bool {
	return len(t) > len(phpdoc.KeywordBenevolent) && strings.EqualFold(t[:len(phpdoc.KeywordBenevolent)], phpdoc.KeywordBenevolent)
}

func purityTags(p purity, params []param) []tag {
	conditions := append(paramTags(phpdoc.TagPureUnlessCallableIsImpure, p.unlessCallable, params), paramTags(phpdoc.TagPureUnlessParameterPassed, p.unlessPassed, params)...)
	switch {
	case p.writesAll:
		return []tag{{role: roleTail, name: phpdoc.TagImpure.String()}}
	case p.pure():
		return []tag{{role: roleTail, name: phpdoc.TagPure.String()}}
	case p.effectFree || p.readsStateOnly:
		return conditions
	}
	written := slices.ContainsFunc(params, func(q param) bool { return !q.byRef && !q.optional && slices.Contains(p.writes, q.name) })
	if p.leavesTraces && !written {
		return append(conditions, tag{role: roleTail, name: phpdoc.TagWeaklyPure.String()})
	}
	held := slices.DeleteFunc(slices.Clone(params), func(q param) bool { return q.byRef || q.optional })
	return paramTags(phpdoc.TagPureUnlessParameterPassed, p.writes, held)
}

func voidTags(entry mapEntry, m codex.Member, stub *callable) []tag {
	declared, mapped := m.Type().Kind() == types.KindVoid, strings.EqualFold(entry.returns, token.TextVoid)
	switch {
	case entry.purity.writesNothing && (declared || mapped):
		return []tag{{role: roleTail, name: phpdoc.TagMutationFree.String()}}
	case !entry.purity.listed && mapped && !declared && (stub == nil || stub.native == token.TextNone) && !strings.EqualFold(m.Name(), token.TextConstructor):
		return []tag{{role: roleTail, name: phpdoc.TagImpure.String()}}
	}
	return nil
}

func paramTags(kind phpdoc.TagKind, names []string, params []param) []tag {
	var out []tag
	for _, name := range names {
		if slices.ContainsFunc(params, func(q param) bool { return q.name == name }) {
			out = append(out, tag{role: roleTail, name: kind.String(), text: token.TextVariablePrefix + name})
		}
	}
	return out
}
