package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const errNamesOf = "finding the names that %s gives: %w"

// Name is one that a framework gives in the project, such as a route. The span is empty where the
// whole file has the name.
type Name struct {
	Kind naming.Kind
	Text string
	Path string
	Span ast.Span
}

// NameUse is a string that is taken for a name. Written is what stands before the offset that was
// asked for, and Span that between the quotes.
//
// Prefix is what the name begins with that is not written, as the directory of a component.
type NameUse struct {
	Kind                  naming.Kind
	Prefix, Text, Written string
	Span                  ast.Span
}

type taker struct {
	kind      naming.Kind
	parameter int
	rendering naming.Rendering
}

// fileSource is a file as one of the sources reads it, by its place among them.
type fileSource struct {
	source int
	path   string
}

type nameFile struct {
	size  int64
	at    time.Time
	names []Name
}

// frameworkNames has the names that the plugins find, of each file until that changes.
type frameworkNames struct {
	naming.Names
	takers map[Symbol][]taker
	tags   []func(src string) []naming.Tag

	mu   sync.Mutex
	code map[string][]Name
	read map[fileSource]nameFile
}

func calledSymbol(class, function string) Symbol {
	of := Symbol{Kind: SymbolFunction, Class: strings.ToLower(class), Name: strings.ToLower(function)}
	if class != token.TextNone {
		of.Kind = SymbolMethod
	}
	return of
}

func newFrameworkNames(of []naming.Names) *frameworkNames {
	n := &frameworkNames{takers: map[Symbol][]taker{}, code: map[string][]Name{}, read: map[fileSource]nameFile{}}
	for _, one := range of {
		n.Code = append(n.Code, one.Code...)
		n.Files = append(n.Files, one.Files...)
		n.Adding = append(n.Adding, one.Adding...)
		n.Shared = append(n.Shared, one.Shared...)
		n.Defaults = append(n.Defaults, one.Defaults...)
		n.Owners = append(n.Owners, one.Owners...)
		if one.Tags != nil {
			n.tags = append(n.tags, one.Tags)
		}
		for _, t := range one.Takers {
			called := calledSymbol(t.Class, t.Function)
			n.takers[called] = append(n.takers[called], taker{t.Kind, t.Parameter, t.Rendering})
		}
	}
	return n
}

func (n *frameworkNames) drop(path string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.code, hostfs.Key(path))
}

// Names gives the names of a kind that the project gives, sorted, one that is given twice for each
// place. The files that are not PHP are looked at again each time, and read when they changed.
func (s *Session) Names(kind naming.Kind) ([]Name, error) {
	s.gate.read()
	defer s.gate.leave()
	n := s.names
	n.mu.Lock()
	defer n.mu.Unlock()
	var found []Name
	add := func(names []Name) {
		for _, name := range names {
			if name.Kind == kind {
				found = append(found, name)
			}
		}
	}
	if len(n.Code) > 0 {
		for _, id := range s.at {
			add(n.ofCode(&s.files[id]))
		}
	}
	for i, source := range n.Files {
		if source.Kind != kind {
			continue
		}
		paths, err := source.List()
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			names, err := n.ofFile(s.host, i, path)
			if err != nil {
				return nil, err
			}
			add(names)
		}
	}
	slices.SortFunc(found, func(x, y Name) int {
		return cmp.Or(cmp.Compare(x.Text, y.Text), cmp.Compare(x.Path, y.Path), cmp.Compare(x.Span.Start, y.Span.Start))
	})
	return found, nil
}

// NamesGivenAt gives the names that an analysed file gives at an offset, as the key of a
// configuration or the string that names a route.
func (s *Session) NamesGivenAt(path string, offset uint32) ([]Name, error) {
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return nil, fmt.Errorf(errNamesOf, path, err)
	}
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	var found []Name
	for _, name := range s.names.ofCode(f) {
		if name.Span.Start <= offset && offset < name.Span.End {
			found = append(found, name)
		}
	}
	return found, nil
}

