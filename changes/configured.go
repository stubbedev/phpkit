package changes

import (
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
)

// Configuration is a file that is no PHP and that differs, with what frameworks run by it: what they
// run only since the change, what they ran only before, and what they run as they did, which may be
// given something else. Known is false where no plugin reads the file as a session has it, and nothing
// can be told of what the change does.
type Configuration struct {
	Path                 string
	Known                bool
	Added, Removed, Kept []session.Call
}

// Configured gives every file among those that is no PHP and no template, in their order. The paths are
// those of the session, which has the files as they are after the change. What a file that was removed
// had run is told by a session from before it, asked with the versions the other way around.
func Configured(s *session.Session, files []File, in plugins.Templates) ([]Configuration, error) {
	var all []Configuration
	for _, f := range files {
		if f.hasCode(in) {
			continue
		}
		var c Configuration
		var sides [2][]session.Call
		for i, of := range [...]*plugins.Source{f.Before, f.After} {
			if of == nil {
				continue
			}
			c.Path = of.Path
			calls, known, err := s.Configured(of.Path, of.Src)
			if err != nil {
				return nil, err
			}
			sides[i], c.Known = calls, known
		}
		before, after := sides[0], sides[1]
		had, has := callsIn(before), callsIn(after)
		for _, call := range after {
			if had.have(call) {
				c.Kept = append(c.Kept, call)
			} else {
				c.Added = append(c.Added, call)
			}
		}
		for _, call := range before {
			if !has.have(call) {
				c.Removed = append(c.Removed, call)
			}
		}
		all = append(all, c)
	}
	return all, nil
}

// callSet are calls at whatever place.
type callSet map[session.Call]struct{}

func callsIn(calls []session.Call) callSet {
	set := make(callSet, len(calls))
	for _, call := range calls {
		call.Location = session.Location{}
		set[call] = struct{}{}
	}
	return set
}

func (s callSet) have(call session.Call) bool {
	call.Location = session.Location{}
	_, has := s[call]
	return has
}
