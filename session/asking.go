package session

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	// fewWritten is for how many searches a file is read for the names of each in turn, which is faster than to look up
	// each name in it.
	fewWritten = 4
	// shortName is how long most names are, so that they are looked up without being copied to the heap.
	shortName = 64
)

// referenceIndex has what some searches look for, so that all of them look through a file at once. Searches are told by their
// places among them.
type referenceIndex struct {
	searches []*referenceSearch
	// everywhere tells of the searches that look into all files.
	everywhere []bool
	names      [symbolKinds]nameIndex
	members    map[Location][]int
	// declares are the members by the files that declare them.
	declares map[string][]memberAsked
	// parameters and related have the searches by the names of the parameters.
	parameters, related map[Location]map[string][]int
	variablesAsked      []variableAsked
}

// nameIndex has searches by the names of the symbols that they look for, in lower case where PHP does not tell that apart.
type nameIndex struct {
	by      map[string][]int
	longest int
}

type memberAsked struct {
	at       ast.Span
	searches []int
}

type variableAsked struct {
	search int
	of     Symbol
	global bool
}

func indexed(in Search, searches []*referenceSearch) *referenceIndex {
	x := &referenceIndex{
		searches: searches, everywhere: make([]bool, len(searches)), members: map[Location][]int{}, declares: map[string][]memberAsked{},
		parameters: map[Location]map[string][]int{}, related: map[Location]map[string][]int{},
	}
	for i, search := range searches {
		x.everywhere[i] = search.looksEverywhere(in)
		for _, of := range search.of {
			if of.Kind == SymbolVariable {
				x.variablesAsked = append(x.variablesAsked, variableAsked{i, of, search.globals[of]})
			} else {
				x.names[of.Kind].add(of, i)
			}
		}
		for at := range search.members {
			x.members[at] = append(x.members[at], i)
		}
		addNamed(x.parameters, search.parameters, i)
		addNamed(x.related, search.related, i)
	}
	for at, by := range x.members {
		x.declares[at.Path] = append(x.declares[at.Path], memberAsked{at.Span, by})
	}
	return x
}

func (x *nameIndex) add(of Symbol, search int) {
	name := of.Name
	if !of.Kind.exact() {
		name = token.ToLowerASCII(name)
	}
	if x.by == nil {
		x.by = map[string][]int{}
	}
	x.by[name] = append(x.by[name], search)
	x.longest = max(x.longest, len(name))
}

func addNamed(to map[Location]map[string][]int, from map[Location][]string, search int) {
	for at, names := range from {
		if to[at] == nil {
			to[at] = map[string][]int{}
		}
		for _, name := range names {
			to[at][name] = append(to[at][name], search)
		}
	}
}

// has tells whether any search looks for something of a kind by its name.
func (x *referenceIndex) has(kind SymbolKind) bool { return x.names[kind].longest > 0 }

// named gives the searches that look for something of a name.
func (x *referenceIndex) named(kind SymbolKind, name string) []int {
	of := &x.names[kind]
	if len(name) > of.longest {
		return nil
	}
	if kind.exact() {
		return of.by[name]
	}
	var lowered [shortName]byte
	return of.by[string(token.AppendLowerASCII(lowered[:0], name))]
}

// lookedInto is a file with those of the searches that look into it and not everywhere, in their order.
type lookedInto struct {
	path string
	by   []int
}

func (l lookedInto) looksIn(search int) bool {
	_, looks := slices.BinarySearch(l.by, search)
	return looks
}

// lookInto gives the files that any of the searches looks into, sorted.
func (s *Session) lookInto(index *referenceIndex) []lookedInto {
	var asked []int
	only := map[string][]int{}
	for i, search := range index.searches {
		if path, ok := search.onlyIn(); ok {
			only[path] = append(only[path], i)
		} else {
			asked = append(asked, i)
		}
	}
	var into []lookedInto
	if len(asked) > 0 {
		into = s.naming(index, asked)
	}
	for _, path := range slices.Sorted(maps.Keys(only)) {
		at, found := slices.BinarySearchFunc(into, path, func(one lookedInto, path string) int { return strings.Compare(one.path, path) })
		if !found {
			into = slices.Insert(into, at, lookedInto{path: path})
		}
		into[at].by = append(into[at].by, only[path]...)
		slices.Sort(into[at].by)
	}
	return into
}

// namesWritten has what files have to write for each of some searches.
type namesWritten struct {
	searches []int
	written  []nameWritten
	// by has the places of those that a name may be for, in lower case, and unlike those with names that are no label.
	by     map[string][]int
	unlike []int
	// quoted are the places of those for which a string may write the name with escapes.
	quoted []int
}

func (w *namesWritten) add(search int, written nameWritten, languages []analyzer.TemplateExtension) {
	place := len(w.searches)
	w.searches, w.written = append(w.searches, search), append(w.written, written)
	if written.quoted {
		w.quoted = append(w.quoted, place)
	}
	note := func(name string) {
		if !lexer.IsLabel(name) {
			w.unlike = append(w.unlike, place)
			return
		}
		name = token.ToLowerASCII(name)
		w.by[name] = append(w.by[name], place)
	}
	for _, name := range written.exact {
		note(name)
	}
	for _, name := range written.folded {
		note(name)
	}
	for _, language := range languages {
		for _, reading := range language.Readings() {
			for _, name := range written.shortened {
				if short, ok := reading.Short(name); ok {
					note(short)
				}
			}
		}
	}
}

// in gives the searches that look into a file, in their order.
func (w *namesWritten) in(src string, language analyzer.TemplateExtension) (by []int) {
	tells := func(place int) bool {
		if language != nil {
			return w.written[place].inTemplate(src, language)
		}
		return w.written[place].in(src)
	}
	if len(w.searches) <= fewWritten {
		for place, search := range w.searches {
			if tells(place) {
				by = append(by, search)
			}
		}
		return by
	}
	for _, place := range w.near(src) {
		if tells(place) {
			by = append(by, w.searches[place])
		}
	}
	return by
}

// near gives the places of all searches that may look into a file, by the names in it in any case.
func (w *namesWritten) near(src string) []int {
	near := slices.Clone(w.unlike)
	if len(w.quoted) > 0 && lexer.EscapesNumbers(src) {
		near = append(near, w.quoted...)
	}
	var lowered [shortName]byte
	for name := range lexer.Labels(src) {
		near = append(near, w.by[string(token.AppendLowerASCII(lowered[:0], name))]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}
