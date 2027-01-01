package session

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
)

// seen are the paths that plugins and the analysis asked something of the file system about, next to the sources of the
// project themselves. What was made of these files is another once one of them changes. It is not where a file was only
// looked into and is of no interest.
type seen struct {
	lock  sync.Mutex
	paths map[string]struct{}
	// skimmed are the sums of what was made of those that somebody only looked into, also where another one read them, or 0
	// where that is nothing.
	skimmed map[string]uint64
}

func (s *seen) note(path string, by hostfs.Access) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if by == hostfs.Skim {
		s.add(path, 0)
		return
	}
	if _, known := s.paths[path]; known {
		return
	}
	if s.paths == nil {
		s.paths = map[string]struct{}{}
	}
	s.paths[strings.Clone(path)] = struct{}{}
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

func (s *seen) has(path string) bool {
	s.lock.Lock()
	defer s.lock.Unlock()
	_, known := s.paths[path]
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

func (s *seen) sorted() []string {
	s.lock.Lock()
	defer s.lock.Unlock()
	return slices.Sorted(maps.Keys(s.paths))
}
