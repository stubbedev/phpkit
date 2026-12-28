package session_test

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	declaredProject  = "testdata/declaring"
	declaringEdits   = "declaringedits.txt"
	declaringRuns    = "running.php"
	declaringReached = "testdata/declaringreach.txt"
	declaringStated  = "testdata/declaringreachstated.txt"
	editFields       = 3
	declaringSteps   = 40
	removedEvery     = 10
	lineReplaced     = "%s %s => %s: %s"
	lineNode         = "%q is %s, %s, uses %v and throws %v %d"
	errNoText        = "%s has neither %q nor %q"
	errStale         = "seed %d, after %s: %s was named %t\n%s\nand is in a new session\n%s"
)

type textEdit struct{ file, before, after string }

func textEdits(tb testing.TB) []textEdit {
	tb.Helper()
	var edits []textEdit
	for _, c := range casefile.Fixed(tb, declaringEdits, editFields) {
		edits = append(edits, textEdit{c[0], c[1], c[2]})
	}
	return edits
}

// apply puts one text in place of the other, or back.
func (e textEdit) apply(src string) (string, bool) {
	if strings.Contains(src, e.before) && (len(e.after) < len(e.before) || !strings.Contains(src, e.after)) {
		return strings.Replace(src, e.before, e.after, 1), true
	}
	return strings.Replace(src, e.after, e.before, 1), e.after != token.TextNone && strings.Contains(src, e.after)
}

// declared is a session of which only the files that updates name are analysed again.
type declared struct {
	testing.TB
	cfg     analyzer.Config
	dir     string
	s       *session.Session
	written map[string]string
	now     map[string]string
	found   map[string]string
	clean   map[string]string
	askers  []*asker
	answers [][]told
	first   [][]told
	classes []given
	turn    int
	again   askedAgain
}

// seenWhole is analysed with all that is told of each node.
func seenWhole(tb testing.TB, dir string, s *session.Session, paths []string, found map[string]string) {
	tb.Helper()
	analysed(tb, dir, s, paths, found)
	for _, path := range paths {
		seen, err := s.InspectUses(path)
		if err != nil {
			tb.Fatal(err)
		}
		lines := []string{found[path]}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			classes, extent := seen.Throws(n.ID())
			lines = append(lines, fmt.Sprintf(lineNode, n.Span().Text(seen.Src), seen.TypeOf(n.ID()), seen.NativeTypeOf(n.ID()), seen.Uses(n.ID()), classes, extent))
			return true
		})
		found[path] = strings.Join(lines, token.TextNewline)
	}
}

// openDeclaring opens the project with a script that runs first, as a plugin may tell of.
func openDeclaring(tb testing.TB, cfg analyzer.Config) (project.Root, *session.Session) {
	tb.Helper()
	root := locatedAt(tb, declaredProject)
	s, err := session.Open(root, cfg, plugins.Plugin{Name: pluginName, Discover: func(plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{LoadOrder: []string{filepath.Join(root.Dir, sources, declaringRuns)}}, nil
	}})
	if err != nil {
		tb.Fatal(err)
	}
	return root, s
}

func newDeclared(tb testing.TB, cfg analyzer.Config, shares, share int) *declared {
	tb.Helper()
	root, s := openDeclaring(tb, cfg)
	d := &declared{TB: tb, cfg: cfg, dir: root.Dir, s: s, written: map[string]string{}, found: map[string]string{}}
	for _, path := range s.Files() {
		src, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		d.written[path] = string(src)
	}
	d.now = maps.Clone(d.written)
	seenWhole(tb, d.dir, s, s.Files(), d.found)
	d.clean = maps.Clone(d.found)
	a := newAsking(d, textEdits(tb))
	d.classes, d.askers = a.kinds[ofClass], a.askers(shares, share)
	d.first = answers(session.CodebaseOf(s), d.askers)
	d.answers, d.again = d.first, askedAll
	return d
}