func (n *frameworkNames) ofCode(f *file) []Name {
	key := hostfs.Key(f.path)
	names, known := n.code[key]
	if known {
		return names
	}
	var opened *phpfile.File
	for _, source := range n.Code {
		if !source.In(f.path, f.input.Src) {
			continue
		}
		if opened == nil {
			opened = phpfile.New(f.path, f.input.Src, f.input.Tree, f.input.Names)
		}
		source.Read(opened, func(name string, at ast.Span) {
			names = append(names, Name{Kind: source.Kind, Text: name, Path: f.path, Span: at})
		})
	}
	n.code[key] = names
	return names
}

func (n *frameworkNames) ofFile(fsys fs.FS, at int, path string) ([]Name, error) {
	source, key := n.Files[at], fileSource{at, path}
	info, err := fs.Stat(fsys, hostfs.Name(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	held, known := n.read[key]
	if known && held.size == info.Size() && held.at.Equal(info.ModTime()) {
		return held.names, nil
	}
	held = nameFile{size: info.Size(), at: info.ModTime()}
	err = source.Read(path, func() (string, error) { return hostfs.ReadString(fsys, path) }, func(name string, at ast.Span) {
		held.names = append(held.names, Name{Kind: source.Kind, Text: name, Path: path, Span: at})
	})
	if err != nil {
		return nil, err
	}
	n.read[key] = held
	return held.names, nil
}

// NameAt gives the string at an offset of a file that a framework takes for a name, also while it
// is written.
func (s *Session) NameAt(path string, offset uint32) (use NameUse, ok bool, err error) {
	if len(s.names.takers) == 0 {
		return NameUse{}, false, nil
	}
	seen, err := s.InspectUses(path)
	if err != nil {
		return NameUse{}, false, err
	}
	if use, ok, err := s.tagAt(seen, offset); ok || err != nil {
		return use, ok, err
	}
	arg, ok := cursor.CallArgAt(seen.Tree, seen.Src, offset)
	call := arg.Call.Node()
	if !ok {
		arg, ok = cursor.AttributeArgAt(seen.Tree, seen.Src, offset)
		call = arg.Attribute.Node()
	}
	if !ok || arg.Value != cursor.ArgString || arg.InArray {
		return NameUse{}, false, nil
	}
	start := offset - uint32(len(arg.Partial))
	use = NameUse{Text: arg.Text, Written: arg.Partial, Span: ast.Span{Start: start, End: start + uint32(len(arg.Text))}}
	s.Read(func(in Declarations) {
		use.Kind, ok = s.names.taken(seen, in, call, arg.Index)
	})
	return use, ok, nil
}

// argsOf gives the arguments of a call or an attribute.
func argsOf(n ast.Node) ast.Nodes[ast.Arg] {
	if attribute, ok := ast.As[ast.Attribute](n); ok {
		return attribute.Args().Args()
	}
	return ast.ArgsOf(n).Args()
}

// taken tells which kind of name a call or an attribute takes for an argument.
func (n *frameworkNames) taken(seen Inspection, in Declarations, call ast.Node, index int) (naming.Kind, bool) {
	t, _, ok := n.taking(seen, in, call, index)
	return t.kind, ok
}

// taking gives the parameter that takes a name, and what is called, if that is declared.
func (n *frameworkNames) taking(seen Inspection, in Declarations, call ast.Node, index int) (taker, codex.Member, bool) {
	if attribute, ok := ast.As[ast.Attribute](call); ok {
		class, ok := codex.ClassNamed(attribute.Name(), codex.Source{Text: seen.Src, Names: seen.Names})
		if !ok {
			return taker{}, codex.Member{}, false
		}
		var constructor codex.Member
		if k, ok := in.Class(class.Name); ok {
			if look, ok := k.Method(token.TextConstructor); ok {
				constructor = look.Member()
			}
		}
		t, ok := n.takenBy(calledSymbol(class.Name, token.TextConstructor), constructor, seen, call, index)
		return t, constructor, ok
	}
	for _, use := range seen.Uses(call.ID()) {
		of, ok := declared(use, in)
		if !ok {
			continue
		}
		class := token.TextNone
		if of.Class != (codex.ClassLike{}) {
			class = of.Class.Name()
		}
		if t, ok := n.takenBy(calledSymbol(class, of.Member.Name()), of.Member, seen, call, index); ok {
			return t, of.Member, true
		}
	}
	return taker{}, codex.Member{}, false
}

func (n *frameworkNames) takenBy(called Symbol, by codex.Member, seen Inspection, call ast.Node, index int) (taker, bool) {
	takers := n.takers[called]
	if len(takers) == 0 {
		return taker{}, false
	}
	index = parameterOf(by, seen.Src, argsOf(call), index)
	for _, t := range takers {
		if t.parameter == index {
			return t, true
		}
	}
	return taker{}, false
}

// parameterOf gives the position of the parameter that takes an argument.
func parameterOf(by codex.Member, src string, args ast.Nodes[ast.Arg], index int) int {
	name := args.At(index).Name()
	if name.IsNil() || by == (codex.Member{}) {
		return index
	}
	return slices.IndexFunc(slices.Collect(by.Params()), func(p codex.Param) bool { return p.Name() == name.Span().Text(src) })
}

// tagAt gives the name of the template that markup renders at an offset.
func (s *Session) tagAt(seen Inspection, offset uint32) (use NameUse, ok bool, err error) {
	var at naming.Tag
	s.Read(func(in Declarations) {
		for tag := range s.names.tagsOf(seen, in) {
			if tag.At.Start <= offset && offset <= tag.At.End {
				at, ok = tag, true
			}
		}
	})
	if !ok {
		return NameUse{}, false, nil
	}
	views, err := s.Names(naming.View)
	if err != nil {
		return NameUse{}, false, err
	}
	return NameUse{Kind: naming.View, Prefix: at.Prefix, Text: rendered(at, views), Written: seen.Src[at.At.Start:offset], Span: at.At}, true, nil
}

// rendered gives the view of a tag that the project has, and else the one that it names first.
func rendered(tag naming.Tag, views []Name) string {
	for _, view := range tag.Views {
		if _, ok := slices.BinarySearchFunc(views, view, func(n Name, text string) int { return cmp.Compare(n.Text, text) }); ok {
			return view
		}
	}
	return tag.Views[0]
}

// mayTag tells whether markup of a source may render a template of a name.
func (n *frameworkNames) mayTag(src, name string) bool {
	return slices.ContainsFunc(n.tags, func(read func(string) []naming.Tag) bool {
		return slices.ContainsFunc(read(src), func(tag naming.Tag) bool { return slices.Contains(tag.Views, name) })
	})
}

// tagsOf gives the markup of a template that renders others, without what has a class for it.
func (n *frameworkNames) tagsOf(seen Inspection, in Declarations) iter.Seq[naming.Tag] {
	return func(yield func(naming.Tag) bool) {
		if seen.Tree.Template == nil {
			return
		}
		for _, read := range n.tags {
			for _, tag := range read(seen.Src) {
				declared := slices.ContainsFunc(tag.Classes, func(class string) bool {
					_, ok := in.Class(class)
					return ok
				})
				if !declared && !yield(tag) {
					return
				}
			}
		}
	}
}

// NameUses gives where the analysed files write a name of the project, between the quotes.
func (s *Session) NameUses(ctx context.Context, kind naming.Kind, name string) ([]Location, error) {
	var views []Name
	if kind == naming.View {
		var err error
		if views, err = s.Names(kind); err != nil {
			return nil, err
		}
	}
	var found []Location
	for _, path := range s.Files() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if src, err := s.Source(path); err != nil {
			return nil, err
		} else if !strings.Contains(src, name) && (kind != naming.View || !s.names.mayTag(src, name)) {
			continue
		}
		seen, err := s.InspectUses(path)
		if err != nil {
			return nil, err
		}
		s.Read(func(in Declarations) {
			for tag := range s.names.tagsOf(seen, in) {
				if kind == naming.View && rendered(tag, views) == name {
					found = append(found, Location{Path: path, Span: tag.At})
				}
			}
			ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
				for i, arg := range argsOf(n).All() {
					if text, ok := ast.StringValue(arg.Value(), seen.Src); !ok || text != name {
						continue
					}
					if of, ok := s.names.taken(seen, in, n, i); ok && of == kind {
						at := arg.Value().Span()
						found = append(found, Location{Path: path, Span: ast.Span{Start: at.Start + 1, End: at.End - 1}})
					}
				}
				return true
			})
		})
	}
	return found, nil
}
