package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	imageName       = "phpkit-test"
	reflectScript   = "../builtins/gen/reflect.php"
	reflectedGroup  = "reflected"
	unreservePrefix = "ps_unreserve_prefix_"
	containerRun    = "docker run --rm --interactive --network none --ulimit core=1 " + imageName + " php -d memory_limit=1G --"
	unknownDefault  = assign + token.TextNamespaceSeparator + builtins.UnknownDefault
	errImage        = "reflecting the builtins of the test image, which just image builds: %w"
)

// reflected are the declarations of the PHP in the test image by key.
type reflected struct {
	functions, classes, constants map[string]*decl
	order                         []*decl
	// dated are the members the stubs know, and with them the versions that
	// have them.
	dated map[memberKey]bool
}

func datedMembers(decls []*decl) map[memberKey]bool {
	out := map[memberKey]bool{}
	for _, d := range decls {
		if d.class != nil {
			for key := range d.memberKeys() {
				out[key] = true
			}
		}
	}
	return out
}

// reflectImage reads the signatures of every extension from PHP itself.
func reflectImage() (reflected, error) {
	script, err := os.ReadFile(reflectScript)
	if err != nil {
		return reflected{}, err
	}
	command := strings.Fields(containerRun)
	src, err := genfile.Output(script, command[0], command[1:]...)
	if err != nil {
		return reflected{}, fmt.Errorf(errImage, err)
	}
	decls, err := readStubs(reflectScript, string(src), target)
	if err != nil {
		return reflected{}, err
	}
	return newReflected(decls), nil
}

func newReflected(decls []*decl) reflected {
	r := reflected{functions: map[string]*decl{}, classes: map[string]*decl{}, constants: map[string]*decl{}}
	for _, d := range decls {
		switch {
		case d.fn != nil:
			r.functions[d.key] = d
		case d.class != nil:
			r.classes[d.key] = d
		default:
			r.constants[d.key] = d
			continue
		}
		r.order = append(r.order, d)
	}
	return r
}

// correct gives the declarations of the stubs the signatures PHP has and adds
// the ones the stubs lack.
func (r reflected) correct(decls []*decl, present presence) []*decl {
	seen := newPresence()
	out := slices.DeleteFunc(decls, func(d *decl) bool { return strings.HasPrefix(d.key, unreservePrefix) })
	for _, d := range out {
		seen.of(d)[d.key] = true
		switch {
		case d.fn != nil:
			if actual, ok := r.functions[d.key]; ok {
				d.fn.correct(actual.fn)
			}
		case d.class != nil:
			if actual, ok := r.classes[d.key]; ok {
				r.correctInherited(d, actual)
				d.correct(actual, r.dated)
			}
		default:
			if actual, ok := r.constants[d.key]; ok {
				d.other.correct(actual.other)
			}
		}
	}
	for _, d := range r.order {
		if !present.of(d)[d.key] && !seen.of(d)[d.key] {
			lacking := *d
			lacking.group = reflectedGroup
			out = append(out, &lacking)
		}
	}
	return out
}

// correctInherited gives the methods the stubs declare on a class that only
// inherits them the signatures of the ancestor.
func (r reflected) correctInherited(d, actual *decl) {
	for i := range d.class.methods {
		m := &d.class.methods[i]
		if actual.class.declares(m.name) {
			continue
		}
		if from := r.inherited(actual, m.name); from != nil {
			m.correct(from)
		}
	}
}

func (r reflected) inherited(d *decl, method string) *callable {
	for {
		parent, ok := r.classes[d.class.extends]
		if !ok {
			return nil
		}
		if at := slices.IndexFunc(parent.class.methods, func(m callable) bool { return strings.EqualFold(m.name, method) }); at >= 0 {
			return &parent.class.methods[at]
		}
		d = parent
	}
}

func (d *decl) correct(actual *decl, dated map[memberKey]bool) {
	c := d.class
	for _, m := range actual.class.methods {
		i := slices.IndexFunc(c.methods, func(known callable) bool { return strings.EqualFold(known.name, m.name) })
		if i < 0 {
			if !dated[actual.methodKey(&m)] {
				c.methods = append(c.methods, m)
				c.tags = slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool { return t.declares(m.name) })
			}
			continue
		}
		c.methods[i].correct(&m)
	}
	for _, m := range actual.class.members {
		i := slices.IndexFunc(c.members, func(known member) bool { return known.kind == m.kind && known.name == m.name })
		switch {
		case i >= 0:
			c.members[i].correct(&m)
		case !dated[actual.memberKey(&m)]:
			c.members = append(c.members, m)
		}
	}
}

func (m *member) correct(actual *member) { m.deprecated = cmp.Or(m.deprecated, actual.deprecated) }

// declares tells whether an @method tag declares the method.
func (t tag) declares(method string) bool {
	before, _, called := strings.Cut(t.text, token.TextLeftParen)
	fields := strings.Fields(before)
	return t.kind == phpdoc.TagMethod && called && len(fields) > 0 && strings.EqualFold(fields[len(fields)-1], method)
}

// correct takes over the signature PHP has. A native type only the stubs state
// is documentation.
func (c *callable) correct(actual *callable) {
	params := slices.Clone(actual.params)
	tags := c.tags[:0:0]
	for _, t := range c.tags {
		if t.role == roleParam || t.role == roleOut {
			if t.index = c.moved(t.index, params); t.index >= len(params) {
				continue
			}
		}
		tags = append(tags, t)
	}
	for i, p := range c.params {
		at := c.moved(i, params)
		if at >= len(params) {
			continue
		}
		now := &params[at]
		if _, value, given := strings.Cut(p.text, assign); given && strings.HasSuffix(now.text, unknownDefault) && (now.byRef || !strings.EqualFold(value, token.TextNull)) {
			now.text = strings.TrimSuffix(now.text, unknownDefault) + assign + value
		}
		switch {
		case p.native == token.TextNone || now.native != token.TextNone:
		case !tagged(tags, roleParam, at):
			tags = append(tags, tag{kind: phpdoc.TagParam, role: roleParam, index: at, name: phpdoc.TagParam.String(), text: p.native})
		case statesNull(p.native):
			admitNull(tags, at)
		}
	}
	if c.native != token.TextNone && actual.native == token.TextNone && !tagged(tags, roleReturn, 0) {
		tags = append(tags, tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: c.native})
	}
	c.head, c.params, c.tags, c.tail, c.native, c.private = actual.head, params, tags, actual.tail, actual.native, actual.private
	c.deprecated = cmp.Or(c.deprecated, actual.deprecated)
}

// moved gives the position PHP has the parameter at: that of its name, or the
// same one when PHP names it otherwise.
func (c *callable) moved(from int, params []param) int {
	at := slices.IndexFunc(params, func(p param) bool { return p.name == c.params[from].name })
	switch {
	case at >= 0:
		return at
	case from < len(params) && slices.ContainsFunc(c.params, func(p param) bool { return p.name == params[from].name }):
		return len(params)
	}
	return from
}

func statesNull(text string) bool {
	return text[0] == token.CharQuestion || slices.Contains(strings.Split(text, phpdoc.TextUnion), token.TextNull)
}

func admitNull(tags []tag, index int) {
	for i := range tags {
		if t := &tags[i]; t.role == roleParam && t.index == index && !statesNull(t.text) {
			t.text = token.TextNull + phpdoc.TextUnion + t.text
		}
	}
}

func tagged(tags []tag, r role, index int) bool {
	return slices.ContainsFunc(tags, func(t tag) bool { return t.role == r && t.index == index })
}
