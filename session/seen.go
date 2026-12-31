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
	// skimmed are those that somebody only looked into, also where another one read them.
	skimmed map[string]struct{}
}

func (s *seen) note(path string, by hostfs.Access) {
	s.lock.Lock()
	defer s.lock.Unlock()
	to := &s.paths
	if by == hostfs.Skim {
		to = &s.skimmed
	}
	if _, known := (*to)[path]; known {
		return
	}
	if *to == nil {
		*to = map[string]struct{}{}
	}
	(*to)[strings.Clone(path)] = struct{}{}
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
	for path := range s.skimmed {
		if _, read := s.paths[path]; !read {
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
