package session

import (
	"maps"
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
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

// reach is a set of files, by their place, in the order they were found.
type reach struct {
	files []uint32
	seen  map[uint32]struct{}
}

func (r *reach) add(id uint32) {
	if _, ok := r.seen[id]; !ok {
		r.seen[id] = struct{}{}
		r.files = append(r.files, id)
	}
}

// restOn adds to the files those that rest on their bodies, and lets go of what all of them
// asked. What the bodies of another file do does not change with what these rest on.
func (a *askedFor) restOn(r *reach) {
	for at := 0; at < len(r.files); {
		of := r.files[at]
		at++
		a[analyzer.AskBodies].addAsking(r, of)
	}
	for i := range a {
		a[i].forget(r.seen)
	}
}

// addAsking adds the files that asked the file something.
func (a *asked) addAsking(r *reach, of uint32) {
	for by := a.next(ask{of: of, by: of}); by != of; by = a.next(ask{of: of, by: by}) {
		r.add(by)
	}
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

func (r scanned) version() codex.FileVersion {
	return codex.FileVersion{Table: r.table, Scan: r.input.Scan}
}

// renewed applies a change and names the files to analyse again: the one that changed, those
// that asked for what is another now, and those that rest on the bodies of any of these.
func (s *Session) renewed(path string, read scanned, apply func() update) update {
	if s.config.Asked == nil {
		return s.renewedIncluders(path, read, apply)
	}
	was, is := s.codebase.FileVersion(path), read.version()
	place, held := s.at[hostfs.Key(path)]
	doElse := was.Scan == nil || is.Scan == nil || !was.Scan.DeclaresAs(is.Scan) || !was.Scan.BodiesDoAs(is.Scan)
	unknown := !held && was.Table != nil || doElse && s.codebase.BodiesRead(path)
	var including []string
	if held && is.Table == nil {
		including = s.includers(path)
	}
	done := apply()
	if was.Table == nil {
		including = s.includers(path)
	}
	changed := s.codebase.Changed(path, was, is)
	if unknown || changed.Any() || changed.Concerns(s.extended) {
		done.Files = s.reachAll()
		return done
	}
	reached := reach{seen: map[uint32]struct{}{}}
	if held {
		reached.add(place)
		if doElse {
			s.asked[analyzer.AskWhatBodiesDo].addAsking(&reached, place)
		}
	}
	for _, by := range including {
		if id, analysed := s.at[hostfs.Key(by)]; analysed {
			reached.add(id)
		}
	}
	for _, id := range s.at {
		if s.files[id].path == path || changed.Concerns(s.files[id].input.Asks) {
			reached.add(id)
		}
	}
	s.asked.restOn(&reached)
	done.Files = s.asksAnew(reached.files)
	return done
}

// asksAnew lets go of what the files asked and of what their code gave, and names those of them
// that are still there, sorted.
func (s *Session) asksAnew(files []uint32) []string {
	paths := make([]string, 0, len(files))
	for _, id := range files {
		if f := &s.files[id]; f.input.Asks != nil {
			f.input.Asks.Forget()
			paths = append(paths, f.path)
		}
	}
	slices.Sort(paths)
	s.config.Inferences.Forget(func(path string) bool {
		_, named := slices.BinarySearch(paths, path)
		return named || !s.analysed(path)
	})
	return paths
}

func (s *Session) reachAll() []string {
	s.asked.reset()
	s.extended.Forget()
	return s.asksAnew(slices.Collect(maps.Values(s.at)))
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
