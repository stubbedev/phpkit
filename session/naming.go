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
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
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
// another name there that it has for it. Above is what the name begins with that is not written, as
// auth.guards. of the key in Auth::guard('web'). A constant that holds the name has the Span of all of it.
type NameUse struct {
	NameKey
	Written string
	Span    ast.Span
	Above   string
}

// sourceNames is what a source finds in a file: the names without the prefixes that other files give
// them, and what else it says of that kind.
type sourceNames struct {
	kind   naming.Kind
	path   string
	names  []Name
	extent naming.Extent
	// fallback is that of the naming.Files that has them.
	fallback bool
}

// fileNames is what the sources find in a file of the session.
type fileNames struct {
	sources []sourceNames
	// borrows tells that a constant or a class was asked for, which another file may declare.
	borrows bool
	// beside are the files, by their hostfs.Key, whose code was read for that.
	beside []string
}

// restsOn tells whether the names may be others once some files are, any of which may declare something else.
func (f fileNames) restsOn(changed map[string]struct{}, declares bool) bool {
	return declares && f.borrows || slices.ContainsFunc(f.beside, func(key string) bool { _, is := changed[key]; return is })
}

// none tells that the code says nothing of names, whatever else the project has.
func (f fileNames) none() bool { return len(f.sources) == 0 && !f.borrows }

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
	takers map[Symbol][]naming.Taker
	// constant gives the string that a constant or the case of an enum holds.
	constant func(class, name string) (string, bool)
	// declaring gives the analysed file of a class.
	declaring func(class string) (*file, bool)
	tags      []func(src string) []naming.Tag
	parts     []func(path, src string) []naming.Part

	mu   sync.Mutex
	code map[string]fileNames
	read map[fileSource]readFile[sourceNames]
	// known are the names of the kinds that were checked, and checked those that it was asked for in each file, by its key.
	known   map[naming.Kind]knownNames
	checked map[string]map[checkedName]struct{}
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
	n := &frameworkNames{takers: map[Symbol][]naming.Taker{}, code: map[string]fileNames{}, read: map[fileSource]readFile[sourceNames]{}, known: map[naming.Kind]knownNames{}, checked: map[string]map[checkedName]struct{}{}, within: map[string][]naming.Part{}, readParts: map[string]readFile[[]naming.Part]{}}
	for _, one := range of {
		n.Code = append(n.Code, one.Code...)
		n.Files = append(n.Files, one.Files...)
		n.Adding = append(n.Adding, one.Adding...)
		n.Shared = append(n.Shared, one.Shared...)
		n.Defaults = append(n.Defaults, one.Defaults...)
		n.Setting = append(n.Setting, one.Setting...)
		n.Owners = append(n.Owners, one.Owners...)
		n.Lacking = append(n.Lacking, one.Lacking...)
		n.Checks = append(n.Checks, one.Checks...)
		if one.Tags != nil {
			n.tags = append(n.tags, one.Tags)
		}
		if one.Parts != nil {
			n.parts = append(n.parts, one.Parts)
		}
		for _, t := range one.Takers {
			called := calledSymbol(t.Class, t.Function)
			n.takers[called] = append(n.takers[called], t)
		}
	}
	return n
}

// addUnanalysed has the names that code of the project gives in files which are not analysed. They are
// read as those of packages are: once a name is given nowhere else.
func (n *frameworkNames) addUnanalysed(s *Session, of plugins.Project, analysed func(path string) bool) {
	var paths []string
	for _, path := range of.Sources {
		if !analysed(path) && !of.Autoload.Vendored(path) {
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return
	}
	list := func() ([]string, error) {
		return slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
			_, held := s.at[hostfs.Key(path)]
			return held
		}), nil
	}
	for _, code := range n.Code {
		inspect := func(path string, text naming.Text, use func(*phpfile.File)) error {
			src, err := text()
			if err != nil || !code.In(path, src) {
				return err
			}
			return phpfile.Inspect(path, src, use)
		}
		files := naming.Files{Kind: code.Kind, Packaged: true, List: list, Read: func(path string, text naming.Text, add naming.Add) error {
			return inspect(path, text, func(f *phpfile.File) { code.Read(f, add) })
		}}
		if code.Extent != nil {
			files.Extent = func(path string, text naming.Text) (extent naming.Extent, err error) {
				err = inspect(path, text, func(f *phpfile.File) { extent = code.Extent(f) })
				return extent, err
			}
		}
		n.Files = append(n.Files, files)
	}
}

