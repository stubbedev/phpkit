package session

import (
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
)

// ask is a file whose analysis asked something of another one, both by their place among
// the files of the session.
type ask struct{ of, by uint32 }

// asked are the asks since each of the files was last to be analysed again. Those of
// one file are a ring: each gives the file that asked before it, and the file itself,
// asking for its own bodies, stands for its start and its end.
type asked struct {
	mu     sync.Mutex
	before map[ask]uint32
	looked int
}

func (a *asked) reset() { a.before = map[ask]uint32{} }

func (a *asked) add(k ask) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.before[k]; ok || k.of == k.by {
		return
	}
	start := ask{of: k.of, by: k.of}
	last, ok := a.before[start]
	if !ok {
		last = k.of
	}
	a.before[k], a.before[start] = last, k.by
}

// next follows the ring of a file. A file nobody asked for has none.
func (a *asked) next(k ask) uint32 {
	a.looked++
	if by, ok := a.before[k]; ok {
		return by
	}
	return k.of
}

// askedFor are the asks for each thing that a file can ask for.
type askedFor [analyzer.AskBodies + 1]asked

func (a *askedFor) reset() {
	for i := range a {
		a[i].reset()
	}
}

// reached takes out what rests on a file whose bodies changed, itself included. Those who
// asked what its bodies do are reached when they do something else. What the bodies of
// another file do does not change with that.
func (a *askedFor) reached(of uint32, doElse bool) []uint32 {
	files, seen := []uint32{of}, map[uint32]struct{}{of: {}}
	if doElse {
		files = a[analyzer.AskWhatBodiesDo].addAsking(files, of, seen)
	}
	for i := 0; i < len(files); i++ {
		files = a[analyzer.AskBodies].addAsking(files, files[i], seen)
	}
	for i := range a {
		a[i].forget(seen)
	}
	return files
}

// addAsking adds the files that asked the file something and are not seen yet.
func (a *asked) addAsking(files []uint32, of uint32, seen map[uint32]struct{}) []uint32 {
	for by := a.next(ask{of: of, by: of}); by != of; by = a.next(ask{of: of, by: by}) {
		if _, ok := seen[by]; !ok {
			seen[by] = struct{}{}
			files = append(files, by)
		}
	}
	return files
}

// forget lets go of what the files asked.
func (a *asked) forget(files map[uint32]struct{}) {
	for start := range a.before {
		if start.of != start.by {
			continue
		}
		kept := start
		for by := a.next(start); by != start.of; {
			k := ask{of: start.of, by: by}
			by = a.next(k)
			if _, ok := files[k.by]; ok {
				delete(a.before, k)
				continue
			}
			a.before[kept], kept = k.by, k
		}
		if kept == start {
			delete(a.before, start)
		} else {
			a.before[kept] = start.of
		}
	}
}

// asks keeps what each file asked of which other one. Analyzers run while the session is
// locked for reading.
func (s *Session) asks(by, of string, what analyzer.Ask) {
	from, asking := s.at[hostfs.Key(by)]
	to, held := s.at[hostfs.Key(of)]
	if asking && held {
		s.asked[what].add(ask{of: to, by: from})
	}
}

// reach gives the files that rest on the bodies of the file at path, or tells that
// what was read declares something else than before, which may reach any file.
func (s *Session) reach(path string, read scanned) (files []string, bodiesOnly bool) {
	id, held := s.at[hostfs.Key(path)]
	if !held || read.input.Tree == nil {
		return nil, false
	}
	table, _ := s.index.Table(path)
	before := s.files[id].input.Scan
	if !table.DeclaresAs(read.table) || !before.DeclaresAs(read.input.Scan) {
		return nil, false
	}
	doElse := !before.BodiesDoAs(read.input.Scan)
	if doElse && s.codebase.BodiesRead(path) {
		return nil, false
	}
	for _, id := range s.asked.reached(id, doElse) {
		files = append(files, s.files[id].path)
	}
	slices.Sort(files)
	return files, true
}

// renewed applies a change and names the files to analyse again.
func (s *Session) renewed(path string, read scanned, apply func() update) update {
	if s.config.Asked == nil {
		return s.renewedIncluders(path, read, apply)
	}
	files, bodiesOnly := s.reach(path, read)
	done := apply()
	if !bodiesOnly {
		s.asked.reset()
		files = s.sorted()
	}
	done.Files = files
	return done
}

// renewedIncluders applies a change and names the files that include the one at path, or
// that include one of those, where that does something else to their variables than before.
func (s *Session) renewedIncluders(path string, read scanned, apply func() update) update {
	before, held := s.index.Table(path)
	if held && read.table != nil && before.DeclaresAs(read.table) && s.codebase.IncludesAlike(path, read.input.Scan) {
		return apply()
	}
	var files []string
	if held {
		files = s.includers(path)
	}
	done := apply()
	if !held {
		files = s.includers(path)
	}
	done.Files = files
	return done
}

// includers gives the analysed files that include a file, themselves or by another one, sorted.
func (s *Session) includers(path string) []string {
	seen := map[string]struct{}{hostfs.Key(path): {}}
	var files []string
	for next := []string{path}; len(next) > 0; {
		path, next = next[len(next)-1], next[:len(next)-1]
		for _, by := range s.index.IncludedBy(path) {
			if _, ok := seen[hostfs.Key(by)]; ok {
				continue
			}
			seen[hostfs.Key(by)] = struct{}{}
			next = append(next, by)
			if s.analysed(by) {
				files = append(files, by)
			}
		}
	}
	slices.Sort(files)
	return files
}
