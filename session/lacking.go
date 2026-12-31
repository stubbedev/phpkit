package session

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

// withLacking adds to a template the names that it needs and that nothing has, where all that could
// have them is known. The session is locked for reading.
func (s *Session) withLacking(in analyzer.Input) (analyzer.Input, error) {
	n := s.names
	if in.Tree.Template == nil || len(n.Lacking) == 0 {
		return in, nil
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	path := in.Scan.Path()
	parts, err := s.partsOf(path)
	if err != nil {
		return in, err
	}
	for i, part := range parts {
		for _, used := range part.Used {
			at := slices.IndexFunc(n.Lacking, func(of naming.Lacking) bool { return used.Needed && of.Kind == used.Kind })
			if at < 0 {
				continue
			}
			if n.sought == nil {
				if n.sought, err = s.lookup(); err != nil {
					return in, err
				}
			}
			lacks, err := n.sought.lacks(n.Lacking[at], used, partAt{path, i})
			if err != nil {
				return in, err
			}
			if lacks {
				in.Found = append(in.Found, analyzer.Finding{Code: n.Lacking[at].Code, At: used.At, Values: []any{used.Text}})
			}
		}
	}
	return in, nil
}

// lacks tells that nothing has a name that a part uses.
func (l *lookup) lacks(of naming.Lacking, used naming.UsedWithin, at partAt) (bool, error) {
	all, err := l.candidates(used, at)
	if err != nil {
		return false, err
	}
	is := func(text string) bool { return text == used.Text || of.Folds && strings.EqualFold(text, used.Text) }
	if slices.ContainsFunc(all, func(one givenAt) bool { return is(one.Text) }) {
		return false, nil
	}
	if used.Template != token.TextNone {
		return l.wholly(l.templates(used.Template, partAt{}))
	}
	if whole, err := l.whole(at); !whole || err != nil {
		return false, err
	}
	if !of.Lent || at.index > 0 {
		return true, nil
	}
	given, err := l.givenAnywhere(used.Kind)
	if err != nil {
		return false, err
	}
	for text := range given {
		if is(text) {
			return false, nil
		}
	}
	return true, nil
}

// wholly tells that there are templates, and that each is whole.
func (l *lookup) wholly(templates []partAt) (bool, error) {
	for _, template := range templates {
		if whole, err := l.whole(template); !whole || err != nil {
			return false, err
		}
	}
	return len(templates) > 0, nil
}

// whole tells that all templates that a part has names from are known.
func (l *lookup) whole(at partAt) (bool, error) {
	if whole, known := l.wholes[at]; known {
		return whole, nil
	}
	// One that comes back to itself has nothing more to give.
	l.wholes[at] = true
	parts, err := l.partsOf(at.path)
	if err != nil || at.index >= len(parts) {
		return false, err
	}
	part := parts[at.index]
	whole, either, found := !part.Open, false, false
	for _, from := range part.Inherits {
		templates := l.templates(from.Template, at)
		if from.Either {
			either = true
			if len(templates) == 0 {
				continue
			}
			found = true
		}
		is, err := l.wholly(templates)
		if err != nil {
			return false, err
		}
		whole = whole && is
	}
	whole = whole && either == found
	l.wholes[at] = whole
	return whole, nil
}

// givenAnywhere gives the names of a kind that any template has.
func (l *lookup) givenAnywhere(kind naming.Kind) (map[string]struct{}, error) {
	if given := l.given[kind]; given != nil {
		return given, nil
	}
	given := map[string]struct{}{}
	for _, path := range l.paths {
		parts, err := l.partsOf(path)
		if err != nil {
			return nil, err
		}
		for _, part := range parts {
			for _, one := range part.Given {
				if one.Kind == kind {
					given[one.Text] = struct{}{}
				}
			}
		}
	}
	l.given[kind] = given
	return given, nil
}

// needing gives the templates that were read and need names of others. The session is locked for writing.
func (s *Session) needing() (paths []string) {
	if len(s.names.Lacking) == 0 {
		return nil
	}
	for key, parts := range s.names.within {
		if id, held := s.at[key]; held && slices.ContainsFunc(parts, func(part naming.Part) bool {
			return slices.ContainsFunc(part.Used, func(used naming.UsedWithin) bool { return used.Needed })
		}) {
			paths = append(paths, s.files[id].path)
		}
	}
	return paths
}

// partsHeld gives the parts of a template of the session. That is locked for writing.
func (s *Session) partsHeld(path string) []naming.Part {
	if _, held := s.at[hostfs.Key(path)]; !held {
		return nil
	}
	// The source of a file of the session is at hand, so nothing is read that could fail.
	parts, _ := s.partsOf(path)
	return parts
}

// giveAlike tells whether the parts of a template give others the same names as those that it had.
func giveAlike(was, is []naming.Part) bool {
	return slices.EqualFunc(was, is, func(x, y naming.Part) bool {
		return x.Open == y.Open &&
			slices.EqualFunc(x.Given, y.Given, func(x, y naming.GivenWithin) bool { return x.Kind == y.Kind && x.Text == y.Text }) &&
			slices.EqualFunc(x.Inherits, y.Inherits, func(x, y naming.Inherited) bool {
				return x.Kind == y.Kind && x.Template == y.Template && x.Either == y.Either && slices.Equal(x.Except, y.Except)
			})
	})
}
