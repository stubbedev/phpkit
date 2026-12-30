package style_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/format/style"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	projects     = "testdata"
	projectCases = "projects.txt"
	written      = "testdata/written.txt"
	lineProject  = "%s as %s: %s\n"
	lineFile     = "  %s\n"
	errChosen    = "%s: %v, want %v"
	errName      = "%q: %v, %v"
	errUnread    = "%q is a formatter"
	unknownName  = "prettier"
)

func TestTools(t *testing.T) {
	var out strings.Builder
	host := composertest.Host(t, hostfs.OS())
	for _, c := range casefile.Fixed(t, projectCases, 3) {
		dir, err := filepath.Abs(filepath.Join(projects, c[0]))
		if err != nil {
			t.Fatal(err)
		}
		autoload, err := composer.Load(host, dir)
		if err != nil {
			t.Fatal(err)
		}
		var chosen, want style.Formatter
		if err := errors.Join(chosen.UnmarshalText([]byte(c[1])), want.UnmarshalText([]byte(c[2]))); err != nil {
			t.Fatal(err)
		}
		p := style.Project{FS: host.FS, Autoload: autoload, Version: token.Latest}
		tool, err := style.Load(p, chosen)
		if err != nil {
			t.Fatal(err)
		}
		if tool.Formatter != want {
			t.Errorf(errChosen, c[0], tool.Formatter, want)
		}
		paths, err := tool.Files(p)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineProject, c[0], chosen, tool.Formatter)
		for _, path := range paths {
			src, err := hostfs.ReadString(host.FS, path)
			if err != nil {
				t.Fatal(err)
			}
			after, err := tool.Format(path, src)
			if err != nil {
				t.Fatal(err)
			}
			file, _ := hostfs.Within(dir, path)
			fmt.Fprintf(&out, lineFile, filepath.ToSlash(file))
			out.WriteString(after)
		}
	}
	golden.Check(t, written, out.String())
}

func TestNames(t *testing.T) {
	for _, f := range []style.Formatter{style.Auto, style.Pint, style.Mago, style.None} {
		var got style.Formatter
		text, err := f.MarshalText()
		if err := errors.Join(err, got.UnmarshalText(text)); err != nil || got != f {
			t.Errorf(errName, text, got, err)
		}
	}
	var got style.Formatter
	if err := got.UnmarshalText([]byte(unknownName)); !errors.Is(err, style.ErrFormatter) {
		t.Errorf(errUnread, unknownName)
	}
}
