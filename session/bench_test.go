package session_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	corpusPaths  = "../internal/difftest/testdata/paths.txt"
	benchWired   = "handwired"
	benchSession = "session"
	benchInspect = "inspect"
	benchVersion = token.PHP84
	updatedFile  = "vendor/laravel/framework/src/Illuminate/Support/Str.php"
	completedIn  = "vendor/laravel/framework/src/Illuminate/Support/Optional.php"
	completedAt  = "        return "
	completed    = "str"
	msgNoCorpus  = "the corpus is not installed (just corpus)"
)

type corpus struct {
	project  project.Root
	analysed func(path string) bool
}

func openCorpus(b *testing.B) corpus {
	b.Helper()
	if _, err := os.Stat(phpref.VendorDir()); err != nil {
		b.Skip(msgNoCorpus)
	}
	listed, err := os.ReadFile(corpusPaths)
	if err != nil {
		b.Fatal(err)
	}
	root := phpref.CorpusDir()
	dirs := strings.Fields(string(listed))
	return corpus{
		project: project.Root{Host: composertest.Host(b, hostfs.OS()), Dir: root, Version: benchVersion},
		analysed: func(path string) bool {
			rel, ok := hostfs.Within(root, path)
			return ok && slices.ContainsFunc(dirs, func(dir string) bool {
				_, within := hostfs.Within(dir, rel)
				return within
			})
		},
	}
}

func (c corpus) config() analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Analysed = c.analysed
	return cfg
}

type wired struct {
	index  *project.Index
	cb     *codex.Codebase
	inputs map[string]analyzer.Input
	a      *analyzer.Analyzer
}

func (w *wired) set(b *testing.B, path, src string) {
	tree, err := parser.Parse(src, benchVersion)
	if err != nil {
		b.Fatal(err)
	}
	resolved := names.Resolve(tree, src)
	table := symbols.BuildHeads(tree, src, resolved)
	w.index.Set(path, table)
	scan := codex.Scan(path, tree, src, resolved, table)
	w.cb.Set(path, scan)
	if old, ok := w.inputs[path]; ok {
		closeTree(b, old.Tree)
	}
	w.inputs[path] = analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}
}

func closeTree(b *testing.B, tree *ast.File) {
	if err := tree.Close(); err != nil {
		b.Fatal(err)
	}
}

func wire(b *testing.B, c corpus) *wired {
	b.Helper()
	autoload, err := composer.Load(c.project.Host, c.project.Dir)
	if err != nil {
		b.Fatal(err)
	}
	sources, err := project.Workspace{FS: c.project.Host.FS, Dir: c.project.Dir, Autoload: autoload}.Sources()
	if err != nil {
		b.Fatal(err)
	}
	index := project.New(autoload, benchVersion)
	w := &wired{index: index, cb: codex.New(index, benchVersion), inputs: map[string]analyzer.Input{}}
	for _, path := range sources {
		src, err := hostfs.ReadString(c.project.Host.FS, path)
		if err != nil {
			b.Fatal(err)
		}
		w.set(b, path, src)
		if !c.analysed(path) {
			closeTree(b, w.inputs[path].Tree)
			delete(w.inputs, path)
		}
	}
	w.a = analyzer.New(w.cb, c.config())
	return w
}

func BenchmarkCheck(b *testing.B) {
	c := openCorpus(b)
	b.Run(benchWired, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			w := wire(b, c)
			for _, in := range w.inputs {
				w.a.File(in)
			}
		}
	})
	b.Run(benchSession, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s, err := session.Open(c.project, c.config())
			if err != nil {
				b.Fatal(err)
			}
			if err := session.Check(b.Context(), s, noIssues, func(string, struct{}) {}); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func issues(b *testing.B, s *session.Session, path string) {
	if err := s.Issues(path, func(string, []analyzer.Issue) {}); err != nil {
		b.Fatal(err)
	}
}

func updated(b *testing.B, c corpus) (string, string) {
	b.Helper()
	path := filepath.Join(c.project.Dir, filepath.FromSlash(updatedFile))
	src, err := hostfs.ReadString(c.project.Host.FS, path)
	if err != nil {
		b.Fatal(err)
	}
	return path, src
}

func BenchmarkUpdate(b *testing.B) {
	c := openCorpus(b)
	path, src := updated(b, c)
	b.Run(benchWired, func(b *testing.B) {
		w := wire(b, c)
		w.a.File(w.inputs[path])
		b.ReportAllocs()
		for b.Loop() {
			w.set(b, path, src)
			w.a.File(w.inputs[path])
		}
	})
	b.Run(benchSession, func(b *testing.B) {
		s, err := session.Open(c.project, c.config())
		if err != nil {
			b.Fatal(err)
		}
		issues(b, s, path)
		b.ReportAllocs()
		for b.Loop() {
			if _, err := s.Set(path, src); err != nil {
				b.Fatal(err)
			}
			issues(b, s, path)
		}
	})
}

func BenchmarkCompletions(b *testing.B) {
	c := openCorpus(b)
	s, err := session.Open(c.project, c.config())
	if err != nil {
		b.Fatal(err)
	}
	path := filepath.Join(c.project.Dir, filepath.FromSlash(completedIn))
	src, err := hostfs.ReadString(c.project.Host.FS, path)
	if err != nil {
		b.Fatal(err)
	}
	at := uint32(strings.Index(src, completedAt) + len(completedAt))
	for _, prefix := range [...]string{token.TextNone, completed} {
		b.Run(prefix, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := s.CompletionsAt(path, at, prefix); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run(benchInspect, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := s.InspectUses(path); err != nil {
				b.Fatal(err)
			}
		}
	})
}
