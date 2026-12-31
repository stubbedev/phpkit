package session

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	partMark      = "#"
	errNamesFor   = "finding the names for the one at %d of %s: %w"
	errUsesWithin = "finding the uses of %s %s: %w"
)

// partAt is a part of a template, by its place among those of the file.
type partAt struct {
	path  string
	index int
}

// within names the part to tell what is known only there from the rest.
func (at partAt) within() string {
	if at.index == 0 {
		return at.path
	}
	return at.path + partMark + strconv.Itoa(at.index)
}

type visibleOf struct {
	kind naming.Kind
	at   partAt
}

// givenAt is a name with the part that gives it.
type givenAt struct {
	naming.GivenWithin
	at partAt
}

// lookup finds the names of templates that others have too. Its session is locked.
type lookup struct {
	*Session
	// views are the files by the names of their templates, those that a framework finds first before others.
	views map[string][]string
	// paths are the files of all templates, sorted.
	paths []string
	seen  map[visibleOf][]givenAt
	// wholes tells of parts whether all templates are known that they have names from, and given has the
	// names of a kind that any template gives.
	wholes map[partAt]bool
	given  map[naming.Kind]map[string]struct{}
}

func (s *Session) lookup() (*lookup, error) {
	l := &lookup{Session: s, views: map[string][]string{}, seen: map[visibleOf][]givenAt{}, wholes: map[partAt]bool{}, given: map[naming.Kind]map[string]struct{}{}}
	for i, source := range s.names.Files {
		if !source.Templates || source.Kind != naming.View {
			continue
		}
		paths, err := source.List()
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			of, err := s.names.ofFile(s.host, i, path)
			if err != nil {
				return nil, err
			}
			for _, name := range of.names {
				l.views[name.Text] = append(l.views[name.Text], path)
			}
		}
		l.paths = append(l.paths, paths...)
	}
	slices.Sort(l.paths)
	l.paths = slices.Compact(l.paths)
	return l, nil
}

// partsOf gives the parts of a template, and none of any other file.
func (s *Session) partsOf(path string) ([]naming.Part, error) {
	n := s.names
	read := func(src string) (parts []naming.Part) {
		for _, of := range n.parts {
			parts = append(parts, of(path, src)...)
		}
		return parts
	}
	if f, err := s.file(path); err == nil {
		key := hostfs.Key(f.path)
		parts, known := n.within[key]
		if !known {
			if f.input.Tree.Template != nil {
				parts = read(f.input.Src)
			}
			n.within[key] = parts
		}
		return parts, nil
	}
	return upToDate(n.readParts, hostfs.Key(path), s.host, path, func() ([]naming.Part, error) {
		src, err := hostfs.ReadString(s.host, path)
		return read(src), err
	})
}

// templates gives those of a name for one that asks. If that has the name itself, as one does that
// extends what it stands before, it means those behind it.
func (l *lookup) templates(view string, by partAt) (found []partAt) {
	paths := l.views[view]
	for _, path := range paths[slices.Index(paths, by.path)+1:] {
		found = append(found, partAt{path: path})
	}
	return found
}

// visible gives the names of a kind that a part has, its own first and then the nearest.
func (l *lookup) visible(kind naming.Kind, at partAt) ([]givenAt, error) {
	key := visibleOf{kind, at}
	if found, known := l.seen[key]; known {
		return found, nil
	}
	// One that comes back to itself has nothing more to give.
	l.seen[key] = nil
	parts, err := l.partsOf(at.path)
	if err != nil || at.index >= len(parts) {
		return nil, err
	}
	var found []givenAt
	for _, one := range parts[at.index].Given {
		if one.Kind == kind {
			found = append(found, givenAt{one, at})
		}
	}
	above, err := l.above(kind, at, parts[at.index])
	found = append(found, above...)
	l.seen[key] = found
	return found, err
}

// above gives the names that a part has from others.
func (l *lookup) above(kind naming.Kind, at partAt, part naming.Part) (found []givenAt, err error) {
	for _, from := range part.Inherits {
		if from.Kind != kind {
			continue
		}
		for _, template := range l.templates(from.Template, at) {
			given, err := l.visible(kind, template)
			if err != nil {
				return nil, err
			}
			for _, one := range given {
				if !slices.Contains(from.Except, one.Text) && !slices.Contains(found, one) {
					found = append(found, one)
				}
			}
		}
	}
	return found, nil
}

