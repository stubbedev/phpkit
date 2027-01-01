package changes_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/changes"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/countingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/scripts"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	shop         = "testdata/shop"
	beforeDir    = "before"
	afterDir     = "after"
	shopGolden   = "testdata/shop.txt"
	shopReversed = "testdata/shopreversed.txt"
	lineAdded    = "added %s\n"
	lineRemoved  = "removed %s\n"
	lineChanged  = "%s of %s"
	lineWas      = ", which was %s"
	lineMember   = "%v %s%s at %s:%d-%d"
	lineFile     = "the code of %s"
	classMark    = token.TextDoubleColon

	affectedDir    = "testdata/affected"
	affectedGolden = "testdata/affected.txt"
	// affectedRounds is for the constants that changed, and for those that are made of them.
	affectedRounds = 2
	lineCode       = "%v %s %s in %s"
	lineEffect     = "\t%v: %s\n"

	configuredDir    = "testdata/configured"
	configuredGolden = "testdata/configured.txt"
	lineConfigured   = "%s known %t\n"
	lineCall         = "\t%s %s %s: %s\n"
	callAdded        = "added"
	callRemoved      = "removed"
	callKept         = "kept"

	malformedDiffs = "malformed.txt"
	diffs          = "diffs.txt"
	gitStrip       = 1
	errRestored    = "got %q, want %q"
	errMalformed   = "%q gives %v, want %s"
)

// sourcesIn reads the files of a directory under their paths in it.
func sourcesIn(t *testing.T, dir string) []plugins.Source {
	t.Helper()
	var sources []plugins.Source
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		sources = append(sources, plugins.Source{Path: filepath.ToSlash(name), Src: string(src)})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return sources
}

func written(m changes.Member, in []plugins.Source) string {
	if m.Symbol == (session.Symbol{}) {
		return fmt.Sprintf(lineFile, m.Path)
	}
	class := m.Symbol.Class
	if class != token.TextNone {
		class += classMark
	}
	at := slices.IndexFunc(in, func(s plugins.Source) bool { return s.Path == m.Path })
	lines := ast.NewLines(in[at].Src)
	first, _ := lines.Position(m.Span.Start)
	last, _ := lines.Position(m.Span.End)
	return fmt.Sprintf(lineMember, m.Symbol.Kind, class, m.Symbol.Name, m.Path, first+1, last+1)
}

func report(t *testing.T, before, after []plugins.Source) string {
	t.Helper()
	found, err := changes.Of(changes.Pair(before, after), nil, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, c := range found {
		switch {
		case c.Added():
			fmt.Fprintf(&b, lineAdded, written(c.After, after))
		case c.Removed():
			fmt.Fprintf(&b, lineRemoved, written(c.Before, before))
		default:
			fmt.Fprintf(&b, lineChanged, c.Parts, written(c.After, after))
			if c.Parts&(changes.Name|changes.Place) != 0 {
				fmt.Fprintf(&b, lineWas, written(c.Before, before))
			}
			b.WriteString(token.TextNewline)
		}
	}
	return b.String()
}

func TestMembersThatDiffer(t *testing.T) {
	before, after := sourcesIn(t, filepath.Join(shop, beforeDir)), sourcesIn(t, filepath.Join(shop, afterDir))
	golden.Check(t, shopGolden, report(t, before, after))
	golden.Check(t, shopReversed, report(t, after, before))
	if same := report(t, before, before); same != token.TextNone {
		t.Error(same)
	}
}

func TestADiffGivesTheTextFromBefore(t *testing.T) {
	const fields = 4
	for _, c := range casefile.Fixed(t, diffs, fields) {
		diff, now, path, want := c[0], c[1], c[2], c[3]
		patches, err := changes.ParseDiff(diff, gitStrip)
		if err != nil {
			t.Error(err)
			continue
		}
		files, err := changes.Files(patches, func(string) (string, error) {
			if now == token.TextNone {
				return now, fs.ErrNotExist
			}
			return now, nil
		})
		got := token.TextNone
		switch {
		case err != nil:
			got = err.Error()
		case len(files) > 0 && files[0].Before != nil:
			got = files[0].Before.Src
			if files[0].Before.Path != path {
				t.Errorf(errRestored, files[0].Before.Path, path)
			}
		}
		if got != want {
			t.Errorf(errRestored, got, want)
		}
	}
}

func TestAMalformedDiffIsRefused(t *testing.T) {
	for _, c := range casefile.Fixed(t, malformedDiffs, 2) {
		if _, err := changes.ParseDiff(c[0], gitStrip); err == nil || err.Error() != c[1] {
			t.Errorf(errMalformed, c[0], err, c[1])
		}
	}
}

func open(t *testing.T, dir string, set ...plugins.Plugin) (string, *session.Session) {
	t.Helper()
	root, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}, analyzer.Configure(analyzer.DefaultLevel), set...)
	if err != nil {
		t.Fatal(err)
	}
	return root, s
}

func nameOf(root string, code session.Code) string {
	path := filepath.ToSlash(strings.TrimPrefix(code.Path, root+string(filepath.Separator)))
	return strings.TrimSpace(fmt.Sprintf(lineCode, code.Symbol.Kind, code.Symbol.Class, code.Symbol.Name, path))
}

func TestWhatConfigurationRuns(t *testing.T) {
	root, s := open(t, filepath.Join(configuredDir, afterDir), scripts.Plugin(), symfony.Plugin().Always())
	var sides [2][]plugins.Source
	for i, dir := range [...]string{beforeDir, afterDir} {
		sides[i] = sourcesIn(t, filepath.Join(configuredDir, dir))
		for at := range sides[i] {
			sides[i][at].Path = filepath.Join(root, filepath.FromSlash(sides[i][at].Path))
		}
	}
	found, err := changes.Configured(s, changes.Pair(sides[0], sides[1]), nil)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, c := range found {
		fmt.Fprintf(&b, lineConfigured, filepath.ToSlash(strings.TrimPrefix(c.Path, root+string(filepath.Separator))), c.Known)
		for _, side := range [...]struct {
			what  string
			calls []session.Call
		}{{callAdded, c.Added}, {callRemoved, c.Removed}, {callKept, c.Kept}} {
			for _, call := range side.calls {
				fmt.Fprintf(&b, lineCall, side.what, call.Kind, call.On, nameOf(root, call.Runs))
			}
		}
	}
	golden.Check(t, configuredGolden, b.String())
}

func TestWhatTakesFromAChange(t *testing.T) {
	var analyses countingtest.Analyses
	root, s := open(t, filepath.Join(affectedDir, afterDir), analyses.Plugin())
	before, after := sourcesIn(t, filepath.Join(affectedDir, beforeDir)), sourcesIn(t, filepath.Join(affectedDir, afterDir))
	found, err := changes.Of(changes.Pair(before, after), nil, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	effects, err := changes.Affected(t.Context(), s, found)
	if err != nil {
		t.Fatal(err)
	}
	analyses.AtMost(t, affectedRounds)
	var b strings.Builder
	for i, c := range found {
		b.WriteString(nameOf(root, c.Now().Code) + token.TextNewline)
		for _, e := range effects {
			if e.Of == i {
				fmt.Fprintf(&b, lineEffect, e.Taking, nameOf(root, e.Code))
			}
		}
	}
	golden.Check(t, affectedGolden, b.String())
}
