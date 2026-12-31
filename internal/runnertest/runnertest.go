// Package runnertest reads the tests of a project in testdata and writes them down.
package runnertest

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	lineTest       = "%s %s at %s\n"
	lineTitle      = "  title %s\n"
	lineFilter     = "  filter %s\n"
	lineBase       = "  base %s\n"
	lineData       = "  data %s %s at %s\n"
	lineGroups     = "  groups %s\n"
	lineNeed       = "  needs %s\n"
	lineTarget     = "  %s %s %s\n"
	lineNothing    = "  covers nothing\n"
	lineHook       = "%s %s at %s%s\n"
	lineWithin     = " within %s"
	lineUnread     = "unread %s at %s\n"
	placeForm      = "%s:%d"
	listSeparator  = ", "
	nowhere        = "nowhere"
	lineSettings   = "settings %s\nbootstrap %s\n"
	lineSuite      = "suite %s\n"
	lineSource     = "source\n"
	lineCache      = "cache %s\n"
	linePattern    = "  %s %s %q %q %s\n"
	wordIn, wordNo = "include", "exclude"
	errRunners     = "%s has %d runners of tests"
	errUnlisted    = "%s is found, but the runner does not list it"
	errUnfound     = "the runner lists %s, which is not found"
	errAlone       = "%s alone has\n%v\nwant\n%v"
	errChoice      = "%q is no choice"
	lineChoice     = "%s\n"
	lineCommand    = "  %s\n"
	lineArg        = "    %q\n"
	lineAll        = "every test\n"
	lineBesides    = "    and those of %s\n"
	onlyFields     = 7
	versionMark    = "="
	errID          = "%s does not read as the ID of a test"
)

// Project is a project of testdata that a session has open.
type Project struct {
	Dir     string
	Session *session.Session
}

func Open(tb testing.TB, dir string, use ...plugins.Plugin) Project {
	tb.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	for i := range use {
		use[i] = use[i].Always()
	}
	s, err := session.Open(project.Root{Host: composer.OSHost(), Dir: abs, Version: token.Latest}, analyzer.Configure(analyzer.DefaultLevel), use...)
	if err != nil {
		tb.Fatal(err)
	}
	return Project{Dir: abs, Session: s}
}

// Tests gives the tests of a project that one runner is for.
func (p Project) Tests(tb testing.TB) (tests.Runner, tests.Table) {
	tb.Helper()
	var runner tests.Runner
	var table tests.Table
	count := 0
	if err := p.Session.Tests(func(by tests.Runner, found tests.Table) { runner, table, count = by, found, count+1 }); err != nil {
		tb.Fatal(err)
	}
	if count != 1 {
		tb.Fatalf(errRunners, p.Dir, count)
	}
	return runner, table
}

