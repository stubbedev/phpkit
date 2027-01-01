// Package session opens a PHP project, keeps its index, codebase and syntax
// trees consistent while files change, and answers issues and types per file.
package session

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Session is an open project. Its methods may be called from any goroutine:
// lookups run alongside each other, and Set and Remove wait for the running
// ones and hold back the next. What a lookup returns is a snapshot, which
// later updates leave as it is.
//
// A session keeps the source of the analysed files only, and reads their trees
// and names again when they are needed. Of every other file it keeps the
// declarations.
type Session struct {
	version token.Version
	config  analyzer.Config
	extend  []plugins.Extend
	host    fs.FS
	seen    *seen
	// declared are the texts of what plugins declare, by a path that is no file.
	declared map[string]string

	gate     *gate
	index    *project.Index
	codebase *codex.Codebase
	at       map[string]uint32
	// listed are the files that at has, until it has others.
	listed atomic.Pointer[listing]
	files  []file
	free   []uint32
	asked  askedFor
	// answering is told of all that analyzers ask while an update finds what others learn from a file.
	answering func(analyzer.Asked)
	extended  *codex.Asks
	pool      *analyzers
	attended  attended
	thrown    thrown
	// provers are the analyzers of InspectProving, made once they are asked for.
	provers func() *analyzers
	// offered is what PHP itself declares, for CompletionsAt.
	offered   func() []Completion
	names     *frameworkNames
	calls     *calling.Reader
	templates *templates
	renders   *renders
	// sources are the files of the project as project.Root lists them, or nil once some came or went.
	sources []string
	runners []tests.Runner
	// environment are the patterns of plugins.Facts.
	environment []string
	// facts are the sums of plugins.Facts.
	facts map[codex.Fact]uint64
}

type analyzers struct {
	codebase *codex.Codebase
	config   func() analyzer.Config
	// languages are those of the templates that have no PHP in them.
	languages func() []analyzer.TemplateExtension
	mu        sync.Mutex
	idle      []*analyzer.Analyzer
}

