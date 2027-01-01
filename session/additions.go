package session

import (
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

type additions struct {
	declared  []plugins.Source
	aliases   []string
	sources   []string
	loadOrder []string
	classes   []func(*project.Index) project.ClassSource
	extend    []plugins.Extend
	names     []naming.Names
	templates plugins.Templates
	calls     []calling.Rules
	runners   []tests.Runner
	// environment are the patterns of plugins.Facts.
	environment []string
	told        map[codex.Fact]uint64
}

func combine(sources []string, found []plugins.Facts) additions {
	out := additions{sources: sources, told: map[codex.Fact]uint64{}}
	var excludes, further []string
	for _, facts := range found {
		out.declared = append(out.declared, facts.Declared...)
		out.aliases = append(out.aliases, facts.Aliases...)
		out.loadOrder = append(out.loadOrder, facts.LoadOrder...)
		further = append(further, facts.Sources...)
		excludes = append(excludes, facts.Excludes...)
		out.names = append(out.names, facts.Names)
		out.environment = append(out.environment, facts.Environment...)
		out.calls = append(out.calls, facts.Calls)
		out.templates = append(out.templates, facts.Templates...)
		for _, t := range facts.Templates {
			further = append(further, t.Files...)
		}
		for fact, sum := range facts.Told {
			out.told[fact] += sum
		}
		if facts.Classes != nil {
			out.classes = append(out.classes, facts.Classes)
		}
		if facts.Tests != nil {
			out.runners = append(out.runners, facts.Tests)
		}
		if facts.Extend != nil {
			out.extend = append(out.extend, facts.Extend)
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
	return out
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

// factsAnew gives the facts of which one has another sum than in the other, or none.
func factsAnew(was, is map[codex.Fact]uint64) (facts []codex.Fact) {
	for fact, sum := range is {
		if before, known := was[fact]; !known || before != sum {
			facts = append(facts, fact)
		}
	}
	for fact := range was {
		if _, known := is[fact]; !known {
			facts = append(facts, fact)
		}
	}
	return facts
}