// CheckFiles compares the tests of each file, asked for alone, with those found in the project.
func (p Project) CheckFiles(t *testing.T) {
	t.Helper()
	_, found := p.Tests(t)
	in := map[string][]tests.Test{}
	for _, test := range found.Tests {
		in[test.In] = append(in[test.In], test)
	}
	for path, want := range in {
		if err := p.Session.TestsIn(path, func(_ tests.Runner, alone tests.Table) {
			if !reflect.DeepEqual(alone.Tests, want) {
				t.Errorf(errAlone, path, alone.Tests, want)
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// Making makes a runner for a project.
type Making func(plugins.Project) tests.Runner

// CheckOnly compares the commands for the choices in a file of testdata with those in the file of
// the wanted ones, with the one for every test at the end. Each line has the name of the choice that it is a part of, the project, the
// packages installed as name=version, and the file, class, name and data of a test.
func CheckOnly(t *testing.T, cases, wanted string, makes Making) {
	t.Helper()
	var b strings.Builder
	chosen := casefile.Fixed(t, cases, onlyFields)
	for len(chosen) > 0 {
		first := chosen[0]
		count := 0
		for count < len(chosen) && chosen[count][0] == first[0] {
			count++
		}
		read := makes(Installed(t, first[1], strings.Fields(first[2])...))
		choices := make([]tests.Choice, count)
		for i, c := range chosen[:count] {
			var ok bool
			if choices[i], ok = tests.Choose(c[3], tests.ID{Class: c[4], Name: c[5], Data: c[6]}); !ok {
				t.Fatalf(errChoice, c)
			}
		}
		chosen = chosen[count:]
		fmt.Fprintf(&b, lineChoice, first[0])
		commands, err := read.Only(choices)
		if err != nil {
			fmt.Fprintf(&b, lineCommand, err)
		}
		for _, command := range commands {
			writeCommand(&b, command)
		}
		if len(chosen) > 0 {
			continue
		}
		all, besides := read.All()
		b.WriteString(lineAll)
		writeCommand(&b, all)
		for _, other := range besides {
			fmt.Fprintf(&b, lineBesides, other)
		}
	}
	golden.Check(t, wanted, b.String())
}

func writeCommand(b *strings.Builder, command tests.Command) {
	fmt.Fprintf(b, lineCommand, command.Binary)
	for _, arg := range command.Args {
		fmt.Fprintf(b, lineArg, arg)
	}
}

// Installed reads a project as if it had the packages, each as name=version.
func Installed(tb testing.TB, dir string, packages ...string) plugins.Project {
	tb.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	p, err := plugins.Read(project.Root{Host: composer.OSHost(), Dir: abs, Version: token.Latest})
	if err != nil {
		tb.Fatal(err)
	}
	p.Packages = nil
	for _, field := range packages {
		name, version, _ := strings.Cut(field, versionMark)
		p.Packages = append(p.Packages, composer.Package{Name: name, Version: version})
	}
	return p
}

// Written tells all of a table.
func (p Project) Written(tb testing.TB, runner tests.Runner, table tests.Table) string {
	tb.Helper()
	var b strings.Builder
	for _, t := range table.Tests {
		fmt.Fprintf(&b, lineTest, t.Kind, runner.Write(t.ID), p.place(tb, t.Place))
		if t.Title != t.Name {
			fmt.Fprintf(&b, lineTitle, t.Title)
		}
		if t.Filter != t.ID && t.Filter != (tests.ID{}) {
			fmt.Fprintf(&b, lineFilter, t.Filter.Member())
		}
		fmt.Fprintf(&b, lineBase, t.Base)
		for _, d := range t.Data {
			fmt.Fprintf(&b, lineData, d.Kind, member(d.Class, d.Name), p.place(tb, d.Place))
		}
		if len(t.Groups) > 0 {
			fmt.Fprintf(&b, lineGroups, strings.Join(t.Groups, listSeparator))
		}
		for _, n := range t.Needs {
			fmt.Fprintf(&b, lineNeed, member(n.Class, n.Name))
		}
		for _, to := range t.Targets {
			fmt.Fprintf(&b, lineTarget, to.Use, to.Kind, member(to.Name, to.Method))
		}
		if t.CoversNothing {
			b.WriteString(lineNothing)
		}
	}
	for _, h := range table.Hooks {
		var within string
		if h.Within != (ast.Span{}) {
			within = fmt.Sprintf(lineWithin, p.place(tb, tests.Place{File: h.File, Span: h.Within}))
		}
		fmt.Fprintf(&b, lineHook, h.Kind, member(h.Class, h.Name), p.place(tb, h.Place), within)
	}
	for _, u := range table.Unread {
		fmt.Fprintf(&b, lineUnread, u.Part, p.place(tb, u.Place))
	}
	return b.String()
}

func member(class, name string) string {
	if class == token.TextNone || name == token.TextNone {
		return class + name
	}
	return class + token.TextDoubleColon + name
}

func (p Project) place(tb testing.TB, at tests.Place) string {
	tb.Helper()
	if at.File == token.TextNone {
		return nowhere
	}
	src, err := os.ReadFile(at.File)
	if err != nil {
		tb.Fatal(err)
	}
	line, _ := ast.NewLines(string(src)).Position(at.Span.Start)
	return fmt.Sprintf(placeForm, p.relative(at.File), line+1)
}

func (p Project) relative(path string) string {
	return filepath.ToSlash(strings.TrimPrefix(strings.TrimPrefix(path, p.Dir), string(filepath.Separator)))
}

// Settings tells what a project says to the runner.
func (p Project) Settings(tb testing.TB, runner tests.Runner) string {
	tb.Helper()
	read, err := runner.Settings()
	if err != nil {
		tb.Fatal(err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, lineSettings, p.relative(read.File), p.relative(read.Bootstrap))
	for _, suite := range read.Suites {
		fmt.Fprintf(&b, lineSuite, suite.Name)
		p.selection(&b, suite.Selection)
	}
	b.WriteString(lineSource)
	p.selection(&b, read.Source)
	for _, path := range read.Cache {
		fmt.Fprintf(&b, lineCache, p.relative(path))
	}
	return b.String()
}

func (p Project) selection(b *strings.Builder, chosen tests.Selection) {
	for _, in := range chosen.Include {
		fmt.Fprintf(b, linePattern, wordIn, p.relative(in.Path), in.Prefix, in.Suffix, strings.Join(in.Groups, listSeparator))
	}
	for _, out := range chosen.Exclude {
		fmt.Fprintf(b, linePattern, wordNo, p.relative(out.Path), out.Prefix, out.Suffix, strings.Join(out.Groups, listSeparator))
	}
}

// CheckListed compares the tests of a project with those that the runner itself lists in a file.
func (p Project) CheckListed(t *testing.T, path string) {
	t.Helper()
	runner, found := p.Tests(t)
	listed, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	runs := map[string]bool{}
	for line := range strings.Lines(string(listed)) {
		line = strings.TrimSuffix(line, token.TextNewline)
		id, ok := runner.Read(line)
		if !ok {
			t.Errorf(errID, line)
		}
		runs[runner.Write(id.Whole())] = true
	}
	for _, test := range found.Tests {
		id := runner.Write(test.ID)
		if !runs[id] {
			t.Errorf(errUnlisted, id)
		}
		delete(runs, id)
	}
	for id := range runs {
		t.Errorf(errUnfound, id)
	}
}