// aboveOf gives those that one of a part replaces.
func (l *lookup) aboveOf(one givenAt) ([]givenAt, error) {
	parts, err := l.partsOf(one.at.path)
	if err != nil {
		return nil, err
	}
	above, err := l.above(one.Kind, one.at, parts[one.at.index])
	return named(above, one.Text), err
}

func named(all []givenAt, text string) (found []givenAt) {
	for _, one := range all {
		if one.Text == text {
			found = append(found, one)
		}
	}
	return found
}

// origins tells where the first of some are that replace each other. It is in more than one place if a
// template replaces what two others have on their own.
func (l *lookup) origins(all []givenAt) (origins []string, err error) {
	for _, one := range all {
		above, err := l.aboveOf(one)
		if err != nil {
			return nil, err
		}
		if len(above) == 0 && !slices.Contains(origins, one.at.within()) {
			origins = append(origins, one.at.within())
		}
	}
	if len(origins) == 0 && len(all) > 0 {
		origins = append(origins, all[0].at.within())
	}
	return origins, nil
}

// candidates gives the names that may stand where one is used.
func (l *lookup) candidates(used naming.UsedWithin, at partAt) (found []givenAt, err error) {
	if used.Template == token.TextNone {
		return l.visible(used.Kind, at)
	}
	for _, template := range l.templates(used.Template, partAt{}) {
		given, err := l.visible(used.Kind, template)
		if err != nil {
			return nil, err
		}
		found = append(found, given...)
	}
	return found, nil
}

// originsOf tells which names a used one is. One that nobody gives is of the template where it should be.
func (l *lookup) originsOf(used naming.UsedWithin, at partAt) ([]string, error) {
	all, err := l.candidates(used, at)
	if err != nil {
		return nil, err
	}
	origins, err := l.origins(named(all, used.Text))
	if len(origins) == 0 {
		return []string{cmp.Or(used.Template, at.within())}, err
	}
	return origins, err
}

func (l *lookup) originsOfGiven(one givenAt) ([]string, error) {
	above, err := l.aboveOf(one)
	if err != nil {
		return nil, err
	}
	return l.origins(append([]givenAt{one}, above...))
}

func (l *lookup) name(one givenAt) (Name, error) {
	origins, err := l.originsOfGiven(one)
	if err != nil {
		return Name{}, err
	}
	return Name{NameKey: NameKey{one.Kind, one.Text, origins[0]}, Path: one.at.path, Span: one.At}, nil
}

// namesWithin is namesOf for a kind that is known only within templates.
func (s *Session) namesWithin(kind naming.Kind) ([]Name, error) {
	if len(s.names.parts) == 0 {
		return nil, nil
	}
	l, err := s.lookup()
	if err != nil {
		return nil, err
	}
	var found []Name
	for _, path := range l.paths {
		names, err := l.givenBy(path)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			if name.Kind == kind {
				found = append(found, name)
			}
		}
	}
	slices.SortFunc(found, compareNames)
	return found, nil
}

func (l *lookup) givenBy(path string) (found []Name, err error) {
	parts, err := l.partsOf(path)
	if err != nil {
		return nil, err
	}
	for i, part := range parts {
		for _, one := range part.Given {
			name, err := l.name(givenAt{one, partAt{path, i}})
			if err != nil {
				return nil, err
			}
			found = append(found, name)
		}
	}
	return found, nil
}

// givenWithin gives the names that a file gives of the kinds that are known only within templates.
func (s *Session) givenWithin(f *file) ([]Name, error) {
	if len(s.names.parts) == 0 || f.input.Tree.Template == nil {
		return nil, nil
	}
	l, err := s.lookup()
	if err != nil {
		return nil, err
	}
	return l.givenBy(f.path)
}

// usedPlace is where a part uses a name. One that it gives is used too if the part has those of others,
// as it may replace one.
type usedPlace struct {
	naming.UsedWithin
	at    partAt
	given bool
}

func (s *Session) usedAt(path string, offset uint32) (usedPlace, bool, error) {
	parts, err := s.partsOf(path)
	if err != nil {
		return usedPlace{}, false, err
	}
	for i, part := range parts {
		at := partAt{path, i}
		for _, one := range part.Used {
			if reaches(one.At, offset) {
				return usedPlace{one, at, false}, true, nil
			}
		}
		for _, one := range part.Given {
			if reaches(one.At, offset) && slices.ContainsFunc(part.Inherits, func(from naming.Inherited) bool { return from.Kind == one.Kind }) {
				return usedPlace{naming.UsedWithin{Kind: one.Kind, Text: one.Text, At: one.At}, at, true}, true, nil
			}
		}
	}
	return usedPlace{}, false, nil
}