// newAnalyzers makes analyzers of a codebase that ask extensions. What these ask before they know a file is noted in extended.
func newAnalyzers(cb *codex.Codebase, extended *codex.Asks, cfg analyzer.Config, extend []plugins.Extend) *analyzers {
	cfg.Extended = extended
	p := &analyzers{codebase: cb, config: sync.OnceValue(func() analyzer.Config {
		cfg.Extenders = slices.Clone(cfg.Extenders)
		for _, e := range extend {
			cfg.Extenders = append(cfg.Extenders, e(cb.View(extended)))
		}
		return cfg
	})}
	p.languages = sync.OnceValue(func() (all []analyzer.TemplateExtension) {
		for _, extender := range p.config().Extenders {
			all = append(all, extender(cb.View(nil)).Templates...)
		}
		return all
	})
	return p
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

// Open reads the project at root with what the plugins add to it. A plugin
// applies when Composer installed one of its packages. The files cfg.Analysed
// accepts are analysed, by default those outside Composer's vendor directory.
// Plugins read a project once: open it again when the files they read or
// Composer's autoload rules change.
func Open(root project.Root, cfg analyzer.Config, use ...plugins.Plugin) (*Session, error) {
	o, err := begin(root, cfg, use, func() (kept, error) { return keptOf(root.Version), nil })
	if err != nil {
		return nil, err
	}
	s := o.session
	s.index.Reserve(len(o.added.sources))
	s.codebase.Reserve(len(o.added.sources))
	if len(o.added.classes) > 0 {
		s.codebase.SupplyClasses(o.added.classSource(s.index))
	}
	for _, src := range o.added.declared {
		declared, err := s.templates.declare(src.Path, src.Src)
		if err != nil {
			return nil, fmt.Errorf(errDeclare, root.Dir, err)
		}
		s.set(src.Path, declared)
		s.declared[src.Path] = src.Src
	}
	s.templates.aliases = aliasesOf(s.codebase, o.added.aliases)
	if err := s.scan(o.fsys, o.added.sources, o.analysed); err != nil {
		return nil, fmt.Errorf(errScan, root.Dir, err)
	}
	s.renewAnalyzers()
	return s, nil
}

// opening is a session that knows the project but none of its files yet, with what the plugins found.
type opening struct {
	session  *Session
	added    additions
	analysed func(path string) bool
	// fsys is that of the project, of which nobody is told what the session itself reads.
	fsys fs.FS
}

// kept is what a project is opened with that may be known from before: what PHP itself declares, which files there are, and
// those that plugins passed over.
type kept struct {
	builtins *codex.File
	index    func(*composer.Autoload) *project.Index
	passed   map[string]struct{}
	// found is what plugins found in the files that did not change.
	found map[findingsOf][]byte
	// sources are the files of the project, or nil where they have to be listed.
	sources []string
}

func keptOf(version token.Version) kept {
	return kept{builtins: codex.Builtins(version), index: func(autoload *composer.Autoload) *project.Index { return project.New(autoload, version) }}
}

// begin asks for what is kept once it knows how the project loads its classes.
func begin(root project.Root, cfg analyzer.Config, use []plugins.Plugin, keeping func() (kept, error)) (*opening, error) {
	if cfg.Load != nil || cfg.Asked != nil || cfg.Lend != nil || cfg.Inferences != nil {
		return nil, fmt.Errorf(errOpen, root.Dir, ErrLoad)
	}
	autoload, err := root.Autoload()
	if err != nil {
		return nil, err
	}
	known, err := keeping()
	if err != nil {
		return nil, err
	}
	listed := known.sources
	if listed == nil {
		if listed, err = root.SourcesOf(autoload); err != nil {
			return nil, err
		}
	}
	read, err := plugins.Listed(root, autoload, listed)
	if err != nil {
		return nil, err
	}
	seen := &seen{}
	seen.skimmed.Grow(len(known.passed) + len(known.found))
	var discovered atomic.Bool
	read.Host.FS = hostfs.TraceSkims(root.Host.FS, seen.note, hostfs.Skims{Made: seen.made, Passed: func(path string) bool {
		_, passed := known.passed[path]
		return passed && !discovered.Load()
	}, Found: seen.find, Known: func(path, by string) ([]byte, bool) {
		found, known := known.found[findingsOf{path, by}]
		return found, known && !discovered.Load()
	}})
	found, err := plugins.Set(use).Discover(read)
	discovered.Store(true)
	if err != nil {
		return nil, fmt.Errorf(errDiscover, root.Dir, err)
	}
	added := combine(read.Sources, found)
	analysed := cfg.Analysed
	if analysed == nil {
		analysed = func(path string) bool { return !autoload.Vendored(path) }
	}
	index := known.index(autoload)
	s := &Session{sources: listed, version: root.Version, host: read.Host.FS, seen: seen, declared: map[string]string{}, config: cfg, extend: added.extend, index: index, codebase: codex.NewWithBuiltins(index, known.builtins), at: map[string]uint32{}, gate: newGate(), names: newFrameworkNames(added.names), calls: calling.NewReader(added.calls), facts: added.told, templates: &templates{Templates: added.templates, version: root.Version}, runners: added.runners, environment: added.environment}
	s.names.constant = func(class, name string) (string, bool) { return textOfMember(s.codebase, class, name) }
	s.names.declaring = s.declaring
	if len(s.names.Checks) > 0 {
		s.extend = append(s.extend, s.checkNames)
	}
	s.names.addUnanalysed(s, read, analysed)
	s.renders = newRenders(s.names)
	s.templates.rendered = s.renders.reader()
	s.offered = sync.OnceValue(func() []Completion { return offeredBy(s.codebase.Builtins()) })
	s.config.Analysed, s.config.Lend, s.config.Asked, s.config.Inferences, s.extended = s.analysed, s.lending(s.ruling), s.asks, analyzer.NewInferences(), codex.NewAsks()
	s.asked.reset()
	if cfg.Features&analyzer.FeatureInferUndeclared != 0 {
		s.config.Load = s.load
	}
	if len(added.loadOrder) > 0 {
		index.SetLoadOrder(added.loadOrder)
	}
	return &opening{s, added, analysed, root.Host.FS}, nil
}

func aliasesOf(in *codex.Codebase, classes []string) codex.GlobalAliases {
	if len(classes) == 0 {
		return nil
	}
	aliases := codex.GlobalAliases{}
	for _, class := range classes {
		if k, ok := in.Class(class); ok {
			for alias := range k.Decl().Aliases() {
				aliases[alias.Name()] = k.Name()
			}
		}
	}
	return aliases
}

// scanned is what a file declares, with its body if it is analysed.
type scanned struct {
	codex.FileVersion
	template bool
	body     *body
	// rendered are the names that it may render, if it is analysed.
	rendered []templateName
}

// templates are the languages other than PHP that files of the project are in.
type templates struct {
	plugins.Templates
	version token.Version
	aliases codex.GlobalAliases
	// rendered reads what a file may render, if the project renders anything.
	rendered func(analyzer.Input) []templateName
}

func (t *templates) declare(path, src string) (scanned, error) {
	return t.inspect(path, src, nil)
}

// inspect is declare, and reads what a file may render if it is told how.
func (t *templates) inspect(path, src string, rendered func(analyzer.Input) []templateName) (scanned, error) {
	var out scanned
	err := t.Inspect(path, src, t.version, func(tree *ast.File) {
		out.template = tree.Template != nil
		names.Inspect(tree, src, func(resolved *names.Table) {
			out.FileVersion = t.scan(path, src, tree, resolved)
			if rendered != nil {
				out.rendered = rendered(analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: out.Scan})
			}
		})
	})
	if err != nil {
		return scanned{}, parser.FileError(path, err)
	}
	return out, nil
}

