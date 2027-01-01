package session

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
)

// seen are the paths that plugins and the analysis asked something of the file system about, next to the sources of the
// project themselves. What was made of the answers is another once one of them changes. It is not where a file was only
// looked into and is of no interest.
type seen struct {
	lock sync.Mutex
	// paths are those of which more was asked than whether they are there, which is all that was asked of those looked up.
	paths, lookedUp map[string]struct{}
	// skimmed are the sums of what was made of those that somebody only looked into, also where another one read them, or 0
	// where that is nothing.
	skimmed map[string]uint64
	// found is what plugins found in files, each by its name.
	found map[findingsOf][]byte
}

// findingsOf is a file with the name of one that looked into it.
type findingsOf struct{ path, by string }

func (s *seen) find(path, by string, data []byte) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if s.found == nil {
		s.found = map[findingsOf][]byte{}
	}
	s.found[findingsOf{strings.Clone(path), by}] = data
}

// forget has nothing be known of what is found in files that are others now.
func (s *seen) forget(changed func(path string) bool) {
	s.lock.Lock()
	defer s.lock.Unlock()
	maps.DeleteFunc(s.found, func(of findingsOf, _ []byte) bool { return changed(of.path) })
}

// foundIn gives what was found in the files of which something was made, sorted. Nobody asks for it of the others.
func (s *seen) foundIn() (all []findingsOf, data [][]byte) {
	s.lock.Lock()
	defer s.lock.Unlock()
	for of := range s.found {
		if _, read := s.paths[of.path]; read || s.skimmed[of.path] != 0 {
			all = append(all, of)
		}
	}
	slices.SortFunc(all, func(a, b findingsOf) int { return cmp.Or(strings.Compare(a.path, b.path), strings.Compare(a.by, b.by)) })
	for _, of := range all {
		data = append(data, s.found[of])
	}
	return all, data
}

func (s *seen) note(path string, by hostfs.Access) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if by == hostfs.Skim {
		s.add(path, 0)
		return
	}
	of := &s.paths
	if by == hostfs.Look {
		of = &s.lookedUp
	}
	if _, known := (*of)[path]; known {
		return
	}
	if *of == nil {
		*of = map[string]struct{}{}
	}
	(*of)[strings.Clone(path)] = struct{}{}
}

// made takes the sum of what one of any number of plugins made of a file.
func (s *seen) made(path string, sum uint64) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.add(path, sum)
}

func (s *seen) add(path string, sum uint64) {
	if of, known := s.skimmed[path]; known {
		if sum != 0 {
			s.skimmed[path] = of + sum
		}
		return
	}
	if s.skimmed == nil {
		s.skimmed = map[string]uint64{}
	}
	s.skimmed[strings.Clone(path)] = sum
}

// sums gives those of the files of which something was made.
func (s *seen) sums() map[string]uint64 {
	s.lock.Lock()
	defer s.lock.Unlock()
	sums := map[string]uint64{}
	for path, sum := range s.skimmed {
		if sum != 0 {
			sums[path] = sum
		}
	}
	return sums
}

// restsOn tells whether something may be another with what is at a path now. If there is a file as before, that only goes for
// what asked for more than whether it is there.
func (s *seen) restsOn(path string, asBefore bool) bool {
	s.lock.Lock()
	defer s.lock.Unlock()
	_, known := s.paths[path]
	if !known && !asBefore {
		_, known = s.lookedUp[path]
	}
	return known
}

// passed gives the files in which nothing was of interest to anybody, sorted.
func (s *seen) passed() []string {
	s.lock.Lock()
	defer s.lock.Unlock()
	passed := make([]string, 0, len(s.skimmed))
	for path, sum := range s.skimmed {
		if _, read := s.paths[path]; !read && sum == 0 {
			passed = append(passed, path)
		}
	}
	slices.Sort(passed)
	return passed
}

// sorted gives the paths, and those that were looked up, sorted.
func (s *seen) sorted() (paths, lookedUp []string) {
	s.lock.Lock()
	defer s.lock.Unlock()
	return slices.Sorted(maps.Keys(s.paths)), slices.Sorted(maps.Keys(s.lookedUp))
}
