package changes

import (
	"slices"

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
		for _, call := range after {
			if contains(before, call) {
				c.Kept = append(c.Kept, call)
			} else {
				c.Added = append(c.Added, call)
			}
		}
		for _, call := range before {
			if !contains(after, call) {
				c.Removed = append(c.Removed, call)
			}
		}
		all = append(all, c)
	}
	return all, nil
}

// contains tells whether a call is among others, at whatever place.
func contains(calls []session.Call, call session.Call) bool {
	return slices.ContainsFunc(calls, func(other session.Call) bool {
		return other.Kind == call.Kind && other.On == call.On && other.Runs == call.Runs && other.Certainty == call.Certainty
	})
}
