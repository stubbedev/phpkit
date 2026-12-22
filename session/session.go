// Package session opens a PHP project, keeps its index, codebase and syntax
// trees consistent while files change, and answers issues and types per file.
package session

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Session is an open project. Its methods may be called from any goroutine:
// lookups run alongside each other, and Set and Remove wait for the running
// ones and hold back the next. What a lookup returns is a snapshot, which
// later updates leave as it is.
//
// A session keeps the source, tree and names of the analysed files only. Of
// every other file it keeps the declarations.
type Session struct {
	version token.Version
	config  analyzer.Config
	plugins []func(*codex.Codebase) analyzer.Plugin

	mu       sync.RWMutex
	index    *project.Index
	codebase *codex.Codebase
	at       map[string]uint32
	files    []file
	free     []uint32
	pool     *analyzers
}

type file struct {
	path  string
	input analyzer.Input
	lent  uint32
}

type analyzers struct {
	codebase *codex.Codebase
	config   func() analyzer.Config
	mu       sync.Mutex
	idle     []*analyzer.Analyzer
}

func newAnalyzers(cb *codex.Codebase, cfg analyzer.Config, plugins []func(*codex.Codebase) analyzer.Plugin) *analyzers {
	return &analyzers{codebase: cb, config: sync.OnceValue(func() analyzer.Config {
		cfg.Plugins = slices.Clone(cfg.Plugins)
		for _, plugin := range plugins {
			cfg.Plugins = append(cfg.Plugins, plugin(cb))
		}
		return cfg
	})}
}

func (p *analyzers) take() *analyzer.Analyzer {
	if a, ok := p.reuse(); ok {
		return a
	}
	return analyzer.New(p.codebase, p.config())
}

func (p *analyzers) reuse() (*analyzer.Analyzer, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := len(p.idle)
	if n == 0 {
		return nil, false
	}
	a := p.idle[n-1]
	p.idle = p.idle[:n-1]
	return a, true
}

func (p *analyzers) put(a *analyzer.Analyzer) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.idle = append(p.idle, a)
}

// Open reads the project at root with what the frameworks add to it. The
// files cfg.Analysed accepts are analysed, by default those outside Composer's
// vendor directory. Facts of the frameworks are read once: open the project
// again when the files they come from or Composer's autoload rules change.
func Open(root project.Root, cfg analyzer.Config, frameworks ...Framework) (*Session, error) {
	if cfg.Load != nil {
		return nil, fmt.Errorf(errOpen, root.Dir, ErrLoad)
	}
	autoload, sources, err := root.Sources()
	if err != nil {
		return nil, err
	}
	added := additions{sources: sources}
	if len(frameworks) > 0 {
		packages, err := composer.Installed(root.Host.FS, autoload.VendorDir())
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf(errPackages, root.Dir, err)
		}
		if added, err = discover(Discovery{Host: root.Host, Autoload: autoload, Packages: packages, Sources: sources, Version: root.Version}, frameworks); err != nil {
			return nil, fmt.Errorf(errDiscover, root.Dir, err)
		}
	}
	analysed := cfg.Analysed
	if analysed == nil {
		vendor := autoload.VendorDir()
		analysed = func(path string) bool {
			_, vendored := hostfs.Within(vendor, path)
			return !vendored
		}
	}
	index := project.New(autoload, root.Version)
	s := &Session{version: root.Version, config: cfg, plugins: added.plugins, index: index, codebase: codex.New(index, root.Version), at: map[string]uint32{}}
	s.config.Analysed = s.analysed
	if len(added.loadOrder) > 0 {
		index.SetLoadOrder(added.loadOrder)
	}
	if len(added.classes) > 0 {
		s.codebase.SupplyClasses(added.classSource(index))
	}
	for _, src := range added.declared {
		read, err := declare(src.Path, src.Src, root.Version)
		if err != nil {
			return nil, fmt.Errorf(errDeclare, root.Dir, err)
		}
		s.set(src.Path, read)
	}
	if err := s.scan(root.Host.FS, added.sources, analysed); err != nil {
		return nil, fmt.Errorf(errScan, root.Dir, err)
	}
	s.renewAnalyzers()
	return s, nil
}

