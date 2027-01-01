package all_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const errUnasked = "%s: %d of the %d things that the analysis asks are not noted after that of other files"

// asking analyses files as a session does, each with the asks of its own.
type asking struct {
	cb     *codex.Codebase
	extend plugins.Extend
	config analyzer.Config
	files  map[string]session.Inspection
}

// asks gives what analysing each of the files in turn notes for it.
func (a asking) asks(paths []string) map[string]map[uint32]struct{} {
	inputs := make(map[string]analyzer.Input, len(a.files))
	for path, seen := range a.files {
		inputs[path] = analyzer.Input{Tree: seen.Tree, Src: seen.Src, Names: seen.Names, Scan: seen.Scan, Asks: analyzer.NewFileAsks()}
	}
	cfg := a.config
	cfg.Extended, cfg.Inferences = codex.NewAsks(), analyzer.NewInferences()
	cfg.Asked = func(analyzer.Asked) {}
	cfg.Load = func(path string) analyzer.Input { return inputs[path] }
	cfg.Extenders = []analyzer.Extender{a.extend(a.cb.View(cfg.Extended))}
	by := analyzer.New(a.cb, cfg)
	noted := make(map[string]map[uint32]struct{}, len(paths))
	for _, path := range paths {
		by.Inspect(inputs[path], types.NewArena())
		noted[path] = asksOf(cfg.Extended, inputs[path].Asks[analyzer.Analysis])
	}
	return noted
}

func asksOf(asks ...*codex.Asks) map[uint32]struct{} {
	found := map[uint32]struct{}{}
	for len(asks) > 0 {
		one := asks[0]
		asks = append(asks[1:], one.Shared()...)
		for _, ask := range one.Own() {
			found[ask] = struct{}{}
		}
	}
	return found
}

// TestPluginsTellEveryFileWhatTheirAnswersRestOn has each file note the same when an analyzer comes to
// it with all that it keeps of other files as when it is the first one.
func TestPluginsTellEveryFileWhatTheirAnswersRestOn(t *testing.T) {
	t.Parallel()
	for _, f := range fixtures(t) {
		t.Run(f.golden, func(t *testing.T) {
			t.Parallel()
			root := f.root(t)
			var extend plugins.Extend
			p := withoutNameChecks(f.plugin)
			discover := p.Discover
			p.Discover = func(of plugins.Project) (plugins.Facts, error) {
				facts, err := discover(of)
				extend = facts.Extend
				return facts, err
			}
			s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: token.Latest}, f.config(root), p.Always())
			if err != nil {
				t.Fatal(err)
			}
			a := asking{extend: extend, config: f.config(root), files: map[string]session.Inspection{}}
			for _, path := range s.Files() {
				if a.files[path], err = s.Inspect(path); err != nil {
					t.Fatal(err)
				}
			}
			s.Read(func(in session.Declarations) { a.cb = in.(*codex.Codebase) })
			paths := s.Files()
			after := a.asks(paths)
			slices.Reverse(paths)
			before := a.asks(paths)
			for _, path := range paths {
				alone := a.asks([]string{path})[path]
				for _, noted := range [...]map[uint32]struct{}{after[path], before[path]} {
					missing := maps.Clone(alone)
					maps.DeleteFunc(missing, func(ask uint32, _ struct{}) bool { _, held := noted[ask]; return held })
					if len(missing) > 0 {
						t.Errorf(errUnasked, path, len(missing), len(alone))
					}
				}
			}
		})
	}
}
