package session

import (
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
)

// ask is a file whose analysis needed the bodies of another one, both by their
// place among the files of the session.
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

// reached takes out what rests on the bodies of a file, itself included.
func (a *asked) reached(of uint32) []uint32 {
	files, seen := []uint32{of}, map[uint32]struct{}{of: {}}
	for i := 0; i < len(files); i++ {
		of := files[i]
		for by := a.next(ask{of: of, by: of}); by != of; by = a.next(ask{of: of, by: by}) {
			if _, ok := seen[by]; !ok {
				seen[by] = struct{}{}
				files = append(files, by)
			}
		}
	}
	a.forget(seen)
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

// asks keeps which file needed the bodies of which other one. Analyzers run while
// the session is locked for reading.
func (s *Session) asks(by, of string) {
	from, asking := s.at[hostfs.Key(by)]
	to, held := s.at[hostfs.Key(of)]
	if asking && held {
		s.asked.add(ask{of: to, by: from})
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
	if !table.DeclaresAs(read.table) || !s.files[id].input.Scan.DeclaresAs(read.input.Scan) {
		return nil, false
	}
	for _, id := range s.asked.reached(id) {
		files = append(files, s.files[id].path)
	}
	slices.Sort(files)
	return files, true
}

// renewed applies a change and names the files to analyse again.
func (s *Session) renewed(path string, read scanned, apply func() update) update {
	if s.config.Asked == nil {
		return apply()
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