type scanned struct {
	table *symbols.Table
	input analyzer.Input
}

func declare(path, src string, version token.Version) (scanned, error) {
	var out scanned
	err := parser.Inspect(src, version, func(tree *ast.File) {
		names.Inspect(tree, src, func(resolved *names.Table) {
			out.table = symbols.Build(tree, src, resolved)
			out.input.Scan = codex.Scan(path, tree, src, resolved, out.table)
		})
	})
	if err != nil {
		return scanned{}, parser.FileError(path, err)
	}
	return out, nil
}

func parse(path, src string, version token.Version) (scanned, error) {
	tree, err := parser.Parse(src, version)
	if err != nil {
		return scanned{}, parser.FileError(path, err)
	}
	resolved := names.Resolve(tree, src)
	table := symbols.Build(tree, src, resolved)
	return scanned{table: table, input: analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: codex.Scan(path, tree, src, resolved, table)}}, nil
}

func (s *Session) scan(fsys fs.FS, sources []string, analysed func(path string) bool) error {
	out := make([]scanned, len(sources))
	errs := make([]error, len(sources))
	parallel.For(len(sources), 1, func(int) func(int) {
		r := hostfs.NewReader(fsys)
		return func(i int) { out[i], errs[i] = read(r, sources[i], s.version, analysed(sources[i])) }
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for i, path := range sources {
		s.set(path, out[i])
	}
	return nil
}

func read(r *hostfs.Reader, path string, version token.Version, analysed bool) (scanned, error) {
	data, err := r.Read(path)
	if err != nil {
		return scanned{}, hostfs.ReadError(path, err)
	}
	if analysed {
		return parse(path, string(data), version)
	}
	return declare(path, unsafe.String(unsafe.SliceData(data), len(data)), version) //nolint:gosec // declare keeps no part of the source, and the buffer is not reused before it returns
}

type update struct {
	changed  []string
	replaced *ast.File
}

func (u update) release() error {
	if u.replaced == nil {
		return nil
	}
	return u.replaced.Close()
}

func (s *Session) set(path string, read scanned) update {
	s.index.Set(path, read.table)
	out := update{changed: s.codebase.Set(path, read.input.Scan), replaced: s.drop(path)}
	if read.input.Tree != nil {
		s.hold(path, read.input)
	}
	return out
}

func (s *Session) hold(path string, in analyzer.Input) {
	held := file{path: path, input: in}
	id := uint32(len(s.files))
	if n := len(s.free); n > 0 {
		id, s.free = s.free[n-1], s.free[:n-1]
		s.files[id] = held
	} else {
		s.files = append(s.files, held)
	}
	s.at[hostfs.Key(path)] = id
}

func (s *Session) drop(path string) *ast.File {
	key := hostfs.Key(path)
	id, ok := s.at[key]
	if !ok {
		return nil
	}
	old := s.files[id]
	delete(s.at, key)
	s.files[id] = file{}
	s.free = append(s.free, id)
	if old.lent != 0 {
		return nil
	}
	return old.input.Tree
}

func (s *Session) analysed(path string) bool {
	_, err := s.file(path)
	return err == nil
}

func (s *Session) renewAnalyzers() {
	if s.pool == nil || len(s.config.Plugins)+len(s.plugins) > 0 {
		s.pool = newAnalyzers(s.codebase, s.config, s.plugins)
	}
}

// Set gives the file at path new contents, or adds it, and analyses it from
// now on. It returns the lower-case names of the classes the change touches,
// those built on them included, that something looked up before.
func (s *Session) Set(path, src string) ([]string, error) {
	path, err := absolute(path)
	if err != nil {
		return nil, fmt.Errorf(errSet, path, err)
	}
	read, err := parse(path, src, s.version)
	if err != nil {
		return nil, fmt.Errorf(errSet, path, err)
	}
	return s.update(errSet, path, func() update { return s.set(path, read) })
}

// Remove forgets the file at path and returns what Set does. Removing a file
// the session does not hold changes nothing.
func (s *Session) Remove(path string) ([]string, error) {
	path, err := absolute(path)
	if err != nil {
		return nil, fmt.Errorf(errRemove, path, err)
	}
	return s.update(errRemove, path, func() update {
		s.index.Remove(path)
		return update{changed: s.codebase.Remove(path), replaced: s.drop(path)}
	})
}

func absolute(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return path, ErrNotAbsolute
	}
	return filepath.Clean(path), nil
}

func (s *Session) update(step, path string, apply func() update) ([]string, error) {
	done := s.locked(apply)
	if err := done.release(); err != nil {
		return done.changed, fmt.Errorf(step, path, err)
	}
	return done.changed, nil
}

func (s *Session) locked(apply func() update) update {
	s.mu.Lock()
	defer s.mu.Unlock()
	done := apply()
	s.renewAnalyzers()
	return done
}

// Files lists the analysed files, sorted.
func (s *Session) Files() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	paths := make([]string, 0, len(s.at))
	for _, id := range s.at {
		paths = append(paths, s.files[id].path)
	}
	slices.Sort(paths)
	return paths
}

