package session

import (
	"cmp"
	"iter"
	"maps"
	"path/filepath"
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
	// matched are those of names that were asked for by a pattern, as hostfs.Matches takes them.
	matched map[string]struct{}
	// skimmed are those that somebody only looked into, also where another one read them.
	skimmed hostfs.ByPath[skimmed]
	// plugins are the names of those that tell what they find in a file, and have a bit in skimmed by their place.
	plugins []string
	// found is what plugins found in files, each by its name.
	found map[findingsOf][]byte
	// others are the keys of the files that changed since.
	others map[string]struct{}
}

// skimmed has the sum of what was made of a file, or 0 where that is nothing, and who tells what there is to find in it.
type skimmed struct {
	sum uint64
	by  uint64
	// holds tells that one of them found something, whether anything is made of it or not.
	holds bool
}

func (s skimmed) nothing() bool { return s.sum == 0 && !s.holds }

// findingsOf is a file with the name of one that looked into it.
type findingsOf struct{ path, by string }

// find takes what a plugin found in a file, or nil for nothing.
func (s *seen) find(path, by string, data []byte) {
	s.lock.Lock()
	defer s.lock.Unlock()
	at := slices.Index(s.plugins, by)
	if at < 0 {
		at, s.plugins = len(s.plugins), append(s.plugins, by)
	}
	of, _ := s.skimmed.Of(path)
	of.by |= 1 << at
	if data == nil {
		return
	}
	of.holds = true
	if s.found == nil {
		s.found = map[findingsOf][]byte{}
	}
	s.found[findingsOf{strings.Clone(path), by}] = data
}

// forget has nothing be known of what is found in files that are others now, by their keys.
func (s *seen) forget(keys iter.Seq[string]) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if s.others == nil {
		s.others = map[string]struct{}{}
	}
	for key := range keys {
		s.others[key] = struct{}{}
	}
}

// foundIn gives what was found in the files, sorted, with nil for who found nothing. That is left out of files of which nothing was
// made, which are known to have passed. Key gives that of a path.
func (s *seen) foundIn(key func(path string) string) (all []findingsOf, data [][]byte) {
	s.lock.Lock()
	defer s.lock.Unlock()
	for path, of := range s.skimmed.All() {
		if of.by == 0 {
			continue
		}
		if _, other := s.others[key(path)]; other {
			continue
		}
		if _, read := s.paths[path]; !read && of.nothing() {
			continue
		}
		for at, by := range s.plugins {
			if of.by&(1<<at) == 0 {
				continue
			}
			all = append(all, findingsOf{path, by})
		}
	}
	slices.SortFunc(all, func(a, b findingsOf) int { return cmp.Or(strings.Compare(a.path, b.path), strings.Compare(a.by, b.by)) })
	for _, of := range all {
		data = append(data, s.found[of])
	}
	return all, data
}

// kept gives what is known of the files but for some others.
func (s *seen) kept(key func(path string) string, others map[string]struct{}) kept {
	passed, known := s.passed(key), kept{passed: map[string]struct{}{}, found: map[findingsOf][]byte{}}
	for _, path := range passed {
		if _, other := others[path]; !other {
			known.passed[path] = struct{}{}
		}
	}
	of, data := s.foundIn(key)
	for i, one := range of {
		if _, other := others[one.path]; !other {
			known.found[one] = data[i]
		}
	}
	return known
}

func (s *seen) note(path string, by hostfs.Access) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if by == hostfs.Skim {
		s.skimmed.Of(path)
		return
	}
	of := &s.paths
	switch by {
	case hostfs.Look:
		of = &s.lookedUp
	case hostfs.Match:
		of = &s.matched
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
	of, _ := s.skimmed.Of(path)
	of.sum += sum
}

// sums gives those of the files of which something was made.
func (s *seen) sums() map[string]uint64 {
	s.lock.Lock()
	defer s.lock.Unlock()
	sums := map[string]uint64{}
	for path, of := range s.skimmed.All() {
		if of.sum != 0 {
			sums[path] = of.sum
		}
	}
	return sums
}

// restsOn tells whether something may be another with what is at a path now. If that is as before but for
// its content, or for the names in it, this only goes for what asked for more than whether it is there.
func (s *seen) restsOn(path string, asBefore bool) bool {
	s.lock.Lock()
	defer s.lock.Unlock()
	_, known := s.paths[path]
	if !known && !asBefore {
		_, known = s.lookedUp[path]
	}
	if !known {
		_, known = s.matched[path]
	}
	return known
}

// restsOnNameOf tells whether something may be another where a path came or went, by the names in its directory.
func (s *seen) restsOnNameOf(path string) bool {
	if s.restsOn(filepath.Dir(path), false) {
		return true
	}
	s.lock.Lock()
	defer s.lock.Unlock()
	for asked := range s.matched {
		if hostfs.Matches(asked, path) {
			return true
		}
	}
	return false
}

// passed gives the files in which nothing was of interest to anybody, sorted. Key gives that of a path.
func (s *seen) passed(key func(path string) string) []string {
	s.lock.Lock()
	defer s.lock.Unlock()
	passed := make([]string, 0, s.skimmed.Len())
	for path, of := range s.skimmed.All() {
		if !of.nothing() {
			continue
		}
		if _, read := s.paths[path]; read {
			continue
		}
		if _, other := s.others[key(path)]; !other {
			passed = append(passed, path)
		}
	}
	slices.Sort(passed)
	return passed
}

// sorted gives the paths, those that were looked up, and those of names that were asked for by a pattern, sorted.
func (s *seen) sorted() (paths, lookedUp, matched []string) {
	s.lock.Lock()
	defer s.lock.Unlock()
	return slices.Sorted(maps.Keys(s.paths)), slices.Sorted(maps.Keys(s.lookedUp)), slices.Sorted(maps.Keys(s.matched))
}
