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
}

func (s *seen) note(path string, by hostfs.Access) {
	if by == hostfs.Skim {
		return
	}
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, known := s.paths[path]; known {
		return
	}
	if s.paths == nil {
		s.paths = map[string]struct{}{}
	}
	s.paths[strings.Clone(path)] = struct{}{}
}

func (s *seen) has(path string) bool {
	s.lock.Lock()
	defer s.lock.Unlock()
	_, known := s.paths[path]
	return known
}

func (s *seen) sorted() []string {
	s.lock.Lock()
	defer s.lock.Unlock()
	return slices.Sorted(maps.Keys(s.paths))
}