func (n *frameworkNames) drop(path string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.code, hostfs.Key(path))
	delete(n.within, hostfs.Key(path))
	n.sought = nil
	clear(n.known)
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
	all, err := s.gathered(kind, true)
	if err != nil {
		return nil, err
	}
	var found, others []Name
	given := map[string]struct{}{}
	for _, of := range all {
		if of.fallback {
			others = append(others, all.named(of)...)
			continue
		}
		for _, name := range all.named(of) {
			found, given[name.Text] = append(found, name), struct{}{}
		}
	}
	for _, name := range others {
		if _, is := given[name.Text]; !is {
			found = append(found, name)
		}
	}
	slices.SortFunc(found, compareNames)
	return found, nil
}

// gathering is what all files say of the names of a kind.
type gathering []sourceNames

// gathered reads the files with the names of a kind, those of packages only if they are asked for. The
// session is locked.
func (s *Session) gathered(kind naming.Kind, packaged bool) (all gathering, err error) {
	n := s.names
	if slices.ContainsFunc(n.Code, func(c naming.Code) bool { return c.Kind == kind }) {
		paths := s.sorted()
		s.readCode(paths)
		for _, path := range paths {
			for _, of := range n.code[hostfs.Key(path)].sources {
				if of.kind == kind {
					all = append(all, of)
				}
			}
		}
	}
	for i, source := range n.Files {
		if source.Kind != kind || source.Packaged && !packaged {
			continue
		}
		paths, err := source.List()
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			of, err := n.ofFile(s.host, i, path)
			if err != nil {
				return nil, err
			}
			all = append(all, of)
		}
	}
	return all, nil
}

// readCode reads on all cores what those files give that were not read yet. Its caller has the locks.
func (s *Session) readCode(paths []string) {
	n := s.names
	var unread []*file
	for _, path := range paths {
		if _, known := n.code[hostfs.Key(path)]; !known {
			unread = append(unread, &s.files[s.at[hostfs.Key(path)]])
		}
	}
	read := make([]fileNames, len(unread))
	parallel.For(len(unread), searchGrain, func(int) func(int) {
		var room []byte
		return func(i int) { read[i] = n.inCode(unread[i], unread[i].body.into(&room)) }
	})
	for i, f := range unread {
		n.code[hostfs.Key(f.path)] = read[i]
	}
}

