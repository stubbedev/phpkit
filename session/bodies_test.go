package session_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	bodyBegins       = "{"
	bodyEnds         = "}"
	mostBodyFiles    = 6
	mostBodiesOfFile = 4
	answeringSteps   = "answeringsteps.txt"
	fieldsOfEdit     = 3
	answeringFound   = "testdata/answering.txt"
	standInRoot      = "../analyzer/testdata/standins"
	standInSteps     = "standinsteps.txt"
	standInFound     = "testdata/standins.txt"
	quietRoot        = "testdata/quiet"
	quietBody        = "src/Price.php"
	quietUser        = "src/uses.php"
	quietMark        = "times"
	quietSteps       = "quietsteps.txt"
	quietFound       = "testdata/quiet.txt"
	markText         = "/* %s */"
	lineAnalysed     = "%s: %s"
	msgBodiesChanged = "%d bodies were changed, and %d of %d analyses made again"
)

// otherBodies are what a body is given in front of what it has, but for the last that takes the place of all.
var otherBodies = strings.Split(otherBodiesText, bodySeparator)

const (
	bodySeparator   = "|"
	otherBodiesText = " $added = 1; | return null; | throw new \\LogicException(); | exit; | $this->added = 1; | \\strlen('added'); | self::$added = 1; /* one more */ | /* one more */ | /** @var never $this */ |"
)

// bodyPlaces gives the members and functions of a file that have a body, by where the text of that begins and ends.
func bodyPlaces(s *session.Session, path, src string) (bodies [][2]int) {
	seen, err := s.Inspect(path)
	if err != nil {
		return nil
	}
	add := func(m codex.Member) {
		text := m.Span().Text(src)
		from, to := strings.Index(text, bodyBegins), strings.LastIndex(text, bodyEnds)
		if from >= 0 && to > from {
			bodies = append(bodies, [2]int{int(m.Span().Start) + from + 1, int(m.Span().Start) + to})
		}
	}
	for class := range seen.Scan.Classes() {
		for m := range class.Members(codex.Unnoted{}) {
			add(m)
		}
	}
	for fn := range seen.Scan.Functions() {
		add(fn)
	}
	return bodies
}

func issuesOf(t *testing.T, s *session.Session, paths []string, into map[string][]string) {
	t.Helper()
	for _, path := range paths {
		if err := s.Issues(path, func(_ string, issues []analyzer.Issue) {
			texts := make([]string, len(issues))
			for i := range issues {
				texts[i] = fmt.Sprint(issues[i].Focus(), issues[i].Severity, issues[i].Code, issues[i].Message())
			}
			into[path] = texts
		}); err != nil {
			t.Fatal(path, err)
		}
	}
}

