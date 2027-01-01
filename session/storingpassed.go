package session

import (
	"cmp"
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/types"
)

type (
	// storedPassing is what the code of a file passes, with how many calls, defaults, set and required variables that is.
	storedPassing struct{ path, bare, calls, defaults, set, required uint32 }

	// storedCall is a renderingCall with how many variables it passes.
	storedCall struct {
		template, passed uint32
		scoped, open     uint32
		kind             naming.Kind
		_                [3]byte
	}

	// storedVariable has no type where that is 0.
	storedVariable struct{ name, typ, possibly uint32 }
)

// passedWork is what the code of files passes to templates, with the types of all.
type passedWork struct {
	files     []storedPassing
	calls     []storedCall
	variables []storedVariable
	named     []uint32
	types     *types.Arena
}

func (w *passedWork) variable(v analyzer.Variable, names *numbered[string]) storedVariable {
	one := storedVariable{name: names.number(v.Name), possibly: word(v.Possibly)}
	if !v.Type.IsNil() {
		one.typ = uint32(w.types.Import(v.Type).ID())
	}
	return one
}

// passedWork gives what is known of what the files of the session pass.
func (s *Session) passedWork(names *numbered[string]) passedWork {
	w := passedWork{types: types.NewArena()}
	for _, of := range slices.SortedFunc(maps.Keys(s.renders.passed), func(x, y passingOf) int {
		return cmp.Or(cmp.Compare(x.file, y.file), cmp.Compare(word(x.bare), word(y.bare)))
	}) {
		p, id := s.renders.passed[of], s.at[of.file]
		if _, held := s.at[of.file]; !held || !p.read.Load() {
			continue
		}
		w.files = append(w.files, storedPassing{
			names.number(s.files[id].path), word(of.bare), uint32(len(p.calls)), uint32(len(p.defaults)), uint32(len(p.set)), uint32(len(p.required)),
		})
		for _, c := range p.calls {
			w.calls = append(w.calls, storedCall{template: names.number(c.template.text), passed: uint32(len(c.passed)), scoped: word(c.scoped), open: word(c.open), kind: c.template.kind})
			for _, v := range c.passed {
				w.variables = append(w.variables, w.variable(v, names))
			}
		}
		for _, v := range p.defaults {
			w.variables = append(w.variables, w.variable(v, names))
		}
		w.named = append(append(w.named, names.numbers(p.set)...), names.numbers(p.required)...)
	}
	return w
}

func (w *passedWork) store(s *storing) {
	store(s, w.files)
	store(s, w.calls)
	store(s, w.variables)
	store(s, w.named)
	nodes, lists, text := w.types.Sections()
	store(s, []types.Packed{w.types.Packed()})
	store(s, nodes, lists)
	store(s, text)
}

// passed gives the session what was known of what its files pass.
func (r *reopening) passed(to *renders) {
	w := passedWork{files: restore[storedPassing](r.more), calls: restore[storedCall](r.more), variables: restore[storedVariable](r.more), named: restore[uint32](r.more), types: &types.Arena{}}
	sizes, words, text := restore[types.Packed](r.more), r.more.bytes(), r.more.bytes()
	if r.more.err != nil {
		return
	}
	w.types.Unpack(sizes[0], words, text)
	variables := func(n uint32) []analyzer.Variable {
		if n == 0 {
			return nil
		}
		all := make([]analyzer.Variable, n)
		for i, v := range cut(&w.variables, n) {
			all[i] = analyzer.Variable{Name: r.names[v.name], Possibly: v.possibly != 0}
			if v.typ != 0 {
				all[i].Type = w.types.Type(types.ID(v.typ))
			}
		}
		return all
	}
	for _, of := range w.files {
		p := &passing{calls: make([]renderingCall, of.calls)}
		for i, c := range cut(&w.calls, of.calls) {
			p.calls[i] = renderingCall{template: templateName{c.kind, r.names[c.template]}, scoped: c.scoped != 0, open: c.open != 0, passed: variables(c.passed)}
		}
		p.defaults = variables(of.defaults)
		p.set, p.required = r.texts(cut(&w.named, of.set)), r.texts(cut(&w.named, of.required))
		p.once.Do(func() { p.read.Store(true) })
		to.passed[passingsOf(r.names[of.path])[of.bare]] = p
	}
}
