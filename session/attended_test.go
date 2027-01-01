package session_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/session"
)

const (
	attendedRuns = 10
	// inspectedShare is how many times more an inspection allocates than finding the one that is kept, at least.
	inspectedShare = 10
)

// seenIn gives all that is known of a file, with what it uses.
func seenIn(t *testing.T, s *session.Session, dir, path string) []string {
	t.Helper()
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(path, err)
	}
	lines := codextest.AppendResult(nil, codextest.Rel(t, dir, path), seen.Tree, seen.Src, seen.Result, seen.Issues())
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if uses := seen.Uses(n.ID()); len(uses) > 0 {
			lines = append(lines, fmt.Sprint(n.Span(), uses))
		}
		return true
	})
	return lines
}

// TestAttendedFilesAreAsTheyAre attends to all files, and compares them after each step with those of a session that does not.
func TestAttendedFilesAreAsTheyAre(t *testing.T) {
	root := locatedAt(t, answeringRoot)
	var sessions [2]*session.Session
	var analyses countingtest.Analyses
	for i, use := range [len(sessions)][]plugins.Plugin{{analyses.Plugin()}, nil} {
		var err error
		if sessions[i], err = session.Open(root, analyzer.Configure(analyzer.MaxLevel), append(all.Plugins(), use...)...); err != nil {
			t.Fatal(err)
		}
	}
	attending, other := sessions[0], sessions[1]
	attending.Attend(attending.Files()...)
	marked := newMarked(root.Dir)
	compare := func(step string) {
		for _, path := range attending.Files() {
			if got, want := seenIn(t, attending, root.Dir, path), seenIn(t, other, root.Dir, path); !slices.Equal(got, want) {
				t.Errorf(errReopenedDiffers, step, only(got, want), only(want, got))
			}
		}
		analyses.Taken()
		got := checkedIn(t, attending)
		if again := analyses.Taken(); len(again) > 0 {
			t.Error(step, again)
		}
		if want := checkedIn(t, other); !slices.Equal(got, want) {
			t.Errorf(errReopenedDiffers, step, only(got, want), only(want, got))
		}
	}
	compare(t.Name())
	for _, step := range casefile.Read(t, answeringSteps) {
		var edited []plugins.Source
		for edit := range slices.Chunk(step, fieldsOfEdit) {
			edited = append(edited, marked.put(t, edit))
		}
		for _, s := range sessions {
			if _, err := s.Update(edited, nil); err != nil {
				t.Fatal(err)
			}
		}
		compare(strings.Join(step, separator))
	}
}

// TestAttendedFilesAreInspectedOnce asks twice about a file that is attended to, and about one that no longer is.
func TestAttendedFilesAreInspectedOnce(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	path := at(t, reportFile)
	asked := func() float64 {
		return testing.AllocsPerRun(attendedRuns, func() {
			if _, err := s.InspectUses(path); err != nil {
				t.Fatal(err)
			}
		})
	}
	s.Attend(path)
	attended := asked()
	s.Attend()
	if left := asked(); attended*inspectedShare > left {
		t.Error(attended, left)
	}
}

// checkedIn gives the issues of all files.
func checkedIn(t *testing.T, s *session.Session) (lines []string) {
	t.Helper()
	if err := session.Check(t.Context(), s, issuesFound, func(_ string, found []string) { lines = append(lines, found...) }); err != nil {
		t.Fatal(err)
	}
	return lines
}

func issuesFound(path, _ string, issues []analyzer.Issue) []string {
	lines := make([]string, len(issues))
	for i := range issues {
		lines[i] = fmt.Sprint(path, issues[i].Focus(), issues[i].Severity, issues[i].Code, issues[i].Message())
	}
	return lines
}

// TestChosenFilesAreChecked checks each file on its own and compares it with the check of all.
func TestChosenFilesAreChecked(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	whole := checkedIn(t, s)
	var each []string
	for _, path := range s.Files() {
		if err := session.CheckFiles(t.Context(), s, []string{path}, issuesFound, func(_ string, found []string) { each = append(each, found...) }); err != nil {
			t.Fatal(err)
		}
	}
	if len(whole) == 0 || !slices.Equal(whole, each) {
		t.Error(only(whole, each), only(each, whole))
	}
}

// thrownIn gives what each function and method of the project may throw.
func thrownIn(t *testing.T, s *session.Session, dir string) (lines []string) {
	t.Helper()
	for _, m := range bodied(t, s) {
		classes, extent, err := s.Throws(t.Context(), m)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprint(codextest.Rel(t, dir, m.File().Path()), calleeOf(m), classes, extent))
	}
	return lines
}

// TestThrowsIsAsItIs asks what is thrown after each step, and compares it with what a project that is opened anew says.
func TestThrowsIsAsItIs(t *testing.T) {
	root := locatedAt(t, answeringRoot)
	opened := func() *session.Session {
		s, err := session.Open(root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s, marked := opened(), newMarked(root.Dir)
	thrownIn(t, s, root.Dir)
	for _, step := range casefile.Read(t, answeringSteps) {
		var edited []plugins.Source
		for edit := range slices.Chunk(step, fieldsOfEdit) {
			edited = append(edited, marked.put(t, edit))
		}
		anew := opened()
		if _, err := anew.Update(marked.sources(), nil); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Update(edited, nil); err != nil {
			t.Fatal(err)
		}
		if got, want := thrownIn(t, s, root.Dir), thrownIn(t, anew, root.Dir); !slices.Equal(got, want) {
			t.Errorf(errReopenedDiffers, strings.Join(step, separator), only(got, want), only(want, got))
		}
	}
}