// TestChangedBodies gives bodies other code one after the other, analyses the files again that the change names, and compares
// what is known of all then with a project that is opened anew.
func TestChangedBodies(t *testing.T) {
	inEachProject(t, func(t *testing.T, root project.Root, s *session.Session) {
		found, g := map[string][]string{}, s.Graph()
		issuesOf(t, s, s.Files(), found)
		if _, err := session.GraphText(t.Context(), g); err != nil {
			t.Fatal(err)
		}
		files, edits, analysed := s.Files(), 0, 0
		for at := 0; at < len(files); at += max(1, len(files)/mostBodyFiles) {
			path := files[at]
			src, err := s.Source(path)
			if err != nil {
				t.Fatal(err)
			}
			bodies := bodyPlaces(s, path, src)
			for i := 0; i < len(bodies); i += max(1, len(bodies)/mostBodiesOfFile) {
				from, to := bodies[i][0], bodies[i][1]
				with := otherBodies[edits%len(otherBodies)]
				version := src[:from] + with + src[from:]
				if with == otherBodies[len(otherBodies)-1] {
					version = src[:from] + src[to:]
				}
				name := fmt.Sprint(fromRoot(path, root, s), from, with)
				change, err := s.Update([]plugins.Source{{Path: path, Src: version}}, nil)
				if err != nil {
					t.Fatal(name, err)
				}
				edits, analysed = edits+1, analysed+len(change.Files)
				issuesOf(t, s, change.Files, found)
				g.Update(change)
				compareWithNew(t, name, root, []plugins.Source{{Path: path, Src: version}}, g, found)
			}
			change, err := s.Update([]plugins.Source{{Path: path, Src: src}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			issuesOf(t, s, change.Files, found)
			g.Update(change)
		}
		t.Logf(msgBodiesChanged, edits, analysed, edits*len(files))
	})
}

func compareWithNew(t *testing.T, name string, root project.Root, edited []plugins.Source, g *session.Graph, found map[string][]string) {
	t.Helper()
	fresh, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		t.Fatal(name, err)
	}
	if _, err := fresh.Update(edited, nil); err != nil {
		t.Fatal(name, err)
	}
	want := map[string][]string{}
	issuesOf(t, fresh, fresh.Files(), want)
	for path, issues := range want {
		if !slices.Equal(issues, found[path]) {
			t.Errorf(errIssuesLeft, name, path, only(issues, found[path]), only(found[path], issues))
		}
	}
	has, err := session.GraphText(t.Context(), g)
	if err != nil {
		t.Fatal(name, err)
	}
	wanted, err := session.GraphText(t.Context(), fresh.Graph())
	if err != nil {
		t.Fatal(name, err)
	}
	if !slices.Equal(has, wanted) {
		t.Errorf(errUpdatedDiffers, name, only(has, wanted), only(wanted, has))
	}
}

// marked are the files of a project with code put behind marks in them.
type marked struct {
	dir  string
	code map[string]map[string]string
	now  map[string]plugins.Source
}

func newMarked(dir string) *marked {
	return &marked{dir, map[string]map[string]string{}, map[string]plugins.Source{}}
}

// put takes the step that puts code behind a mark of a file, and gives that file.
func (m *marked) put(t *testing.T, step []string) plugins.Source {
	t.Helper()
	file := step[0]
	if m.code[file] == nil {
		m.code[file] = map[string]string{}
	}
	m.code[file][step[1]] = step[2]
	src, err := os.ReadFile(filepath.Join(m.dir, file))
	if err != nil {
		t.Fatal(err)
	}
	version := string(src)
	for _, mark := range slices.Sorted(maps.Keys(m.code[file])) {
		at := fmt.Sprintf(markText, mark)
		if !strings.Contains(version, at) {
			t.Fatal(strings.Join(step, separator))
		}
		version = strings.Replace(version, at, at+m.code[file][mark], 1)
	}
	m.now[file] = plugins.Source{Path: filepath.Join(m.dir, file), Src: version}
	return m.now[file]
}

func (m *marked) sources() []plugins.Source {
	return slices.SortedFunc(maps.Values(m.now), func(a, b plugins.Source) int { return strings.Compare(a.Path, b.Path) })
}

// analysedLine names the files to analyse again after a step.
func analysedLine(t *testing.T, step string, root project.Root, change session.Change) string {
	t.Helper()
	files := make([]string, len(change.Files))
	for i, path := range change.Files {
		files[i] = codextest.Rel(t, root.Dir, path)
	}
	return fmt.Sprintf(lineAnalysed, step, strings.Join(files, separator))
}

// TestCallersThatLearnTheSame gives bodies code that others learn from or do not, some of them at once, and shows which files
// are analysed again.
// What is known then is what a project that is opened anew knows.
func TestCallersThatLearnTheSame(t *testing.T) {
	takesSteps(t, answeringRoot, answeringSteps, answeringFound)
}

// TestLastVersionCounts removes each file in the update that gives it two versions.
func TestLastVersionCounts(t *testing.T) {
	root := locatedAt(t, answeringRoot)
	s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		t.Fatal(err)
	}
	found, g := map[string][]string{}, s.Graph()
	issuesOf(t, s, s.Files(), found)
	if _, err := session.GraphText(t.Context(), g); err != nil {
		t.Fatal(err)
	}
	marked := newMarked(root.Dir)
	var versions []plugins.Source
	var gone []string
	for _, step := range casefile.Read(t, answeringSteps) {
		for edit := range slices.Chunk(step, fieldsOfEdit) {
			version := marked.put(t, edit)
			versions, gone = append(versions, version), append(gone, version.Path)
		}
	}
	change, err := s.Update(versions, gone)
	if err != nil {
		t.Fatal(err)
	}
	issuesOf(t, s, change.Files, found)
	g.Update(change)
	compareWithNew(t, t.Name(), root, marked.sources(), g, found)
}

// TestStandInsRestOnTheirUsers changes users of a trait that others stand in for in the same way.
func TestStandInsRestOnTheirUsers(t *testing.T) {
	takesSteps(t, standInRoot, standInSteps, standInFound)
}

func takesSteps(t *testing.T, dir, steps, analysed string) {
	t.Helper()
	root := locatedAt(t, dir)
	s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		t.Fatal(err)
	}
	found, g := map[string][]string{}, s.Graph()
	issuesOf(t, s, s.Files(), found)
	if _, err := session.GraphText(t.Context(), g); err != nil {
		t.Fatal(err)
	}
	marked := newMarked(root.Dir)
	var lines []string
	for _, step := range casefile.Read(t, steps) {
		name := strings.Join(step, separator)
		var edited []plugins.Source
		for edit := range slices.Chunk(step, fieldsOfEdit) {
			edited = append(edited, marked.put(t, edit))
		}
		change, err := s.Update(edited, nil)
		if err != nil {
			t.Fatal(name, err)
		}
		issuesOf(t, s, change.Files, found)
		g.Update(change)
		compareWithNew(t, name, root, marked.sources(), g, found)
		lines = append(lines, analysedLine(t, name, root, change))
	}
	golden.Check(t, analysed, strings.Join(lines, token.TextNewline))
}

// TestUnusedResultsRestOnBodies changes a body that a function comes to call in another file, for nothing where it is quiet.
func TestUnusedResultsRestOnBodies(t *testing.T) {
	root := locatedAt(t, quietRoot)
	s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		t.Fatal(err)
	}
	path, user, found := filepath.Join(root.Dir, quietBody), filepath.Join(root.Dir, quietUser), map[string][]string{}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	issuesOf(t, s, s.Files(), found)
	lines := []string{fmt.Sprintf(lineAnalysed, quietBody, strings.Join(found[user], separator))}
	mark := fmt.Sprintf(markText, quietMark)
	for _, step := range casefile.Fixed(t, quietSteps, 1) {
		change, err := s.Update([]plugins.Source{{Path: path, Src: strings.Replace(string(src), mark, mark+step[0], 1)}}, nil)
		if err != nil {
			t.Fatal(step[0], err)
		}
		issuesOf(t, s, change.Files, found)
		lines = append(lines, fmt.Sprintf(lineAnalysed, step[0], strings.Join(found[user], separator)))
	}
	golden.Check(t, quietFound, strings.Join(lines, token.TextNewline))
}
