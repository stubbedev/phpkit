package main

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	publicMethod = token.TextPublic + space + token.TextFunction + space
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

func (c *callable) useful() bool { return c.readsState || useful(c.tags) }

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
	stubs  []*decl
	added  []*decl
}

type overlays struct {
	base    base
	src     sources
	groups  stormMap
	ranker  narrower
	used    map[string]bool
	classes map[string]*decl
	decls   []*decl
	stats   overlayStats
	err     error
}

func buildOverlays(b base, g stormMap, src sources, n narrower) ([]*decl, overlayStats, error) {
	o := &overlays{base: b, src: src, groups: g, ranker: n, used: map[string]bool{}, classes: map[string]*decl{}}
	for _, d := range src.stubs {
		switch {
		case d.fn != nil:
			o.function(d.key, d.fn)
		case d.class != nil:
			o.class(d.key, d.class)
		}
	}
	for _, d := range src.added {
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
	slices.SortFunc(decls, func(a, b *decl) int { return cmp.Or(strings.Compare(a.group, b.group), strings.Compare(a.key, b.key)) })
	return decls, o.stats, o.err
}

func (o *overlays) function(key string, stub *callable) {
	m, ok := o.base.functions[key]
	if !ok {
		o.stats.missing++
		return
	}
	c := o.callable(m, key, stub, token.TextNone)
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
		if o.base.has(cl, symbols.Property, m.name) {
			d.class.members = append(d.class.members, member{kind: symbols.Property, name: m.name, text: token.TextPublic + space + token.TextVariablePrefix + m.name + statementEnd, tags: m.tags})
		}
	}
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

func (o *overlays) addMembers(d *decl) {
	class := *d.class
	if documented, ok := o.classes[d.key]; ok {
		class.members = slices.DeleteFunc(slices.Clone(class.members), func(m member) bool {
			return slices.ContainsFunc(documented.class.members, func(have member) bool { return have.kind == m.kind && have.name == m.name })
		})
	}
	if len(class.members) > 0 {
		o.decls = append(o.decls, &decl{namespace: d.namespace, uses: d.uses, key: methodKey(d.key, token.TextNone), group: o.groups.class(d.key), class: &class})
	}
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
	m, ok := declaredMember(cl, symbols.Method, name)
	if !ok {
		o.stats.missing++
		return
	}
	key := methodKey(strings.ToLower(cl.Name()), name)
	c := o.callable(m, key, stub, cl.Name())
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

func (o *overlays) callable(m codex.Member, key string, stub *callable, owner string) callable {
	head := publicMethod
	if owner == token.TextNone {
		head = token.TextFunction + space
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
	c.tags = append(c.tags, purityTags(entry.purity, c.params)...)
	c.tags = append(c.tags, voidTags(entry, m, o.src.docs[key])...)
	c.readsState = entry.purity.readsStateOnly
	if entry.kind == overloadedEntry {
		return c
	}
	var doc []tag
	if d, ok := o.src.docs[key]; ok {
		doc = slices.DeleteFunc(stubTags(d, c.params), func(t tag) bool {
			return t.role != roleParam && (t.role != roleReturn || entry.kind == signedEntry && !d.nativeReturn)
		})
	}
	baseParams := slices.Collect(m.Params())
	fmParams := make([]param, len(entry.params))
	for i, p := range entry.params {
		fmParams[i] = param{name: p.name, variadic: p.variadic}
	}
	fmAt := make([]int, len(c.params))
	for i := range fmAt {
		fmAt[i] = -1
	}
	for i, at := range match(fmParams, c.params) {
		if at < 0 {
			continue
		}
		fmAt[at] = i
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
	if fromFM && benevolent(entry.returns) {
		c.tags = slices.DeleteFunc(c.tags, func(t tag) bool { return t.role == roleReturn })
	}
	if text != token.TextNone && !c.has(roleReturn, 0) {
		c.tags = append(c.tags, tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: text})
	}
	return c
}

func tagText(tags []tag, r role, index int) string {
	for _, t := range tags {
		if t.role == r && t.index == index {
			return t.text
		}
	}
	return token.TextNone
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
	src := token.TextDocCommentStart + space + string(rune(token.CharAt)) + phpdoc.TagReturn.String() + space
	start := len(src)
	src += typ + space + token.TextBlockCommentEnd
	var doc phpdoc.Doc
	doc.Parse(src, ast.Span{Start: 0, End: uint32(len(src))})
	if len(doc.Errors) > 0 {
		return typ
	}
	text := docText{src: src, doc: &doc, resolve: globalName}
	return text.qualify(ast.Span{Start: uint32(start), End: uint32(start + len(typ))})
}

func globalName(name string, _ uint32) string { return name }

type versioned struct {
	onwards [target + 1][]*decl
	only    [target + 1][]*decl
}

type inputs struct {
	fms    *functionMaps
	docs   [target + 1]php8Docs
	throws [target + 1]throwTags
	stubs  []*decl
	added  [target + 1][]*decl
}

func buildVersioned(b base, g stormMap, in inputs, n narrower, rep *report) (versioned, error) {
	var built [target + 1][]*decl
	var rendered [target + 1]map[identity]string
	for back := range target - token.PHP74 + 1 {
		v := target - back
		into := &report{}
		if v == target {
			into = rep
		}
		decls, stats, err := buildOverlays(b, g, sources{fm: in.fms[v], docs: in.docs[v], throws: in.throws[v], stubs: in.stubs, added: in.added[v]}, n)
		if err != nil {
			return versioned{}, err
		}
		files, err := validateAll(decls, into)
		if err != nil {
			return versioned{}, err
		}
		for i, d := range decls {
			into.narrowed += n.filter(d, files[i])
		}
		built[v] = prune(decls, &stats)
		into.overlay = stats
		rendered[v] = make(map[identity]string, len(built[v]))
		for _, d := range built[v] {
			var p printer
			p.file([]*decl{d})
			rendered[v][d.identity()] = p.b.String()
		}
	}
	var out versioned
	for _, d := range built[target] {
		from, _ := onwardsFrom(&rendered, d.identity())
		out.onwards[from] = append(out.onwards[from], d)
	}
	for v := token.PHP74; v <= target; v++ {
		for _, d := range built[v] {
			if from, ok := onwardsFrom(&rendered, d.identity()); !ok || from > v {
				out.only[v] = append(out.only[v], d)
			}
		}
		rep.versioned += len(out.only[v])
		if v > token.PHP74 {
			rep.versioned += len(out.onwards[v])
		}
	}
	return out, nil
}

func onwardsFrom(rendered *[target + 1]map[identity]string, id identity) (token.Version, bool) {
	text, ok := rendered[target][id]
	if !ok {
		return 0, false
	}
	from := target
	for from > token.PHP74 {
		if other, ok := rendered[from-1][id]; !ok || other != text {
			break
		}
		from--
	}
	return from, true
}

type identity struct{ group, key string }

func (d *decl) identity() identity { return identity{d.group, d.key} }

func benevolent(t string) bool {
	return len(t) > len(phpdoc.KeywordBenevolent) && strings.EqualFold(t[:len(phpdoc.KeywordBenevolent)], phpdoc.KeywordBenevolent)
}

func purityTags(p purity, params []param) []tag {
	switch {
	case p.writesAll:
		return []tag{{role: roleTail, name: phpdoc.TagImpure.String()}}
	case p.pure():
		return []tag{{role: roleTail, name: phpdoc.TagPure.String()}}
	case p.effectFree || p.readsStateOnly:
		return append(paramTags(phpdoc.TagPureUnlessCallableIsImpure, p.unlessCallable, params), paramTags(phpdoc.TagPureUnlessParameterPassed, p.unlessPassed, params)...)
	}
	held := slices.DeleteFunc(slices.Clone(params), func(q param) bool { return q.byRef || q.optional })
	return paramTags(phpdoc.TagPureUnlessParameterPassed, p.writes, held)
}

func voidTags(entry mapEntry, m codex.Member, stub *callable) []tag {
	declared, mapped := m.Type().Kind() == types.KindVoid, strings.EqualFold(entry.returns, token.TextVoid)
	switch {
	case entry.purity.writesNothing && (declared || mapped):
		return []tag{{role: roleTail, name: phpdoc.TagMutationFree.String()}}
	case !entry.purity.listed && mapped && !declared && (stub == nil || !stub.nativeReturn) && !strings.EqualFold(m.Name(), token.TextConstructor):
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
