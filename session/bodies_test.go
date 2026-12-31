package session_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
)

const (
	bodyBegins       = "{"
	bodyEnds         = "}"
	mostBodyFiles    = 6
	mostBodiesOfFile = 4
	msgBodiesChanged = "%d bodies were changed, and %d of %d analyses made again"
)

// otherBodies are what a body is given in front of what it has, but for the last that takes the place of all.
var otherBodies = strings.Split(otherBodiesText, bodySeparator)

const (
	bodySeparator   = "|"
	otherBodiesText = " $added = 1; | return null; | throw new \\LogicException(); | exit; | $this->added = 1; | /* one more */ | /** @var never $this */ |"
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
				compareWithNew(t, name, root, plugins.Source{Path: path, Src: version}, g, found)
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

func compareWithNew(t *testing.T, name string, root project.Root, edited plugins.Source, g *session.Graph, found map[string][]string) {
	t.Helper()
	fresh, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		t.Fatal(name, err)
	}
	if _, err := fresh.Update([]plugins.Source{edited}, nil); err != nil {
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