// reaches tells whether a position is in a name or right behind it, where one goes on that is written.
func reaches(at ast.Span, offset uint32) bool { return at.Start <= offset && offset <= at.End }

// usedWithinAt is NameAt for the kinds that are known only within templates.
func (s *Session) usedWithinAt(path string, offset uint32) (use NameUse, ok bool, err error) {
	if len(s.names.parts) == 0 {
		return NameUse{}, false, nil
	}
	s.gate.read()
	defer s.gate.leave()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	f, err := s.file(path)
	if err != nil {
		return NameUse{}, false, err
	}
	used, ok, err := s.usedAt(f.path, offset)
	if !ok || err != nil {
		return NameUse{}, false, err
	}
	l, err := s.lookup()
	if err != nil {
		return NameUse{}, false, err
	}
	origins, err := l.originsOf(used.UsedWithin, used.at)
	if err != nil {
		return NameUse{}, false, err
	}
	return NameUse{NameKey: NameKey{used.Kind, used.Text, origins[0]}, Written: f.input.Src[used.At.Start:offset], Span: used.At}, true, nil
}

// NamesFor gives the names that may stand where a file has one at an offset, as NameAt gives it, sorted.
// Of a kind that is known only within templates, these are the ones that the place can mean: where a
// template has a name in place of that of another, the first of them. All others are those of Names, or
// of these the ones right below what a name begins with that is not written there.
func (s *Session) NamesFor(path string, use NameUse) ([]Name, error) {
	s.gate.read()
	defer s.gate.leave()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	if !use.Kind.Within() {
		all, err := s.namesOf(use.Kind)
		if err != nil || use.Above == token.TextNone {
			return all, err
		}
		return slices.DeleteFunc(all, func(name Name) bool {
			rest, below := strings.CutPrefix(name.Text, use.Above)
			return !below || strings.Contains(rest, nameJoint)
		}), nil
	}
	found, err := s.namesForWithin(path, use)
	if err != nil {
		return nil, fmt.Errorf(errNamesFor, use.Span.Start, path, err)
	}
	return found, nil
}

func (s *Session) namesForWithin(path string, use NameUse) ([]Name, error) {
	f, err := s.file(path)
	if err != nil {
		return nil, err
	}
	used, ok, err := s.usedAt(f.path, use.Span.Start)
	if !ok || err != nil {
		return nil, err
	}
	l, err := s.lookup()
	if err != nil {
		return nil, err
	}
	all, err := l.candidates(used.UsedWithin, used.at)
	if err != nil {
		return nil, err
	}
	var found []Name
	for i, one := range all {
		if used.given && one.at == used.at && one.At == used.At && len(named(all[i+1:], one.Text)) > 0 {
			continue
		}
		if slices.ContainsFunc(found, func(name Name) bool { return name.Text == one.Text }) {
			continue
		}
		name, err := l.name(one)
		if err != nil {
			return nil, err
		}
		found = append(found, name)
	}
	slices.SortFunc(found, compareNames)
	return found, nil
}

// usesWithin is NameUses for a kind that is known only within templates.
func (s *Session) usesWithin(ctx context.Context, of NameKey) ([]Location, error) {
	s.gate.read()
	defer s.gate.leave()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	if len(s.names.parts) == 0 {
		return nil, nil
	}
	l, err := s.lookup()
	if err != nil {
		return nil, fmt.Errorf(errUsesWithin, of.Kind, of.Text, err)
	}
	found, _, err := l.uses(ctx, of)
	if err != nil {
		return nil, fmt.Errorf(errUsesWithin, of.Kind, of.Text, err)
	}
	return found, nil
}

// uses gives where the files of the session use a name, and whether one of the places may mean another
// name too.
func (l *lookup) uses(ctx context.Context, of NameKey) (found []Location, shared bool, err error) {
	for _, path := range l.sorted() {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		f, err := l.file(path)
		if err != nil {
			return nil, false, err
		}
		if f.input.Tree.Template == nil || !strings.Contains(f.input.Src, of.Text) {
			continue
		}
		parts, err := l.partsOf(path)
		if err != nil {
			return nil, false, err
		}
		for i, part := range parts {
			for _, one := range part.Used {
				if one.Kind != of.Kind || one.Text != of.Text {
					continue
				}
				origins, err := l.originsOf(one, partAt{path, i})
				if err != nil {
					return nil, false, err
				}
				if slices.Contains(origins, of.Within) {
					found = append(found, Location{Path: path, Span: one.At})
					shared = shared || len(origins) > 1
				}
			}
		}
	}
	return found, shared, nil
}