func (t *templates) scan(path, src string, tree *ast.File, resolved *names.Table) codex.FileVersion {
	table := symbols.BuildHeads(tree, src, resolved)
	return codex.FileVersion{Table: table, Scan: t.aliases.Scan(path, tree, src, resolved, table)}
}

// analyse is declare for a file whose body is kept.
func (t *templates) analyse(path, src string) (scanned, error) {
	out, err := t.inspect(path, src, t.rendered)
	out.body = t.body(src, out.template)
	return out, err
}

// read gives a file that the session does not have.
func (t *templates) read(path, src string) (analyzer.Input, error) {
	tree, err := t.Parse(path, src, t.version)
	if err != nil {
		return analyzer.Input{}, parser.FileError(path, err)
	}
	resolved := names.Resolve(tree, src)
	return analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: t.scan(path, src, tree, resolved).Scan}, nil
}

func (s *Session) scan(fsys fs.FS, sources []string, analysed func(path string) bool) error {
	out := make([]scanned, len(sources))
	errs := make([]error, len(sources))
	parallel.For(len(sources), 1, func(int) func(int) {
		r := hostfs.NewReader(fsys)
		return func(i int) { out[i], errs[i] = s.templates.readFile(r, sources[i], analysed(sources[i])) }
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for i, path := range sources {
		s.set(path, out[i])
	}
	return nil
}

func (t *templates) readFile(r *hostfs.Reader, path string, analysed bool) (scanned, error) {
	data, err := r.Read(path)
	if err != nil {
		return scanned{}, hostfs.ReadError(path, err)
	}
	read := t.declare
	if analysed {
		read = t.analyse
	}
	return read(path, memory.BorrowString(data))
}

// Change is what an update touches.
type Change struct {
	// Classes are the lower-case names of the classes the update touches, those
	// built on them included, that something looked up before.
	Classes []string
	// Files are the analysed files in which something else than before may be found,
	// sorted: the file itself, those that asked for a
	// declaration that is another now, and those that rest on the bodies of any of
	// these. They are all files where a file that includes others or gives classes other
	// names changes, or where an extension asked. One that was not analysed since an
	// earlier update named it, or never, may be left out.
	Files []string
	// Declares tells that a file declares something else than before, and not only does it, or that a plugin tells another fact.
	Declares bool
	// declared tells what, or is nil where that is not known.
	declared *codex.Changed
}

// And gives what an update touches with one that came after it.
func (c Change) And(later Change) Change {
	all := Change{Classes: union(c.Classes, later.Classes), Files: union(c.Files, later.Files), Declares: c.Declares || later.Declares}
	switch {
	case !later.Declares:
		all.declared = c.declared
	case !c.Declares:
		all.declared = later.declared
	case c.declared != nil && later.declared != nil:
		declared := codex.JoinChanged([]codex.Changed{*c.declared, *later.declared})
		all.declared = &declared
	}
	return all
}

func union(x, y []string) []string {
	all := slices.Concat(x, y)
	slices.Sort(all)
	return slices.Compact(all)
}

func (s *Session) set(path string, read scanned) (classes []string) {
	s.index.Set(path, read.Table)
	classes = s.codebase.Set(path, read.Scan)
	if read.body == nil {
		s.drop(path)
		return classes
	}
	s.forget(path)
	s.hold(file{path: path, scan: read.Scan, asks: analyzer.NewFileAsks(), body: read.body})
	s.renders.has(path, read.rendered)
	return classes
}

func (s *Session) unset(path string) (classes []string) {
	s.index.Remove(path)
	classes = s.codebase.Remove(path)
	s.drop(path)
	return classes
}

func (s *Session) hold(held file) {
	key, id := hostfs.Key(held.path), uint32(len(s.files))
	if before, ok := s.at[key]; ok {
		if s.files[before].path != held.path {
			s.listed.Store(nil)
		}
		s.files[before] = held
		return
	}
	s.listed.Store(nil)
	if n := len(s.free); n > 0 {
		id, s.free = s.free[n-1], s.free[:n-1]
		s.files[id] = held
	} else {
		s.files = append(s.files, held)
	}
	s.at[key] = id
}

// forget lets go of what was read from a file.
func (s *Session) forget(path string) {
	s.names.drop(path)
	s.renders.drop(path)
}

func (s *Session) drop(path string) {
	s.forget(path)
	key := hostfs.Key(path)
	id, ok := s.at[key]
	if !ok {
		return
	}
	s.listed.Store(nil)
	delete(s.at, key)
	s.files[id] = file{}
	s.free = append(s.free, id)
}

func (s *Session) analysed(path string) bool {
	_, err := s.file(path)
	return err == nil
}

// load lends an analyzer the bodies of an analysed file. Analyzers run while
// the session is locked for reading.
func (s *Session) load(path string) analyzer.Input {
	f, err := s.file(path)
	if err != nil {
		return analyzer.Input{}
	}
	return f.input()
}

// renewAnalyzers lets go of the analyzers that keep what the extensions read or
// the bodies of files they inferred from.
func (s *Session) renewAnalyzers() {
	if s.pool == nil || s.config.Load != nil || len(s.config.Extenders)+len(s.extend) > 0 {
		s.pool = newAnalyzers(s.codebase, s.extended, s.config, s.extend)
	}
	s.provers = sync.OnceValue(func() *analyzers {
		cfg := s.config
		cfg.EnableProofRules()
		cfg.Features |= analyzer.FeatureFollowFilled
		cfg.Load, cfg.Asked, cfg.Lend, cfg.Inferences = s.load, nil, s.lending(s.proving), analyzer.NewInferences()
		return newAnalyzers(s.codebase, s.extended, cfg, s.extend)
	})
}

// Set gives the file at path new contents, or adds it, and analyses it from
// now on.
func (s *Session) Set(path, src string) (Change, error) {
	return s.Update([]plugins.Source{{Path: path, Src: src}}, nil)
}

// Remove forgets the file at path and returns what Set does. Removing a file
// the session does not hold changes nothing.
func (s *Session) Remove(path string) (Change, error) { return s.Update(nil, []string{path}) }

// Update is Remove and then Set for many files at once, as when another branch is checked
// out. Nobody finds a part of them changed only, and when one cannot be read none is.
func (s *Session) Update(set []plugins.Source, remove []string) (Change, error) {
	return s.update(set, remove, nil)
}

// update is Update that also takes in which facts are others.
func (s *Session) update(set []plugins.Source, remove []string, facts []codex.Fact) (Change, error) {
	gone := make([]string, len(remove))
	for i, path := range remove {
		var err error
		if gone[i], err = s.physical(path); err != nil {
			return Change{}, fmt.Errorf(errRemove, path, err)
		}
	}
	paths, read, errs := make([]string, len(set)), make([]scanned, len(set)), make([]error, len(set))
	parallel.For(len(set), 1, func(int) func(int) {
		return func(i int) {
			if paths[i], errs[i] = s.physical(set[i].Path); errs[i] == nil {
				read[i], errs[i] = s.templates.analyse(paths[i], set[i].Src)
			}
			if errs[i] != nil {
				errs[i] = fmt.Errorf(errSet, set[i].Path, errs[i])
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return Change{}, err
	}
	learning, err := s.newAnswering()
	if err != nil {
		return Change{}, err
	}
	var change Change
	s.locked(func() {
		s.lists(gone, paths)
		revisions, last := make([]*revision, 0, len(gone)+len(paths)), make(map[string]int, len(paths))
		for i, path := range paths {
			last[hostfs.Key(path)] = i
		}
		for _, path := range slices.Compact(slices.Sorted(slices.Values(gone))) {
			_, set := last[hostfs.Key(path)]
			if _, held := s.index.Table(path); held && !set {
				revisions = append(revisions, s.revised(path, scanned{}, func() []string { return s.unset(path) }))
			}
		}
		for i, path := range paths {
			if last[hostfs.Key(path)] == i {
				revisions = append(revisions, s.revised(path, read[i], func() []string { return s.set(path, read[i]) }))
			}
		}
		change = s.renewed(revisions, facts, learning)
		for _, path := range gone {
			last[hostfs.Key(path)] = -1
		}
		s.seen.forget(maps.Keys(last))
		s.attended.renew(change.Files)
		s.thrown.renew(change)
		change.Files = slices.DeleteFunc(change.Files, func(path string) bool { return !s.analysed(path) })
	})
	return change, nil
}

// lists forgets which files the project has where some came or went.
func (s *Session) lists(gone, set []string) {
	has := func(path string) bool {
		_, has := slices.BinarySearch(s.sources, path)
		return has
	}
	if slices.ContainsFunc(gone, has) || slices.ContainsFunc(set, func(path string) bool { return !has(path) }) {
		s.sources = nil
	}
}

// appendNew adds the names that were not seen yet.
func appendNew(names []string, seen map[string]struct{}, more []string) []string {
	for _, name := range more {
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	return names
}

func (s *Session) physical(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return path, ErrNotAbsolute
	}
	return s.index.Physical(path), nil
}

func (s *Session) locked(apply func()) {
	s.gate.write()
	defer s.gate.written()
	apply()
}

// Files lists the analysed files, sorted.
func (s *Session) Files() []string {
	s.gate.read()
	defer s.gate.leave()
	return slices.Clone(s.sorted())
}

// listing are the analysed files, sorted, and which of the templates among them a name renders.
type listing struct {
	paths     []string
	templates func() map[templateName][]string
}

func (s *Session) listingOf(paths []string) *listing {
	return &listing{paths, sync.OnceValue(func() map[templateName][]string { return s.names.ofTemplates(paths) })}
}

func (s *Session) listing() *listing {
	if listed := s.listed.Load(); listed != nil {
		return listed
	}
	paths := make([]string, 0, len(s.at))
	for _, id := range s.at {
		paths = append(paths, s.files[id].path)
	}
	slices.Sort(paths)
	listed := s.listingOf(paths)
	s.listed.Store(listed)
	return listed
}

func (s *Session) sorted() []string { return s.listing().paths }

func (s *Session) file(path string) (*file, error) {
	id, ok := s.at[hostfs.Key(path)]
	if !ok {
		id, ok = s.at[hostfs.Key(s.index.Physical(path))]
	}
	if !ok {
		return nil, ErrNotAnalysed
	}
	return &s.files[id], nil
}

// Issues analyses the file at path and lends use its source and issues, which
// are valid until use returns. No lock is held meanwhile, so use may call any
// method of the session. Of a file that is attended to they are those of the Inspection that the session keeps.
func (s *Session) Issues(path string, use func(src string, issues []analyzer.Issue)) error {
	if s.attends(path) {
		seen, err := s.InspectUses(path)
		if err != nil {
			return fmt.Errorf(errIssues, path, err)
		}
		use(seen.Src, seen.Issues())
		return nil
	}
	found, err := s.analyse(path)
	if err != nil {
		return fmt.Errorf(errIssues, path, err)
	}
	use(found.src, found.result.Issues())
	found.release()
	return nil
}

type analysis struct {
	src    string
	result analyzer.Result
	by     *analyzer.Analyzer
	pool   *analyzers
}

func (a analysis) release() { a.pool.put(a.by) }

func (s *Session) analyse(path string) (analysis, error) {
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return analysis{}, err
	}
	in, err := s.withLacking(s.withPassed(f.input()))
	if err != nil {
		return analysis{}, err
	}
	a := s.pool.take()
	found := analysis{src: in.Src, result: a.File(in), by: a, pool: s.pool}
	f.asks.Settle()
	return found, nil
}

// Inspection is what the analyzer found in one version of a file: the issues,
// and the types and variables at every position. It stays valid after the file
// changes or is removed. Tree is shared with the session: do not close it.
type Inspection struct {
	analyzer.Result
	Src   string
	Tree  *ast.File
	Names *names.Table
	Scan  *codex.File
}

// Inspect analyses the file at path and records its types. Keep the Inspection
// to ask about several positions. The first question about what the code uses, as Uses,
// Throws and Origins answer it, analyses the file once more, in the project as it is then.
// After the file itself changed nothing is known of what the old code uses.
//
// A path that Declaration gives for what PHP or a plugin declares can be asked about as well. Its
// issues mean nothing, as the bodies are not there.
func (s *Session) Inspect(path string) (Inspection, error) {
	return s.inspect(path, &s.attended, s.ruling, (*analyzer.Analyzer).Inspect)
}

// InspectProving is Inspect by the rules that EnableProofRules sets, whatever those of the session are, for a
// caller that needs a Result that Proves.
func (s *Session) InspectProving(path string) (Inspection, error) {
	return s.inspect(path, &attended{}, s.proving, (*analyzer.Analyzer).Inspect)
}

// ruling and proving give the analyzers to inspect with. They are asked while the session is read.
func (s *Session) ruling() *analyzers { return s.pool }

func (s *Session) proving() *analyzers { return s.provers() }

// InspectUses is Inspect for a caller that is going to ask what the code uses.
func (s *Session) InspectUses(path string) (Inspection, error) {
	return s.inspect(path, &s.attended, s.ruling, (*analyzer.Analyzer).InspectUses)
}

// inspecting is how an Analyzer inspects a file.
type inspecting func(*analyzer.Analyzer, analyzer.Input, *types.Arena) analyzer.Result

func (s *Session) inspect(path string, of *attended, with func() *analyzers, by inspecting) (Inspection, error) {
	if src, ok := s.written(path); ok {
		read, err := s.templates.read(path, src)
		if err != nil {
			return Inspection{}, fmt.Errorf(errInspect, path, err)
		}
		read.Asks = analyzer.NewFileAsks()
		s.gate.read()
		defer s.gate.leave()
		// No analyzer is lent for the file later, so what it uses is traced at once.
		return with().inspected(read, (*analyzer.Analyzer).InspectUses), nil
	}
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return Inspection{}, fmt.Errorf(errInspect, path, err)
	}
	if kept, attended := of.of(f.path); attended {
		return kept.look(func() (Inspection, error) { return s.looked(f, with(), (*analyzer.Analyzer).InspectUses) })
	}
	return s.looked(f, with(), by)
}

func (s *Session) looked(f *file, with *analyzers, by inspecting) (Inspection, error) {
	in, err := s.withLacking(s.withPassed(f.input()))
	if err != nil {
		return Inspection{}, fmt.Errorf(errInspect, f.path, err)
	}
	return with.inspected(in, by), nil
}

func (p *analyzers) inspected(in analyzer.Input, by inspecting) Inspection {
	arena := types.NewArena()
	a := p.take()
	result := by(a, in, arena)
	p.put(a)
	arena.Freeze()
	return Inspection{Result: result, Src: in.Src, Tree: in.Tree, Names: in.Names, Scan: in.Scan}
}

// lending is lend as a Config has it.
func (s *Session) lending(from func() *analyzers) func(analyzer.Input, func(*analyzer.Analyzer)) bool {
	return func(in analyzer.Input, use func(*analyzer.Analyzer)) bool { return s.lend(from, in, use) }
}

// lend gives an analyzer for a file that was inspected and is still the same.
func (s *Session) lend(from func() *analyzers, in analyzer.Input, use func(*analyzer.Analyzer)) bool {
	s.gate.join()
	defer s.gate.leave()
	if f, err := s.file(in.Scan.Path()); err != nil || f.scan != in.Scan {
		return false
	}
	pool := from()
	a := pool.take()
	defer pool.put(a)
	use(a)
	return true
}

// InspectAll inspects every file on all cores. Take runs there, on several files at once, and gives
// what is wanted of an Inspection, which use gets one at a time in the order of Files. As an
// Inspection holds the tree of its file, only what take gives should outlive it: then no more
// trees are in memory than there are cores. A file removed meanwhile is left out. The error is that
// of ctx, after which no more files are inspected.
func InspectAll[T any](ctx context.Context, s *Session, take func(path string, seen Inspection) T, use func(path string, taken T)) error {
	return inspectFiles(ctx, s, s.Inspect, take, use)
}

// InspectAllUses is InspectAll for a caller that is going to ask what the code uses.
func InspectAllUses[T any](ctx context.Context, s *Session, take func(path string, seen Inspection) T, use func(path string, taken T)) error {
	return inspectFiles(ctx, s, s.InspectUses, take, use)
}

func inspectFiles[T any](ctx context.Context, s *Session, inspect func(path string) (Inspection, error), take func(path string, seen Inspection) T, use func(path string, taken T)) error {
	paths := s.Files()
	return inspectAll(ctx, s, paths, inspect, func(i int, seen Inspection) (T, bool) { return take(paths[i], seen), true }, use)
}

// inspectAll inspects the files at paths. Take is given the place of each among them, and tells whether there is something for use.
func inspectAll[T any](ctx context.Context, s *Session, paths []string, inspect func(path string) (Inspection, error), take func(i int, seen Inspection) (T, bool), use func(path string, taken T)) error {
	return onAllCores(ctx, s, paths, func(i int) (taken T, ok bool) {
		seen, err := inspect(paths[i])
		if err != nil {
			return taken, false
		}
		return take(i, seen)
	}, use)
}

// onAllCores has take give something of each of the files at paths, the costliest first, and use get it in their order.
func onAllCores[T any](ctx context.Context, s *Session, paths []string, take func(i int) (T, bool), use func(path string, taken T)) error {
	type made struct {
		taken T
		ok    bool
	}
	parallel.OrderedByCost(s.costs(paths), func(i int) (m made) {
		if ctx.Err() == nil {
			m.taken, m.ok = take(i)
		}
		return m
	}, func(i int, m made) {
		if m.ok && ctx.Err() == nil {
			use(paths[i], m.taken)
		}
	})
	return ctx.Err()
}

// Panic is what a method of a Session panics with when one of the goroutines panicked that worked for it: the value of
// that with its stack.
type Panic = parallel.Panic

// Declarations looks up what the project declares. A types.Checker made of it compares types by
// the classes of the project.
type Declarations interface {
	types.Hierarchy
	Files() iter.Seq[*codex.File]
	Builtin(file *codex.File) bool
	Class(name string) (codex.Class, bool)
	Function(name string) (codex.Member, bool)
	Constant(name string) (codex.Constant, bool)
	TraitUsers(trait string) []codex.TraitUser
	Subtypes(class string) (subtypes []codex.Class, all bool)
	Below(name string) (below []codex.ClassLike, all bool)
	Overrides(class string, kind symbols.MemberKind, name string) (overrides []codex.Lookup, all bool)
	Having(method string) (classes []codex.Class, all bool)
	Expand(dst *types.Arena, t types.Type) types.Type
}

// Read lends use the project's declarations. Nothing read from them may
// outlive the call. Use may ask the session more, but must not update it: an
// update waits for use to return.
func (s *Session) Read(use func(Declarations)) {
	s.gate.lend()
	defer s.gate.returned()
	use(s.codebase)
}
