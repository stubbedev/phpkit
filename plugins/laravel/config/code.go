package config

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// code reads the files that the providers run, and of all others only the classes that these
// name.
type code struct {
	project  plugins.Project
	index    *project.Index
	codebase *codex.Codebase
	config   analyzer.Config
	sources  map[string]*source
	classes  map[string]classFile
	// apart are the directories of the packages whose code does not know of the configuration.
	apart []string
}

type classFile struct {
	path, src string
	ok        bool
}

type source struct {
	*phpfile.File
	input analyzer.Input
	// traits tells that the file has any, of which the analyzer sees what the known users make of it.
	traits bool
	// found has what the analyzer finds, for a trait by the class that it was asked for.
	found map[string]analyzer.Result
	nodes map[uint32]ast.Node
}

func newCode(p plugins.Project) (*code, error) {
	p.Sources = nil
	facts, err := plugins.Set{laravel.Plugin()}.Discover(p)
	if err != nil {
		return nil, err
	}
	index := project.New(p.Autoload, p.Version)
	c := &code{project: p, index: index, codebase: codex.New(index, p.Version), config: analyzer.Configure(analyzer.DefaultLevel), sources: map[string]*source{}, classes: map[string]classFile{}}
	for _, installed := range p.Packages {
		if !slices.ContainsFunc(installed.Requires, ofLaravel) {
			c.apart = append(c.apart, p.Autoload.Physical(installed.Dir)+string(filepath.Separator))
		}
	}
	c.codebase.SupplyClasses(c.class)
	for _, f := range facts {
		for _, src := range f.Declared {
			in, err := parse(f.Templates, src.Path, src.Src, p.Version)
			if err != nil {
				return nil, err
			}
			c.declare(in)
		}
		c.config.Extenders = append(c.config.Extenders, f.Extend(c.codebase))
	}
	for _, path := range p.Autoload.Files() {
		s, err := c.read(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		c.declare(s.input)
	}
	return c, nil
}

func ofLaravel(name string) bool {
	return strings.HasPrefix(name, laravelVendor) || strings.HasPrefix(name, illuminateNames)
}

// class gives the source of a class in the first of the files that Composer looks for it in.
func (c *code) class(name string) (path, src string, ok bool) {
	f, seen := c.classes[name]
	if !seen {
		f = c.find(name)
		c.classes[name] = f
	}
	return f.path, f.src, f.ok
}

func (c *code) find(name string) classFile {
	for path := range c.project.Autoload.Candidates(name) {
		if src, err := hostfs.ReadString(c.project.Host.FS, path); err == nil {
			return classFile{path, src, true}
		}
	}
	return classFile{}
}

func parse(in plugins.Templates, path, src string, version token.Version) (analyzer.Input, error) {
	tree, err := in.Parse(path, src, version)
	if err != nil {
		return analyzer.Input{}, parser.FileError(path, err)
	}
	if err := tree.Err(path, src); err != nil {
		return analyzer.Input{}, err
	}
	resolved := names.Resolve(tree, src)
	return analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: codex.Scan(path, tree, src, resolved, symbols.BuildHeads(tree, src, resolved))}, nil
}

func (c *code) declare(in analyzer.Input) {
	path := in.Scan.Path()
	c.index.Set(path, symbols.BuildHeads(in.Tree, in.Src, in.Names))
	c.codebase.Set(path, in.Scan)
}

// known gives a file as the codebase has it. One that supplied a class is there already, and to
// declare it would make the codebase forget all others that did. Only a user of a trait has to be
// declared, as the analyzer reads a trait in the users that are.
func (c *code) known(in analyzer.Input) analyzer.Input {
	var supplied *codex.File
	for own := range in.Scan.Classes() {
		k, ok := c.codebase.Class(own.Name())
		if own.NumTraits() > 0 || !ok || k.Decl().File().Path() != in.Scan.Path() {
			c.declare(in)
			return in
		}
		supplied = k.Decl().File()
	}
	if supplied == nil {
		c.declare(in)
		return in
	}
	in.Scan = supplied
	return in
}

