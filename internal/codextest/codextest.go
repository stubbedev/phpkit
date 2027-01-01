package codextest

import (
	"io/fs"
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
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	sourceGlob = "*.php"
	errNoFiles = "no PHP files in %s"
	errNotRead = "%s is not among the files read"
)

type File struct {
	Path  string
	Src   string
	Tree  *ast.File
	Names *names.Table
	Scan  *codex.File
}

func (f File) Input() analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
}

func Loader(tb testing.TB, files []File) func(path string) analyzer.Input {
	inputs := inputsOf(files)
	return func(path string) analyzer.Input {
		in, ok := inputs[path]
		if !ok {
			tb.Fatalf(errNotRead, path)
		}
		return in
	}
}

// SessionLoader is Loader for files among others that are not analysed, which a session
// keeps from inference.
func SessionLoader(files []File) func(path string) analyzer.Input {
	inputs := inputsOf(files)
	return func(path string) analyzer.Input { return inputs[path] }
}

func inputsOf(files []File) map[string]analyzer.Input {
	inputs := make(map[string]analyzer.Input, len(files))
	for _, f := range files {
		inputs[f.Scan.Path()] = f.Input()
	}
	return inputs
}

type Builder struct {
	Index    *project.Index
	Codebase *codex.Codebase
	// Edit changes what Read reads, if set.
	Edit    func(src string) string
	tb      testing.TB
	version token.Version
}

func NewBuilder(tb testing.TB, autoload *composer.Autoload, version token.Version) *Builder {
	index := project.New(autoload, version)
	return &Builder{Index: index, Codebase: codex.New(index, version), tb: tb, version: version}
}

func (b *Builder) Add(path, src string) File {
	b.tb.Helper()
	f := b.parse(path, src)
	b.tb.Cleanup(func() { closeTree(b.tb, f.Tree) })
	return f
}

func (b *Builder) Declare(path, src string) {
	b.tb.Helper()
	closeTree(b.tb, b.parse(path, src).Tree)
}

func (b *Builder) Read(paths []string, analysed func(path string) bool) []File {
	b.tb.Helper()
	var files []File
	for _, path := range paths {
		data, err := os.ReadFile(path) //nolint:gosec
		if err != nil {
			b.tb.Fatal(err)
		}
		src := string(data)
		if b.Edit != nil {
			src = b.Edit(src)
		}
		if !analysed(path) {
			b.Declare(path, src)
			continue
		}
		files = append(files, b.Add(path, src))
	}
	return files
}

func (b *Builder) parse(path, src string) File {
	b.tb.Helper()
	tree, err := parser.Parse(src, b.version)
	if err != nil {
		b.tb.Fatal(err)
	}
	resolved := names.Resolve(tree, src)
	table := symbols.BuildHeads(tree, src, resolved)
	b.Index.Set(path, table)
	scan := codex.Scan(path, tree, src, resolved, table)
	b.Codebase.Set(path, scan)
	return File{Path: path, Src: src, Tree: tree, Names: resolved, Scan: scan}
}

func Load(tb testing.TB, dir string) (*codex.Codebase, []File) {
	tb.Helper()
	return LoadAt(tb, dir, token.Latest)
}

func LoadAt(tb testing.TB, dir string, version token.Version) (*codex.Codebase, []File) {
	tb.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, sourceGlob))
	if err != nil || len(paths) == 0 {
		tb.Fatalf(errNoFiles, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		tb.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			tb.Error(err)
		}
	}()
	b := NewBuilder(tb, nil, version)
	files := make([]File, 0, len(paths))
	for _, path := range paths {
		src, err := root.ReadFile(filepath.Base(path))
		if err != nil {
			tb.Fatal(err)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			tb.Fatal(err)
		}
		f := b.Add(abs, string(src))
		f.Path = path
		files = append(files, f)
	}
	return b.Codebase, files
}

type Project struct {
	plugins.Project
	Root string
}

func Composer(tb testing.TB, dir string) Project {
	tb.Helper()
	root, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	read, err := plugins.Read(project.Root{Host: composertest.Host(tb, hostfs.OS()), Dir: root, Version: token.Latest})
	if err != nil {
		tb.Fatal(err)
	}
	return Project{Project: read, Root: root}
}

func (p Project) Load(tb testing.TB, version token.Version, dirs []string, files ...string) (*codex.Codebase, []File) {
	tb.Helper()
	return p.LoadEdited(tb, version, nil, dirs, files...)
}

// LoadEdited is Load for the sources as edit changes them.
func (p Project) LoadEdited(tb testing.TB, version token.Version, edit func(src string) string, dirs []string, files ...string) (*codex.Codebase, []File) {
	tb.Helper()
	analysed := make(map[string]bool, len(files))
	for _, path := range files {
		analysed[path] = true
	}
	for _, dir := range dirs {
		for _, path := range Sources(tb, filepath.Join(p.Root, dir)) {
			analysed[path] = true
		}
	}
	sources := slices.Concat(p.Sources, files)
	for path := range analysed {
		sources = append(sources, path)
	}
	slices.Sort(sources)
	b := NewBuilder(tb, p.Autoload, version)
	b.Edit = edit
	return b.Codebase, b.Read(slices.Compact(sources), func(path string) bool { return analysed[path] })
}

func Sources(tb testing.TB, dir string) []string {
	tb.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
			out = append(out, path)
		}
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func closeTree(tb testing.TB, tree *ast.File) {
	tb.Helper()
	if err := tree.Close(); err != nil {
		tb.Error(err)
	}
}

func SlashPaths(text string, paths ...string) string {
	for _, p := range paths {
		text = strings.ReplaceAll(text, p, filepath.ToSlash(p))
	}
	return text
}
