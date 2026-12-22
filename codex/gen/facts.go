package main

import (
	"path"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

type versionSet uint32

func (s versionSet) has(v token.Version) bool { return s&(1<<v) != 0 }

func (s versionSet) runFrom(v token.Version) (codex.VersionRange, bool) {
	if !s.has(v) || v > token.PHP74 && s.has(v-1) {
		return codex.VersionRange{}, false
	}
	last := v
	for last < target && s.has(last+1) {
		last++
	}
	return codex.VersionRange{From: v, To: last}, true
}

func (d *decl) facts() []*decl {
	switch {
	case d.fn != nil && !d.fn.added:
		return partsOf(d, d.fn.parts(), func(part *callable) decl { return decl{fn: part} })
	case d.class != nil && !d.class.adds():
		return d.classFacts()
	}
	return []*decl{d}
}

func partsOf[T any](d *decl, parts []T, content func(*T) decl) []*decl {
	out := make([]*decl, len(parts))
	for i := range parts {
		part := content(&parts[i])
		part.namespace, part.uses, part.key, part.group = d.namespace, d.uses, d.key, d.group
		out[i] = &part
	}
	return out
}

func (c *class) adds() bool {
	return slices.ContainsFunc(c.methods, func(m callable) bool { return m.added }) || slices.ContainsFunc(c.members, func(m member) bool { return m.added })
}

func (d *decl) classFacts() []*decl {
	var parts []class
	if live(d.class.tags) {
		parts = append(parts, class{header: d.class.header, tags: d.class.tags})
	}
	templates := d.class.tagsOf(phpdoc.TagTemplate)
	for _, m := range d.class.members {
		parts = append(parts, class{header: d.class.header, tags: templates, members: []member{m}})
	}
	for i := range d.class.methods {
		for _, part := range d.class.methods[i].parts() {
			parts = append(parts, class{header: d.class.header, tags: templates, methods: []callable{part}})
		}
	}
	return partsOf(d, parts, func(part *class) decl { return decl{class: part} })
}

func (c *callable) parts() []callable {
	head := headTags(c.tags)
	var out []callable
	part := func(tags []tag, readsState bool) {
		one := *c
		one.tags, one.readsState = slices.Concat(head, tags), readsState
		out = append(out, one)
	}
	if c.readsState {
		part(nil, true)
	}
	rest := slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool { return t.dropped || t.role == roleHead })
	for len(rest) > 0 {
		first := rest[0]
		same := func(t tag) bool { return t.role == first.role && t.index == first.index && t.name == first.name }
		part(slices.DeleteFunc(slices.Clone(rest), func(t tag) bool { return !same(t) }), false)
		rest = slices.DeleteFunc(rest, same)
	}
	return out
}

func (c *callable) joins(prev *callable) bool {
	return !c.added && !prev.added && c.name == prev.name && slices.EqualFunc(c.params, prev.params, func(x, y param) bool { return x == y })
}

func (c *callable) join(next *callable) {
	c.readsState = c.readsState || next.readsState
	c.tags = joinTags(c.tags, next.tags)
}

func joinTags(tags, more []tag) []tag {
	return slices.Concat(tags, slices.DeleteFunc(slices.Clone(more), func(t tag) bool { return slices.Contains(tags, t) }))
}

func joinMethods(methods []callable) []callable {
	var out []callable
	for i := range methods {
		if last := len(out) - 1; last >= 0 && methods[i].joins(&out[last]) {
			out[last].join(&methods[i])
			continue
		}
		out = append(out, methods[i])
	}
	return out
}

type fact struct {
	group, text string
}

func (d *decl) fact() fact {
	var p printer
	p.file([]*decl{d})
	return fact{group: d.group, text: p.b.String()}
}

type versionedStubs map[codex.VersionRange][]*decl

func splitByVersion(built *[target + 1][]*decl) versionedStubs {
	present := map[fact]versionSet{}
	var facts [target + 1][]*decl
	var ids [target + 1][]fact
	for v := token.PHP74; v <= target; v++ {
		for _, d := range built[v] {
			for _, part := range d.facts() {
				id := part.fact()
				facts[v], ids[v] = append(facts[v], part), append(ids[v], id)
				present[id] |= 1 << v
			}
		}
	}
	out := versionedStubs{}
	for v := token.PHP74; v <= target; v++ {
		for i, part := range facts[v] {
			if run, ok := present[ids[v][i]].runFrom(v); ok {
				out[run] = append(out[run], part)
			}
		}
	}
	return out
}

func (s versionedStubs) files() map[string]string {
	out := map[string]string{}
	for run, decls := range s {
		for group, src := range render(decls) {
			out[path.Join(run.Dir(), group)] = src
		}
	}
	return out
}

func (s versionedStubs) limited() int {
	n := 0
	for run, decls := range s {
		if run != codex.EveryVersion {
			n += len(decls)
		}
	}
	return n
}
