package session_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	updatedProjects      = "../plugins/*/testdata/*/composer.json"
	updatedNested        = "../plugins/*/testdata/*/*/composer.json"
	renamedBy            = "Other"
	editRemoves          = "removing "
	editAdds             = "adding "
	editRenames          = "renaming in "
	errUpdatedDiffers    = "%s: the graph that took in the change has\n%s\nand a new one has\n%s"
	msgNothingUpdated    = "no edit was tried"
	projectSeparator     = "/"
	projectNameSeparator = "_"
	mostEditedFiles      = 8
	mostRenamedPerFile   = 4
	mostLinesShown       = 6
)

// only gives what one of two sorted lists has and the other does not, the first of it.
func only(in, other []string) string {
	var found []string
	for _, line := range in {
		if _, both := slices.BinarySearch(other, line); !both && len(found) < mostLinesShown {
			found = append(found, line)
		}
	}
	return strings.Join(found, token.TextNewline)
}

// updating edits a project while one graph takes in each change.
type updating struct {
	*testing.T
	s     *session.Session
	g     *session.Graph
	edits int
}

func (u *updating) edit(name string, set []plugins.Source, remove ...string) {
	u.Helper()
	change, err := u.s.Update(set, remove)
	if err != nil {
		return
	}
	u.edits++
	u.g.Update(change)
	updated, err := session.GraphText(u.Context(), u.g)
	if err != nil {
		u.Fatal(name, err)
	}
	made, err := session.GraphText(u.Context(), u.s.Graph())
	if err != nil {
		u.Fatal(name, err)
	}
	if !slices.Equal(updated, made) {
		u.Errorf(errUpdatedDiffers, name, only(updated, made), only(made, updated))
	}
}

// renamed gives versions of a file with one of the names that it declares written as another.
func renamed(s *session.Session, path, src string) (versions []string) {
	seen, err := s.Inspect(path)
	if err != nil {
		return nil
	}
	var ends []uint32
	for class := range seen.Scan.Classes() {
		ends = append(ends, class.NameSpan().End)
		for m := range class.Members(codex.Unnoted{}) {
			ends = append(ends, m.NameSpan().End)
		}
	}
	for fn := range seen.Scan.Functions() {
		ends = append(ends, fn.NameSpan().End)
	}
	slices.Sort(ends)
	ends = slices.Compact(ends)
	step := max(1, len(ends)/mostRenamedPerFile)
	for at := 0; at < len(ends); at += step {
		if end := ends[at]; end > 0 && int(end) < len(src) {
			versions = append(versions, src[:end]+renamedBy+src[end:])
		}
	}
	return versions
}

// inEachProject opens the test projects of the session and of all plugins.
func inEachProject(t *testing.T, test func(t *testing.T, root project.Root, s *session.Session)) {
	t.Helper()
	dirs := []string{graphProject, dependentsProject, includedProject, relatedProject, declaredProject}
	for _, pattern := range [...]string{updatedProjects, updatedNested} {
		manifests, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, manifest := range manifests {
			dirs = append(dirs, filepath.Dir(manifest))
		}
	}
	for _, dir := range dirs {
		t.Run(strings.ReplaceAll(filepath.ToSlash(dir), projectSeparator, projectNameSeparator), func(t *testing.T) {
			t.Parallel()
			root := locatedAt(t, dir)
			s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
			if err != nil {
				t.Skip(err)
			}
			test(t, root, s)
		})
	}
}

// TestGraphsTakeInChanges compares a graph that takes in each edit of a project with a new one.
func TestGraphsTakeInChanges(t *testing.T) { inEachProject(t, updates) }

func updates(t *testing.T, root project.Root, s *session.Session) {
	t.Helper()
	u := updating{T: t, s: s, g: s.Graph()}
	if _, err := session.GraphText(t.Context(), u.g); err != nil {
		t.Fatal(err)
	}
	files := s.Files()
	step := max(1, len(files)/mostEditedFiles)
	for at := 0; at < len(files); at += step {
		path := files[at]
		src, err := s.Source(path)
		if err != nil {
			t.Fatal(err)
		}
		name := fromRoot(path, root, s)
		for _, version := range renamed(s, path, src) {
			u.edit(editRenames+name, []plugins.Source{{Path: path, Src: version}})
		}
		u.edit(editRemoves+name, nil, path)
		u.edit(editAdds+name, []plugins.Source{{Path: path, Src: src}})
	}
	if u.edits == 0 {
		t.Skip(msgNothingUpdated)
	}
}
