package main

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type stubClass struct {
	generic bool
	docs    map[string]*callable
}

type methodThrows struct {
	base     base
	stubs    map[string]stubClass
	storm    stormMethods
	fm       functionMap
	resolved map[string][]tag
}

func stubClasses(stubs []*decl) map[string]stubClass {
	out := map[string]stubClass{}
	for _, d := range stubs {
		if d.class == nil {
			continue
		}
		c := stubClass{
			generic: slices.ContainsFunc(d.class.tags, func(t tag) bool { return t.kind == phpdoc.TagTemplate }),
			docs:    map[string]*callable{},
		}
		for i := range d.class.methods {
			if m := &d.class.methods[i]; m.documented {
				c.docs[strings.ToLower(m.name)] = m
			}
		}
		out[d.key] = c
	}
	return out
}

func resolveMethodThrows(b base, stubs map[string]stubClass, storm stormMethods, fm functionMap) throwTags {
	r := methodThrows{base: b, stubs: stubs, storm: storm, fm: fm, resolved: map[string][]tag{}}
	out := throwTags{}
	for key, cl := range b.classes {
		for m := range cl.Members(codex.Unnoted{}) {
			if m.Kind() != symbols.Method || m.Origin() != codex.Declared {
				continue
			}
			if throws := r.throws(key, cl, strings.ToLower(m.Name())); len(throws) > 0 {
				out[methodKey(key, m.Name())] = throws
			}
		}
	}
	return out
}

func (r *methodThrows) throws(key string, cl codex.ClassLike, method string) []tag {
	at := methodKey(key, method)
	if throws, ok := r.resolved[at]; ok {
		return throws
	}
	throws := r.resolve(key, cl, method)
	r.resolved[at] = throws
	return throws
}

func (r *methodThrows) resolve(key string, cl codex.ClassLike, method string) []tag {
	if doc, ok := r.stubDoc(key, method); ok {
		return throwsTags(doc.tags)
	}
	own := r.storm[methodKey(key, method)]
	if !own.documented || len(own.throws) > 0 {
		return own.throws
	}
	if parent := strings.ToLower(cl.Parent()); parent != token.TextNone && method != strings.ToLower(token.TextConstructor) {
		if from, decl, ok := r.declaring(parent, method); ok {
			if r.documented(from, method) && decl.Visibility() != symbols.Private {
				return r.throws(from, r.base.classes[from], method)
			}
		}
	}
	for name := range cl.Interfaces() {
		if from, _, ok := r.declaring(strings.ToLower(name), method); ok && r.documented(from, method) {
			return r.throws(from, r.base.classes[from], method)
		}
	}
	return nil
}

func (r *methodThrows) documented(key, method string) bool {
	_, stubbed := r.stubDoc(key, method)
	return stubbed || r.storm[methodKey(key, method)].documented
}

func (r *methodThrows) stubDoc(key, method string) (*callable, bool) {
	if r.fm[methodKey(key, method)].kind == overloadedEntry {
		return nil, false
	}
	if doc, ok := r.stubs[key].docs[method]; ok {
		return doc, true
	}
	_, known := r.stubs[key]
	for _, ancestor := range r.ancestors(key) {
		if _, _, ok := r.declaring(ancestor, method); !ok {
			continue
		}
		stub := r.stubs[ancestor]
		if doc, ok := stub.docs[method]; ok && (known || !stub.generic) {
			return doc, true
		}
	}
	return nil, false
}

func (r *methodThrows) declaring(key, method string) (string, codex.Member, bool) {
	cl, ok := r.base.classes[key]
	if !ok {
		return token.TextNone, codex.Member{}, false
	}
	if m, ok := declaredMember(cl, symbols.Method, method); ok {
		return key, m, true
	}
	if parent := cl.Parent(); parent != token.TextNone {
		if from, m, ok := r.declaring(strings.ToLower(parent), method); ok {
			return from, m, true
		}
	}
	for name := range cl.Interfaces() {
		if from, m, ok := r.declaring(strings.ToLower(name), method); ok {
			return from, m, true
		}
	}
	return token.TextNone, codex.Member{}, false
}

func (r *methodThrows) ancestors(key string) []string {
	var out []string
	r.collectAncestors(key, &out)
	return out
}

func (r *methodThrows) collectAncestors(key string, out *[]string) {
	add := func(name string) {
		name = strings.ToLower(name)
		if slices.Contains(*out, name) {
			return
		}
		*out = append(*out, name)
		r.collectAncestors(name, out)
	}
	for _, name := range r.interfaces(key) {
		add(name)
	}
	if cl, ok := r.base.classes[key]; ok && cl.Parent() != token.TextNone {
		add(cl.Parent())
	}
}

func (r *methodThrows) interfaces(key string) []string {
	cl, ok := r.base.classes[key]
	if !ok {
		return nil
	}
	immediate := slices.Collect(cl.Interfaces())
	out := slices.Clone(immediate)
	for parent := cl.Parent(); parent != token.TextNone; {
		p, ok := r.base.classes[strings.ToLower(parent)]
		if !ok {
			break
		}
		for name := range p.Interfaces() {
			out = append(out, name)
			out = append(out, r.interfaces(strings.ToLower(name))...)
		}
		parent = p.Parent()
	}
	for _, name := range immediate {
		out = append(out, r.interfaces(strings.ToLower(name))...)
	}
	return out
}
