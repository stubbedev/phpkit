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
	inputs := make(map[string]analyzer.Input, len(files))
	for _, f := range files {
		inputs[f.Scan.Path()] = f.Input()
	}
	return func(path string) analyzer.Input {
		in, ok := inputs[path]
		if !ok {
			tb.Fatalf(errNotRead, path)
		}
		return in
	}
}

type Builder struct {
	Index    *project.Index
	Codebase *codex.Codebase
	tb       testing.TB
	version  token.Version
	declared map[string]*codex.File
}

func NewBuilder(tb testing.TB, autoload *composer.Autoload, version token.Version) *Builder {
	index := project.New(autoload, version)
	return &Builder{Index: index, Codebase: codex.New(index, version), tb: tb, version: version, declared: map[string]*codex.File{}}
}

func (b *Builder) Add(path, src string) File {
	b.tb.Helper()
	f := b.scan(b.parse(path, src))
	b.tb.Cleanup(func() { closeTree(b.tb, f.Tree) })
	return f
}

func (b *Builder) Declare(path, src string) {
	b.tb.Helper()
	f := b.scan(b.parse(path, src))
	closeTree(b.tb, f.Tree)
	b.declared[path] = f.Scan
}

// Loader gives the files read as the function Loader does, and reads those that were only
// declared again when they are asked for.
func (b *Builder) Loader(files []File) func(path string) analyzer.Input {
	load, again := Loader(b.tb, files), map[string]analyzer.Input{}
	return func(path string) analyzer.Input {
		scan, declared := b.declared[path]
		if !declared {
			return load(path)
		}
		in, ok := again[path]
		if !ok {
			f := b.parse(path, readSource(b.tb, path))
			b.tb.Cleanup(func() { closeTree(b.tb, f.Tree) })
			f.Scan = scan
			in = f.Input()
			again[path] = in
		}
		return in
	}
}

func (b *Builder) Read(paths []string, analysed func(path string) bool) []File {
	b.tb.Helper()
	var files []File
	for _, path := range paths {
		src := readSource(b.tb, path)
		if !analysed(path) {
			b.Declare(path, src)
			continue
		}
		files = append(files, b.Add(path, src))
	}
	return files
}

func readSource(tb testing.TB, path string) string {
	tb.Helper()
	data, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		tb.Fatal(err)
	}
	return string(data)
}

func (b *Builder) parse(path, src string) File {
	b.tb.Helper()
	tree, err := parser.Parse(src, b.version)
	if err != nil {
		b.tb.Fatal(err)
	}
	return File{Path: path, Src: src, Tree: tree, Names: names.Resolve(tree, src)}
}

func (b *Builder) scan(f File) File {
	table := symbols.Build(f.Tree, f.Src, f.Names)
	b.Index.Set(f.Path, table)
	f.Scan = codex.Scan(f.Path, f.Tree, f.Src, f.Names, table)
	b.Codebase.Set(f.Path, f.Scan)
	return f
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
	b, read := p.Build(tb, version, dirs, files...)
	return b.Codebase, read
}

func (p Project) Build(tb testing.TB, version token.Version, dirs []string, files ...string) (*Builder, []File) {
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
	return b, b.Read(slices.Compact(sources), func(path string) bool { return analysed[path] })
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
