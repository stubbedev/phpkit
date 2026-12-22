package session

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

// Discovery is what a Framework reads a project from. Packages is empty when
// Composer has installed nothing.
type Discovery struct {
	Host     composer.Host
	Autoload *composer.Autoload
	Packages []composer.Package
	Sources  []string
	Version  token.Version
}

// Framework reads what a framework adds to a project, once, before the project
// is indexed. A framework the project does not use returns no Facts.
type Framework func(Discovery) (Facts, error)

// Facts is what a framework adds to a project. Every field is optional.
type Facts struct {
	// Declared are sources no file on disk holds, such as facade aliases.
	Declared []Source
	// Sources are further files to index.
	Sources []string
	// Excludes are files and directories to leave out.
	Excludes []string
	// LoadOrder lists the scripts project.Index.SetLoadOrder takes.
	LoadOrder []string
	// Classes serves the classes project.Index.SupplyClasses takes.
	Classes func(*project.Index) project.ClassSource
	// Plugin is asked for the analyzer plugin again after every update, and
	// must not change the codebase.
	Plugin func(*codex.Codebase) analyzer.Plugin
}

type Source struct {
	Path, Src string
}

type additions struct {
	declared  []Source
	sources   []string
	loadOrder []string
	classes   []func(*project.Index) project.ClassSource
	plugins   []func(*codex.Codebase) analyzer.Plugin
}

func discover(d Discovery, frameworks []Framework) (additions, error) {
	out := additions{sources: d.Sources}
	var excludes, further []string
	for _, framework := range frameworks {
		facts, err := framework(d)
		if err != nil {
			return additions{}, err
		}
		out.declared = append(out.declared, facts.Declared...)
		out.loadOrder = append(out.loadOrder, facts.LoadOrder...)
		further = append(further, facts.Sources...)
		excludes = append(excludes, facts.Excludes...)
		if facts.Classes != nil {
			out.classes = append(out.classes, facts.Classes)
		}
		if facts.Plugin != nil {
			out.plugins = append(out.plugins, facts.Plugin)
		}
	}
	if len(further) > 0 {
		out.sources = slices.Concat(out.sources, further)
		slices.Sort(out.sources)
		out.sources = slices.Compact(out.sources)
	}
	if len(excludes) > 0 {
		out.sources = slices.DeleteFunc(slices.Clone(out.sources), func(path string) bool {
			return slices.ContainsFunc(excludes, func(dir string) bool {
				_, within := hostfs.Within(dir, path)
				return within || hostfs.Same(dir, path)
			})
		})
	}
	return out, nil
}

func (a additions) classSource(index *project.Index) project.ClassSource {
	served := make([]project.ClassSource, len(a.classes))
	for i, classes := range a.classes {
		served[i] = classes(index)
	}
	return func(name string) (string, string, bool) {
		for _, class := range served {
			if path, src, ok := class(name); ok {
				return path, src, true
			}
		}
		return token.TextNone, token.TextNone, false
	}
}