func (s *Session) file(path string) (*file, error) {
	id, ok := s.at[hostfs.Key(path)]
	if !ok {
		return nil, ErrNotAnalysed
	}
	return &s.files[id], nil
}

// Issues analyses the file at path and lends use its source and issues, which
// are valid until use returns. No lock is held meanwhile, so use may call any
// method of the session.
func (s *Session) Issues(path string, use func(src string, issues []analyzer.Issue)) error {
	found, err := s.analyse(path)
	if err != nil {
		return fmt.Errorf(errIssues, path, err)
	}
	use(found.src, found.issues)
	found.pool.put(found.by)
	return nil
}

type analysis struct {
	src    string
	issues []analyzer.Issue
	by     *analyzer.Analyzer
	pool   *analyzers
}

func (s *Session) analyse(path string) (analysis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, err := s.file(path)
	if err != nil {
		return analysis{}, err
	}
	a := s.pool.take()
	return analysis{src: f.input.Src, issues: a.File(f.input).Issues(), by: a, pool: s.pool}, nil
}

// Inspection is what the analyzer found in one version of a file: the issues,
// and the types and variables at every position. It stays valid after the file
// changes or is removed. Tree is shared with the session: do not close it.
type Inspection struct {
	analyzer.Result
	Src   string
	Tree  *ast.File
	Names *names.Table
}

// Inspect analyses the file at path and records its types. Keep the Inspection
// to ask about several positions.
func (s *Session) Inspect(path string) (Inspection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, err := s.file(path)
	if err != nil {
		return Inspection{}, fmt.Errorf(errInspect, path, err)
	}
	atomic.StoreUint32(&f.lent, 1)
	arena := types.NewArena()
	a := s.pool.take()
	result := a.Inspect(f.input, arena)
	s.pool.put(a)
	arena.Freeze()
	return Inspection{Result: result, Src: f.input.Src, Tree: f.input.Tree, Names: f.input.Names}, nil
}

// Declarations looks up what the project declares.
type Declarations interface {
	Class(name string) (codex.Class, bool)
	Function(name string) (codex.Member, bool)
	Constant(name string) (codex.Constant, bool)
	TraitUsers(trait string) []codex.TraitUser
	Extends(class, ancestor string) bool
	Expand(dst *types.Arena, t types.Type) types.Type
}

// Read lends use the project's declarations. Nothing read from them may
// outlive the call, and use must not call other methods of the session: an
// update waits for use to return.
func (s *Session) Read(use func(Declarations)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	use(s.codebase)
}