// set gives a file a text, or removes it where there is none, and analyses what that names.
func (d *declared) set(path, src string) []string {
	d.Helper()
	update := func() (session.Change, error) { return d.s.Set(path, src) }
	d.now[path] = src
	if src == token.TextNone {
		update = func() (session.Change, error) { return d.s.Remove(path) }
		delete(d.now, path)
		delete(d.found, path)
	}
	cb := session.CodebaseOf(d.s)
	was, rested := cb.FileVersion(path), lines(cb, d.classes)
	change, err := update()
	if err != nil {
		d.Fatal(err)
	}
	seenWhole(d, d.dir, d.s, change.Files, d.found)
	before, changed := d.answers, cb.Changed(path, was, cb.FileVersion(path))
	if maps.Equal(d.now, d.written) {
		askConcerned(cb, d.askers, before, changed)
		d.answers = d.first
	} else {
		d.answers = d.again(cb, d.askers, before, touched(rested, lines(cb, d.classes), changed, d.turn))
		d.turn++
	}
	d.heeds(before, changed, d.answers)
	return change.Files
}

// anew gives what a new session finds.
func (d *declared) anew() map[string]string {
	d.Helper()
	if maps.Equal(d.now, d.written) {
		return d.clean
	}
	_, s := openDeclaring(d, d.cfg)
	for path, src := range d.written {
		now, there := d.now[path]
		var err error
		switch {
		case !there:
			_, err = s.Remove(path)
		case now != src:
			_, err = s.Set(path, now)
		}
		if err != nil {
			d.Fatal(err)
		}
	}
	found := map[string]string{}
	seenWhole(d, d.dir, s, s.Files(), found)
	return found
}

func (d *declared) check(seed int, what string, named []string) {
	d.Helper()
	found := d.anew()
	for _, path := range slices.Sorted(maps.Keys(found)) {
		if d.found[path] != found[path] {
			d.Fatalf(errStale, seed, what, codextest.Rel(d, d.dir, path), slices.Contains(named, path), d.found[path], found[path])
		}
	}
}

func (d *declared) path(file string) string { return filepath.Join(d.dir, sources, file) }

func (d *declared) edit(e textEdit) (named []string, applied bool) {
	d.Helper()
	path := d.path(e.file)
	src, ok := e.apply(d.now[path])
	if !ok {
		return nil, false
	}
	return d.set(path, src), true
}

// Each edit is taken back, so that all are made to what was written.
func TestAChangedDeclarationNamesWhoAskedForIt(t *testing.T) {
	for _, c := range [...]struct {
		reached string
		cfg     analyzer.Config
		shares  int
	}{
		{declaringReached, provingConfig(), 1},
		{declaringStated, declaredConfig(), askedShares},
	} {
		t.Run(c.reached, func(t *testing.T) {
			t.Parallel()
			d := newDeclared(t, c.cfg, c.shares, 0)
			d.again = askedWhereTouched
			var lines []string
			for _, e := range textEdits(t) {
				files, applied := d.edit(e)
				if !applied {
					t.Fatalf(errNoText, e.file, e.before, e.after)
				}
				what := fmt.Sprintf(lineReplaced, e.file, e.before, e.after, named(t, d.dir, files, d.s.Files()))
				lines = append(lines, what)
				d.check(0, what, files)
				path := d.path(e.file)
				d.check(0, what, d.set(path, d.written[path]))
			}
			golden.Check(t, c.reached, strings.Join(lines, token.TextNewline))
		})
	}
}

// The edits stay, so that each meets what others left.
func TestChangedDeclarationsInAnyOrderFindWhatANewSessionDoes(t *testing.T) {
	edits, asPsalm := textEdits(t), provingConfig()
	asPsalm.EnablePsalmRules()
	for seed, cfg := range []analyzer.Config{inferringConfig(), provingConfig(), asPsalm, declaredConfig()} {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			t.Parallel()
			random := rand.New(rand.NewPCG(uint64(seed), uint64(seed)))
			d := newDeclared(t, cfg, askedShares, seed)
			for range declaringSteps {
				e := edits[random.IntN(len(edits))]
				path := d.path(e.file)
				_, there := d.now[path]
				switch {
				case !there:
					d.check(seed, stepAdded, d.set(path, d.written[path]))
				case random.IntN(removedEvery) == 0:
					d.check(seed, stepRemoved, d.set(path, token.TextNone))
				default:
					if files, applied := d.edit(e); applied {
						d.check(seed, e.file+separator+e.after, files)
					}
				}
			}
		})
	}
}
