package session

import (
	"fmt"
	"maps"
	"path/filepath"
	"sync/atomic"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
)

// discovery has plugins find out about a project.
type discovery struct {
	root     project.Root
	autoload *composer.Autoload
	use      []plugins.Plugin
}

// discovered is what they found, and of what that was made.
type discovered struct {
	read  plugins.Project
	seen  *seen
	added additions
}

// with discovers the project with the sources, and looks only into the files of which it is not known what is in them.
func (d discovery) with(known kept, sources []string) (*discovered, error) {
	read, err := plugins.Listed(d.root, d.autoload, sources)
	if err != nil {
		return nil, err
	}
	seen := &seen{}
	seen.skimmed.Grow(len(known.passed) + len(known.found))
	var done atomic.Bool
	read.Host.FS = hostfs.TraceSkims(d.root.Host.FS, seen.note, hostfs.Skims{Made: seen.made, Passed: func(path string) bool {
		_, passed := known.passed[path]
		return passed && !done.Load()
	}, Found: seen.find, Known: func(path, by string) ([]byte, bool) {
		found, known := known.found[findingsOf{path, by}]
		return found, known && !done.Load()
	}})
	found, err := plugins.Set(d.use).Discover(read)
	done.Store(true)
	if err != nil {
		return nil, fmt.Errorf(errDiscover, d.root.Dir, err)
	}
	return &discovered{read, seen, combine(read.Sources, found)}, nil
}

// Outdated tells whether the plugins find something else than what the session goes by, now that files are others on the disk, or came or
// went. It is to be asked before Update takes these in, which does not look for that, as the text that it is given need not be on
// the disk. Such a project is to be opened again, with Reopen or anew.
func (s *Session) Outdated(changed []string) (bool, error) {
	s.gate.read()
	defer s.gate.leave()
	others, sources := make(map[string]struct{}, len(changed)), s.sources
	for _, path := range changed {
		path = s.index.Physical(path)
		others[path] = struct{}{}
		_, before := s.index.Table(path)
		there, err := hostfs.Exists(s.discover.root.Host.FS, path)
		if err != nil {
			return false, err
		}
		if s.seen.restsOn(path, before && there) || before != there && s.seen.restsOn(filepath.Dir(path), false) {
			return true, nil
		}
		if before != there {
			sources = nil
		}
	}
	if sources == nil {
		var err error
		if sources, err = s.discover.root.SourcesOf(s.discover.autoload); err != nil {
			return false, err
		}
	}
	now, err := s.discover.with(s.seen.kept(s.keyOf, others), sources)
	if err != nil {
		return false, err
	}
	return !maps.Equal(s.seen.sums(), now.seen.sums()) || !maps.Equal(s.facts, now.added.told), nil
}

func (s *Session) keyOf(path string) string { return hostfs.Key(s.index.Physical(path)) }
