// Package features finds the tests in .feature files for the runners that take them.
package features

import (
	"path/filepath"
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
)

// Paths gives the feature files of a project, without those of what it has installed.
func Paths(p plugins.Project) ([]string, error) {
	var found []string
	dir, vendor := p.Autoload.Dir(), p.Autoload.VendorDir()
	err := hostfs.Walk(p.Host.FS, dir, func(abs string, isDir bool) bool {
		name := hostfs.Name(abs)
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

// Find adds the tests of the file, whose IDs the runner makes.
func (f *File) Find(dst *tests.Table, id func(gherkin.Run) tests.ID) {
	for run := range f.Runs() {
		scenario := f.Scenarios[run.Scenario]
		test := tests.Test{ID: id(run), File: f.Path, Span: f.Span(run), Title: scenario.Title, Kind: tests.KindScenario}
		for tag := range f.TagsOf(scenario) {
			test.Groups = append(test.Groups, tag.Name)
		}
		if run.Row >= 0 {
			for _, tag := range f.Tags[f.Rows[run.Row].Tags.From:f.Rows[run.Row].Tags.To] {
				test.Groups = append(test.Groups, tag.Name)
			}
		}
		dst.Tests = append(dst.Tests, test)
	}
}