// renameWithinAt is RenameAt for a name that is known only within templates, if there is one.
func (s *Session) renameWithinAt(ctx context.Context, path string, offset uint32, name string) (out Renaming, ok bool, err error) {
	use, ok, err := s.usedWithinAt(path, offset)
	if err != nil || len(s.names.parts) == 0 {
		return Renaming{}, false, err
	}
	s.gate.read()
	defer s.gate.leave()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	f, err := s.file(path)
	if err != nil {
		return Renaming{}, false, err
	}
	of := use.NameKey
	if !ok {
		given, err := s.givenWithin(f)
		if err != nil {
			return Renaming{}, false, err
		}
		at := slices.IndexFunc(given, func(one Name) bool { return reaches(one.Span, offset) })
		if at < 0 {
			return Renaming{}, false, nil
		}
		of = given[at].NameKey
	}
	if !lexer.IsLabel(name) {
		err = ErrNoName
	} else if written := use.Span.Text(f.input.Src); ok && written != of.Text {
		out, err = s.renameHere(f, use, written, name)
	} else {
		out, err = s.renameWithin(ctx, of, name)
	}
	if err != nil {
		return Renaming{}, false, fmt.Errorf(errRename, of.Text, name, err)
	}
	return out, true, nil
}

// renameHere changes the name that a template has for one of another.
func (s *Session) renameHere(f *file, use NameUse, was, name string) (Renaming, error) {
	used, _, err := s.usedAt(f.path, use.Span.Start)
	if err != nil {
		return Renaming{}, err
	}
	parts, err := s.partsOf(f.path)
	if err != nil {
		return Renaming{}, err
	}
	var edits ast.TextEdits
	for _, one := range parts[used.at.index].Used {
		if written := one.At.Text(f.input.Src); one.Kind != used.Kind {
			continue
		} else if written == name {
			return Renaming{}, takenAt(f.path)
		} else if written == was && one.Text == used.Text && one.Template == used.Template {
			edits = append(edits, ast.TextEdit{Span: one.At, Text: name})
		}
	}
	return Renaming{Edits: map[string]ast.TextEdits{f.path: edits}, Moves: map[string]string{}}, nil
}

// renameWithin finds what to change for a name to be another one. Where a template has a name of its own
// for it, that stays. The session is locked.
func (s *Session) renameWithin(ctx context.Context, of NameKey, name string) (Renaming, error) {
	l, err := s.lookup()
	if err != nil {
		return Renaming{}, err
	}
	out := Renaming{Edits: map[string]ast.TextEdits{}, Moves: map[string]string{}}
	given := false
	for _, path := range l.paths {
		parts, err := l.partsOf(path)
		if err != nil {
			return Renaming{}, err
		}
		for i, part := range parts {
			at := partAt{path, i}
			for _, one := range part.Given {
				if one.Kind != of.Kind || one.Text != of.Text && one.Text != name {
					continue
				}
				all, err := l.visible(of.Kind, at)
				if err != nil {
					return Renaming{}, err
				}
				origins, err := l.origins(named(all, of.Text))
				switch {
				case err != nil:
					return Renaming{}, err
				case !slices.Contains(origins, of.Within):
					continue
				case one.At.Start == one.At.End || len(origins) > 1 || len(named(all, name)) > 0:
					return Renaming{}, takenAt(path)
				case !s.analysed(path):
					return Renaming{}, ErrNotOurs
				}
				given = true
				out.Edits[path] = append(out.Edits[path], ast.TextEdit{Span: one.At, Text: name})
			}
		}
	}
	if !given {
		return Renaming{}, ErrNotOurs
	}
	uses, shared, err := l.uses(ctx, of)
	if err != nil {
		return Renaming{}, err
	}
	for _, use := range uses {
		f, err := l.file(use.Path)
		switch {
		case err != nil:
			return Renaming{}, err
		case shared:
			return Renaming{}, takenAt(use.Path)
		case use.Span.Text(f.input.Src) == of.Text:
			out.Edits[use.Path] = append(out.Edits[use.Path], ast.TextEdit{Span: use.Span, Text: name})
		}
	}
	return out, nil
}