func (c *code) read(path string) (*source, error) {
	if s, ok := c.sources[path]; ok {
		return s, nil
	}
	src, err := hostfs.ReadString(c.project.Host.FS, path)
	if err != nil {
		return nil, hostfs.ReadError(path, err)
	}
	in, err := parse(nil, path, src, c.project.Version)
	if err != nil {
		return nil, err
	}
	s := &source{File: phpfile.New(path, src, in.Tree, in.Names), input: in}
	for k := range in.Scan.Classes() {
		s.traits = s.traits || k.Kind() == symbols.Trait
	}
	c.sources[path] = s
	return s, nil
}

// inspected gives what the analyzer finds in a file, where the traits are those of an object.
func (c *code) inspected(s *source, of string) analyzer.Result {
	if !s.traits {
		of = token.TextNone
	}
	found, ok := s.found[of]
	if !ok {
		found = analyzer.New(c.codebase, c.config).InspectUses(c.known(s.input), types.NewArena())
		if s.found == nil {
			s.found = map[string]analyzer.Result{}
		}
		s.found[of] = found
	}
	return found
}

func (r *reader) inspected(f *frame) analyzer.Result { return r.code.inspected(f.src, f.object) }

// declared gives the function, method, property or constant that has its name at an offset.
func (s *source) declared(at uint32) (ast.Node, bool) {
	if s.nodes == nil {
		s.nodes = map[uint32]ast.Node{}
		ast.Walk(s.Tree.Program(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindMethod:
				s.nodes[ast.Narrow[ast.Method](n).Name().Span().Start] = n
			case ast.KindFunctionDecl:
				s.nodes[ast.Narrow[ast.FunctionDecl](n).Name().Span().Start] = n
			case ast.KindPropertyItem:
				s.nodes[ast.Narrow[ast.PropertyItem](n).Var().Span().Start] = n
			case ast.KindConstItem:
				s.nodes[ast.Narrow[ast.ConstItem](n).Name().Span().Start] = n
			}
			return true
		})
	}
	n, ok := s.nodes[at]
	return n, ok
}

// framework tells whether a class or function is of the framework, by where it is declared.
func (r *reader) framework(path string) bool {
	return strings.HasPrefix(path, r.shippedDir)
}

func (r *reader) knowsConfig(path string) bool {
	return !slices.ContainsFunc(r.code.apart, func(dir string) bool { return strings.HasPrefix(path, dir) })
}

// provides finds the packages that a provider is from, or one that it extends, and that know of
// the configuration although they do not say they need the framework: the provider names it.
func (r *reader) provides(class string) error {
	k, ok := r.code.codebase.Class(class)
	if !ok {
		return nil
	}
	from := []string{k.Decl().File().Path()}
	for above := range k.Ancestors() {
		from = append(from, above.File().Path())
	}
	for _, path := range from {
		if r.knowsConfig(path) {
			continue
		}
		src, err := r.code.read(path)
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(src.Src), configHelper) {
			r.code.apart = slices.DeleteFunc(r.code.apart, func(dir string) bool { return strings.HasPrefix(path, dir) })
		}
	}
	return nil
}

// value evaluates what a file returns, in the state so far.
func (r *reader) value(path string) (consteval.Value, *source, error) {
	s, err := r.code.read(path)
	if err != nil {
		return consteval.Value{}, nil, err
	}
	v, returned := consteval.Prepare(s.Tree, s.Src, s.Names).Run(r.options(&frame{src: s}))
	if !returned {
		return consteval.UnknownValue(), s, nil
	}
	return r.withProviders(s, v), s, nil
}

func (r *reader) exists(path string) bool {
	info, err := fs.Stat(r.code.project.Host.FS, hostfs.Name(path))
	return err == nil && info.Mode().IsRegular()
}

func (r *reader) installation() (discovery.Installation, error) {
	p := r.code.project
	return discovery.Project{FS: p.Host.FS, Autoload: p.Autoload, Env: p.Host.Environ.Lookup, Packages: p.Packages}.Installation()
}
