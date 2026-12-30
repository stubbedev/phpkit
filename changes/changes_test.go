package changes_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/changes"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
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