// prefixes gives those that the names of a file have by the files that include it, or none if nothing does.
func (g gathering) prefixes(path string, within ...string) (found []string) {
	for _, by := range g {
		for _, one := range by.extent.Includes {
			if _, in := hostfs.Within(one.Path, path); !in && !hostfs.Same(one.Path, path) || by.path == path || slices.Contains(within, by.path) {
				continue
			}
			for _, above := range g.prefixes(by.path, append(within, path)...) {
				found = append(found, above+one.Prefix)
			}
		}
	}
	if len(found) == 0 {
		return []string{token.TextNone}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// named gives the names that a file has with their prefixes.
func (g gathering) named(of sourceNames) []Name {
	if len(of.names) == 0 {
		return nil
	}
	prefixes := g.prefixes(of.path)
	if len(prefixes) == 1 && prefixes[0] == token.TextNone {
		return of.names
	}
	found := make([]Name, 0, len(prefixes)*len(of.names))
	for _, prefix := range prefixes {
		for _, name := range of.names {
			name.Text = prefix + name.Text
			found = append(found, name)
		}
	}
	return found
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
	for _, source := range s.names.ofCode(f) {
		if !slices.ContainsFunc(source.names, func(name Name) bool { return holds(name.Span, offset) }) {
			continue
		}
		all, err := s.gathered(source.kind, true)
		if err != nil {
			return nil, fmt.Errorf(errNamesOf, path, err)
		}
		of = append(of, all.named(source)...)
	}
	return slices.DeleteFunc(of, func(name Name) bool { return !holds(name.Span, offset) }), nil
}

func holds(at ast.Span, offset uint32) bool { return at.Start <= offset && offset < at.End }

// ofCode gives the names that a file of the session gives. Its caller has the locks.
func (n *frameworkNames) ofCode(f *file) []sourceNames {
	key := hostfs.Key(f.path)
	found, known := n.code[key]
	if !known {
		found = n.inCode(f, f.body.text())
		n.code[key] = found
	}
	return found.sources
}

// inCode reads the names that a file with this text gives.
func (n *frameworkNames) inCode(f *file, text string) (found fileNames) {
	var opened *phpfile.File
	for _, source := range n.Code {
		if !source.In(f.path, text) {
			continue
		}
		if opened == nil {
			opened = f.opened().Holding(func(class, name string) (string, bool) {
				found.borrows = true
				if token.IsClassFetchWord(class) {
					class = onlyClass(f.scan)
				}
				return n.constant(class, name)
			}).Beside(func(class string) (*phpfile.File, bool) {
				found.borrows = true
				other, ok := n.declaring(class)
				if !ok {
					return nil, false
				}
				if at := hostfs.Key(other.path); !slices.Contains(found.beside, at) {
					found.beside = append(found.beside, at)
				}
				return other.opened(), true
			})
		}
		of := sourceNames{kind: source.Kind, path: f.path}
		source.Read(opened, of.add)
		if source.Extent != nil {
			of.extent = source.Extent(opened)
		}
		found.sources = append(found.sources, of)
	}
	return found
}

func (of *sourceNames) add(name string, at ast.Span) {
	of.names = append(of.names, Name{Kind: of.kind, Text: name, Path: of.path, Span: at})
}

func (n *frameworkNames) ofFile(fsys fs.FS, at int, path string) (sourceNames, error) {
	source := n.Files[at]
	return upToDate(n.read, fileSource{at, path}, fsys, path, func() (of sourceNames, err error) {
		of = sourceNames{kind: source.Kind, path: path, fallback: source.Fallback}
		text := sync.OnceValues(func() (string, error) { return hostfs.ReadString(fsys, path) })
		if err = source.Read(path, text, of.add); err == nil && source.Extent != nil {
			of.extent, err = source.Extent(path, text)
		}
		return of, err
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
		s.Read(func(in Declarations) {
			var t naming.Taker
			if t, _, ok = s.names.taking(seen, in, u.Node(), filtered); ok {
				use, ok = useAt(t, at.Text(seen.Src), seen.Src, at, offset)
			}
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
		s.Read(func(in Declarations) { use, ok = s.names.heldAt(seen, in, offset) })
		return use, ok, nil
	}
	start := offset - uint32(len(arg.Partial))
	at := ast.Span{Start: start, End: start + uint32(len(arg.Text))}
	s.Read(func(in Declarations) {
		var t naming.Taker
		if t, _, ok = s.names.taking(seen, in, call, arg.Index); ok {
			use, ok = useAt(t, arg.Text, seen.Src, at, offset)
		}
	})
	return use, ok, nil
}

// useAt gives the name in a text that is written at a place, by an offset in it or right behind it.
func useAt(t naming.Taker, text, src string, at ast.Span, offset uint32) (NameUse, bool) {
	for _, part := range t.Named(text) {
		span := ast.Span{Start: at.Start + part.At.Start, End: at.Start + part.At.End}
		if reaches(span, offset) {
			return NameUse{Kind: part.Kind, Text: part.Above + part.At.Text(text), Written: src[span.Start:offset], Span: span, Above: part.Above}, true
		}
	}
	return NameUse{}, false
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

// taking gives the parameter that takes a name, and what the call is given.
func (n *frameworkNames) taking(seen Inspection, in Declarations, call ast.Node, index int) (naming.Taker, given, bool) {
	to := given{args: argsOf(call), src: seen.Src, template: call.Kind() == ast.KindTemplateUse}
	if attribute, ok := ast.As[ast.Attribute](call); ok {
		class, ok := codex.ClassNamed(attribute.Name(), codex.Source{Text: seen.Src, Names: seen.Names})
		if !ok {
			return naming.Taker{}, given{}, false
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
	return naming.Taker{}, given{}, false
}

func (n *frameworkNames) takenBy(called Symbol, by given, index int) (naming.Taker, bool) {
	takers := n.takers[called]
	if len(takers) == 0 {
		return naming.Taker{}, false
	}
	index = by.parameter(index)
	for _, t := range takers {
		if t.Takes(index) {
			return t, true
		}
	}
	return naming.Taker{}, false
}

// tagAt gives the name of the component that a tag of a template has at an offset.
func (n *frameworkNames) tagAt(seen Inspection, offset uint32) (NameUse, bool) {
	for tag := range n.tagsOf(seen.Tree, seen.Src) {
		if tag.At.Start <= offset && offset <= tag.At.End {
			return NameUse{Kind: naming.Component, Text: componentOf(tag, seen.Src), Written: seen.Src[tag.At.Start:offset], Span: tag.At}, true
		}
	}
	return NameUse{}, false
}

// componentOf gives the name of the component that a tag stands for.
func componentOf(tag naming.Tag, src string) string { return cmp.Or(tag.Name, tag.At.Text(src)) }

// tagsOf gives the tags of a template that components stand for.
func (n *frameworkNames) tagsOf(tree *ast.File, src string) iter.Seq[naming.Tag] {
	return func(yield func(naming.Tag) bool) {
		if tree.Template == nil {
			return
		}
		for tag := range n.tagsIn(src) {
			if !yield(tag) {
				return
			}
		}
	}
}

// tagsIn is tagsOf for the text of a template.
func (n *frameworkNames) tagsIn(src string) iter.Seq[naming.Tag] {
	return func(yield func(naming.Tag) bool) {
		for _, read := range n.tags {
			for _, tag := range read(src) {
				if !yield(tag) {
					return
				}
			}
		}
	}
}

// tagged tells whether a tag in the text of a template stands for a component.
func (n *frameworkNames) tagged(src, component string) bool {
	for tag := range n.tagsIn(src) {
		if componentOf(tag, src) == component {
			return true
		}
	}
	return false
}

// NameUses gives where the analysed files use a name of the project, between the quotes.
func (s *Session) NameUses(ctx context.Context, of NameKey) ([]Location, error) {
	if of.Kind.Within() {
		return s.usesWithin(ctx, of)
	}
	needles := s.writtenAs(of)
	paths := s.mentioning(func(f *file, text string) bool {
		return slices.ContainsFunc(needles, func(needle string) bool { return strings.Contains(text, needle) }) ||
			of.Kind == naming.Component && f.body.template && s.names.tagged(text, of.Text)
	})
	var found []Location
	err := inspectAll(ctx, s, paths, s.InspectUses, func(i int, seen Inspection) (here []Location, uses bool) {
		if of.Kind == naming.Component {
			for tag := range s.names.tagsOf(seen.Tree, seen.Src) {
				if componentOf(tag, seen.Src) == of.Text {
					here = append(here, Location{Path: paths[i], Span: tag.At})
				}
			}
		}
		s.Read(func(in Declarations) {
			for held := range s.names.held(seen, in, func(text string) bool { return strings.Contains(text, needles[0]) }) {
				if held.name() == of {
					here = append(here, Location{Path: paths[i], Span: held.span()})
				}
			}
		})
		slices.SortStableFunc(here, func(x, y Location) int { return cmp.Compare(x.Span.Start, y.Span.Start) })
		return here, len(here) > 0
	}, func(_ string, here []Location) { found = append(found, here...) })
	if err != nil {
		return nil, err
	}
	return found, nil
}
