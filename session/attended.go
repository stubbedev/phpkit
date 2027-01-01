package session

import (
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
)

// attended are the files of which the session keeps the Inspection.
type attended struct {
	mu   sync.Mutex
	kept map[string]*attention
}

// attention is the Inspection of a file as it is now, made for who asks first.
type attention struct {
	once sync.Once
	seen Inspection
	done bool
}

// Attend has the session keep the Inspection of each of the files at paths, as of those that are open in an editor, until
// something else may be found in it. All that is asked about such a file shares it. Those of the call before this one that
// are not among the paths are let go of.
func (s *Session) Attend(paths ...string) {
	a := &s.attended
	a.mu.Lock()
	defer a.mu.Unlock()
	now := make(map[string]*attention, len(paths))
	for _, path := range paths {
		key := hostfs.Key(s.index.Physical(path))
		if now[key] = a.kept[key]; now[key] == nil {
			now[key] = &attention{}
		}
	}
	a.kept = now
}

func (a *attended) of(path string) (*attention, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	k, attended := a.kept[hostfs.Key(path)]
	return k, attended
}

// attends tells whether the session keeps the Inspection of a file.
func (s *Session) attends(path string) bool {
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return false
	}
	_, attended := s.attended.of(f.path)
	return attended
}

// renew lets go of what was found in the files.
func (a *attended) renew(files []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.kept) == 0 {
		return
	}
	for _, path := range files {
		if key := hostfs.Key(path); a.kept[key] != nil {
			a.kept[key] = &attention{}
		}
	}
}

// look gives what is kept, or inspects the file. One that could not be inspected is for the next who asks.
func (k *attention) look(inspect func() (Inspection, error)) (Inspection, error) {
	var failed error
	k.once.Do(func() {
		if k.seen, failed = inspect(); failed == nil {
			k.done = true
		}
	})
	if k.done {
		return k.seen, nil
	}
	if failed != nil {
		return Inspection{}, failed
	}
	return inspect()
}
