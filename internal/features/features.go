// Package features finds the tests in .feature files for the runners that take them.
package features

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/gherkin"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/tests"
)

const (
	hidden      = "."
	nodeModules = "node_modules"
	lineMark    = ":"
)

// Paths gives the feature files of a project, without those of what it has installed.
func Paths(p plugins.Project) ([]string, error) {
	var found []string
	dir, vendor := p.Autoload.Dir(), p.Autoload.VendorDir()
	err := hostfs.Walk(p.Host.FS, dir, func(abs string, isDir bool) bool {
		name := filepath.Base(abs)
		if isDir {
			return abs == dir || abs != vendor && name != nodeModules && !strings.HasPrefix(name, hidden)
		}
		if strings.HasSuffix(name, gherkin.Extension) {
			found = append(found, strings.Clone(abs))
		}
		return true
	})
	return found, err
}

// Is reports whether a path is that of a feature file.
func Is(path string) bool { return filepath.Ext(path) == gherkin.Extension }

// File is a feature file that was read.
type File struct {
	gherkin.Document
	Path, Src string
}

func Read(p plugins.Project, path string) (File, error) {
	src, err := hostfs.ReadString(p.Host.FS, path)
	if err != nil {
		return File{}, hostfs.ReadError(path, err)
	}
	return File{Document: gherkin.Parse(src), Path: path, Src: src}, nil
}

// Span is where a run is written: the scenario, or the row of an outline.
func (f *File) Span(run gherkin.Run) ast.Span {
	if run.Row >= 0 {
		return f.Rows[run.Row].Span
	}
	return f.Scenarios[run.Scenario].Span
}

// Lines knows a scenario by the path of its file, from the directory of the project, and its line.
// The line of an outline is that of the row it runs with.
type Lines struct{ Project plugins.Project }

func (l Lines) Write(id tests.ID) string { return AtLine(id.Class, id.Name) }

// AtLine gives a line of a file as the runners take it.
func AtLine(path, line string) string { return path + lineMark + line }

// Read takes what Write gives, and the same with a path from the root.
func (l Lines) Read(written string) (tests.ID, bool) {
	at := strings.LastIndex(written, lineMark)
	if at < 0 || !Is(written[:at]) {
		return tests.ID{}, false
	}
	line := written[at+len(lineMark):]
	if number, err := strconv.Atoi(line); err != nil || number <= 0 {
		return tests.ID{}, false
	}
	return tests.ID{Class: Relative(l.Project, written[:at]), Name: line}, true
}

// Find adds the tests of the file at a path. A row has the tags of its table as well.
func (l Lines) Find(dst *tests.Table, path string) error {
	file, err := Read(l.Project, path)
	if err != nil {
		return err
	}
	lines := ast.NewLines(file.Src)
	class := Relative(l.Project, path)
	file.Find(dst, func(test *tests.Test, run gherkin.Run) {
		line, _ := lines.Position(test.Span.Start)
		test.ID = tests.ID{Class: class, Name: strconv.Itoa(line + 1)}
		if run.Row >= 0 {
			own := file.Rows[run.Row].Tags
			for _, tag := range file.Tags[own.From:own.To] {
				test.Groups = append(test.Groups, tag.Name)
			}
		}
	})
	return nil
}

// Relative gives a path as it is from the directory of the project.
func Relative(p plugins.Project, path string) string {
	if below, ok := strings.CutPrefix(path, p.Autoload.Dir()+string(filepath.Separator)); ok {
		path = below
	}
	return filepath.ToSlash(path)
}

// Find adds the tests of the file. The runner gives each its ID, and may say more of it.
func (f *File) Find(dst *tests.Table, complete func(*tests.Test, gherkin.Run)) {
	for run := range f.Runs() {
		scenario := f.Scenarios[run.Scenario]
		test := tests.Test{File: f.Path, Span: f.Span(run), Title: scenario.Title, Kind: tests.KindScenario}
		for tag := range f.TagsOf(scenario) {
			test.Groups = append(test.Groups, tag.Name)
		}
		complete(&test, run)
		dst.Tests = append(dst.Tests, test)
	}
}
