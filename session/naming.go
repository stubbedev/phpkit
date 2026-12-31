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

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const errNamesOf = "finding the names that %s gives: %w"

// NameKey is what makes a name another one than the rest. Within tells names of the same text apart that
// are known only within some templates, as naming.Kind.Within says, and says nothing else.
type NameKey struct {
	Kind         naming.Kind
	Text, Within string
}

// Name is one that a framework gives in the project, such as a route. The span is empty where the
// whole file has the name.
type Name struct {
	NameKey
	Path string
	Span ast.Span
}

// NameUse is a string that is taken for a name. Written is what stands before the offset that was
// asked for, and Span that between the quotes, or in the tag of a component. A template may write
// another name there that it has for it.
type NameUse struct {
	NameKey
	Written string
	Span    ast.Span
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

// readFile is what was read of a file on the disk, until that changes.
type readFile[T any] struct {
	size int64
	at   time.Time
	held T
}

// upToDate gives what a file has, which is read again if it changed, and nothing for one that is gone.
func upToDate[K comparable, T any](all map[K]readFile[T], key K, fsys fs.FS, path string, read func() (T, error)) (T, error) {
	var none T
	info, err := fs.Stat(fsys, hostfs.Name(path))
	if errors.Is(err, fs.ErrNotExist) {
		return none, nil
	}
	if err != nil {
		return none, err
	}
	if of, known := all[key]; known && of.size == info.Size() && of.at.Equal(info.ModTime()) {
		return of.held, nil
	}
	held, err := read()
	if err != nil {
		return none, err
	}
	all[key] = readFile[T]{info.Size(), info.ModTime(), held}
	return held, nil
}

// frameworkNames has the names that the plugins find, of each file until that changes.
type frameworkNames struct {
	naming.Names
	takers map[Symbol][]taker
	tags   []func(src string) []naming.Tag
	parts  []func(path, src string) []naming.Part

	mu   sync.Mutex
	code map[string][]Name
	read map[fileSource]readFile[[]Name]
	// within are the parts of the templates of the session, and readParts those of others.
	within    map[string][]naming.Part
	readParts map[string]readFile[[]naming.Part]
	// sought finds the names that templates need, until a file of the session changes.
	sought *lookup
}

func calledSymbol(class, function string) Symbol {
	of := Symbol{Kind: SymbolFunction, Class: strings.ToLower(class), Name: strings.ToLower(function)}
	if class != token.TextNone {
		of.Kind = SymbolMethod
	}
	return of
}

func newFrameworkNames(of []naming.Names) *frameworkNames {
	n := &frameworkNames{takers: map[Symbol][]taker{}, code: map[string][]Name{}, read: map[fileSource]readFile[[]Name]{}, within: map[string][]naming.Part{}, readParts: map[string]readFile[[]naming.Part]{}}
	for _, one := range of {
		n.Code = append(n.Code, one.Code...)
		n.Files = append(n.Files, one.Files...)
		n.Adding = append(n.Adding, one.Adding...)
		n.Shared = append(n.Shared, one.Shared...)
		n.Defaults = append(n.Defaults, one.Defaults...)
		n.Setting = append(n.Setting, one.Setting...)
		n.Owners = append(n.Owners, one.Owners...)
		n.Lacking = append(n.Lacking, one.Lacking...)
		if one.Tags != nil {
			n.tags = append(n.tags, one.Tags)
		}
		if one.Parts != nil {
			n.parts = append(n.parts, one.Parts)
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
	delete(n.within, hostfs.Key(path))
	n.sought = nil
}

// Names gives the names of a kind that the project gives, sorted, one that is given twice for each
// place. The files that are not PHP are looked at again each time, and read when they changed.
func (s *Session) Names(kind naming.Kind) ([]Name, error) {
	s.gate.read()
	defer s.gate.leave()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	return s.namesOf(kind)
}

// namesOf is Names for one who holds the locks.
func (s *Session) namesOf(kind naming.Kind) ([]Name, error) {
	if kind.Within() {
		return s.namesWithin(kind)
	}
	n := s.names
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
	slices.SortFunc(found, compareNames)
	return found, nil
}

func compareNames(x, y Name) int {
	return cmp.Or(cmp.Compare(x.Text, y.Text), cmp.Compare(x.Within, y.Within), cmp.Compare(x.Path, y.Path), cmp.Compare(x.Span.Start, y.Span.Start))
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
	of, err := s.givenWithin(f)
	if err != nil {
		return nil, fmt.Errorf(errNamesOf, path, err)
	}
	var found []Name
	for _, name := range slices.Concat(s.names.ofCode(f), of) {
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
	source := n.Files[at]
	return upToDate(n.read, fileSource{at, path}, fsys, path, func() (names []Name, err error) {
		err = source.Read(path, func() (string, error) { return hostfs.ReadString(fsys, path) }, func(name string, at ast.Span) {
			names = append(names, Name{Kind: source.Kind, Text: name, Path: path, Span: at})
		})
		return names, err
	})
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
	if use, ok := s.names.tagAt(seen, offset); ok {
		return use, true, nil
	}
	if use, ok, err := s.usedWithinAt(path, offset); ok || err != nil {
		return use, ok, err
	}
	if u, ok := filteredAt(seen.Tree, seen.Src, offset); ok {
		at := u.Object().Span()
		at.Start, at.End = at.Start+1, at.End-1
		use = NameUse{Text: at.Text(seen.Src), Written: seen.Src[at.Start:offset], Span: at}
		s.Read(func(in Declarations) {
			use.Kind, ok = s.names.taken(seen, in, u.Node(), filtered)
		})
		return use, ok, nil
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

// given are the arguments of a call or an attribute, whose parameters are those of by.
type given struct {
	by      codex.Member
	leading int
	args    ast.Nodes[ast.Arg]
	src     string
	// template tells that names are spelled as in a template.
	template bool
}

// filtered is the index of what a filter of a template is of, which is given before the arguments.
const filtered = -1

// parameter gives the position of the parameter that takes an argument.
func (g given) parameter(index int) int {
	if index == filtered {
		return g.leading - 1
	}
	name := g.args.At(index).Name()
	if name.IsNil() || g.by == (codex.Member{}) {
		return g.leading + index
	}
	wanted := name.Span().Text(g.src)
	if g.template {
		wanted = analyzer.TemplateParameter(g.by, wanted)
	}
	return slices.IndexFunc(slices.Collect(g.by.Params()), func(p codex.Param) bool { return p.Name() == wanted })
}

// givenStrings gives the strings that are given to a call, by their indexes.
func givenStrings(n ast.Node, src string) iter.Seq2[int, ast.Expr] {
	return func(yield func(int, ast.Expr) bool) {
		if u, ok := ast.As[ast.TemplateUse](n); ok && u.Use() == token.TemplateFilter {
			if _, ok := ast.StringValue(u.Object(), src); ok && !yield(filtered, u.Object()) {
				return
			}
		}
		for i, arg := range argsOf(n).All() {
			if _, ok := ast.StringValue(arg.Value(), src); ok && !yield(i, arg.Value()) {
				return
			}
		}
	}
}

// filteredAt gives the filter of a template that a string at an offset is given to.
func filteredAt(tree *ast.File, src string, offset uint32) (u ast.TemplateUse, ok bool) {
	if tree.Template == nil {
		return u, false
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if one, is := ast.As[ast.TemplateUse](n); is && one.Use() == token.TemplateFilter {
			if _, text := ast.StringValue(one.Object(), src); text && one.Object().Span().Start < offset && offset < one.Object().Span().End {
				u, ok = one, true
			}
		}
		return !ok
	})
	return u, ok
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

// taking gives the parameter that takes a name, and what the call is given.
func (n *frameworkNames) taking(seen Inspection, in Declarations, call ast.Node, index int) (taker, given, bool) {
	to := given{args: argsOf(call), src: seen.Src, template: call.Kind() == ast.KindTemplateUse}
	if attribute, ok := ast.As[ast.Attribute](call); ok {
		class, ok := codex.ClassNamed(attribute.Name(), codex.Source{Text: seen.Src, Names: seen.Names})
		if !ok {
			return taker{}, given{}, false
		}
		if k, ok := in.Class(class.Name); ok {
			if look, ok := k.Method(token.TextConstructor); ok {
				to.by = look.Member()
			}
		}
		t, ok := n.takenBy(calledSymbol(class.Name, token.TextConstructor), to, index)
		return t, to, ok
	}
	for _, use := range seen.Uses(call.ID()) {
		if of, ok := declared(use, in); ok {
			class := token.TextNone
			if of.Class != (codex.ClassLike{}) {
				class = of.Class.Name()
			}
			by := to
			by.by, by.leading = of.Member, use.Leading
			if t, ok := n.takenBy(calledSymbol(class, of.Member.Name()), by, index); ok {
				return t, by, true
			}
		}
		if use.Method != token.TextNone {
			if t, ok := n.takenBy(calledSymbol(use.Class, use.Method), to, index); ok {
				return t, to, true
			}
		}
	}
	return taker{}, given{}, false
}

func (n *frameworkNames) takenBy(called Symbol, by given, index int) (taker, bool) {
	takers := n.takers[called]
	if len(takers) == 0 {
		return taker{}, false
	}
	index = by.parameter(index)
	for _, t := range takers {
		if t.parameter == index {
			return t, true
		}
	}
	return taker{}, false
}

// tagAt gives the name of the component that a tag of a template has at an offset.
func (n *frameworkNames) tagAt(seen Inspection, offset uint32) (NameUse, bool) {
	for tag := range n.tagsOf(seen.Tree, seen.Src) {
		if tag.At.Start <= offset && offset <= tag.At.End {
			return NameUse{Kind: naming.Component, Text: tag.At.Text(seen.Src), Written: seen.Src[tag.At.Start:offset], Span: tag.At}, true
		}
	}
	return NameUse{}, false
}

// tagsOf gives the tags of a template that components stand for.
func (n *frameworkNames) tagsOf(tree *ast.File, src string) iter.Seq[naming.Tag] {
	return func(yield func(naming.Tag) bool) {
		if tree.Template == nil {
			return
		}
		for _, read := range n.tags {
			for _, tag := range read(src) {
				if !yield(tag) {
					return
				}
			}
		}
	}
}

// NameUses gives where the analysed files use a name of the project, between the quotes.
func (s *Session) NameUses(ctx context.Context, of NameKey) ([]Location, error) {
	if of.Kind.Within() {
		return s.usesWithin(ctx, of)
	}
	var found []Location
	for _, path := range s.Files() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if src, err := s.Source(path); err != nil {
			return nil, err
		} else if !strings.Contains(src, of.Text) {
			continue
		}
		seen, err := s.InspectUses(path)
		if err != nil {
			return nil, err
		}
		if of.Kind == naming.Component {
			for tag := range s.names.tagsOf(seen.Tree, seen.Src) {
				if tag.At.Text(seen.Src) == of.Text {
					found = append(found, Location{Path: path, Span: tag.At})
				}
			}
		}
		s.Read(func(in Declarations) {
			ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
				for i, x := range givenStrings(n, seen.Src) {
					if text, _ := ast.StringValue(x, seen.Src); text != of.Text {
						continue
					}
					if kind, ok := s.names.taken(seen, in, n, i); ok && kind == of.Kind {
						at := x.Span()
						found = append(found, Location{Path: path, Span: ast.Span{Start: at.Start + 1, End: at.End - 1}})
					}
				}
				return true
			})
		})
	}
	return found, nil
}
