package session

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/token"
)

// Dependent is code that may do something else once a file does. By is the step of the code that it
// leads to, or its own place for the files that were asked for, and At is what leads there. Why
// has the reason where it is not known that it does, and is 0 where it is. Outside tells that
// a framework may run code of the file without the project having it do so.
type Dependent struct {
	Code
	At      ast.Span
	By      int
	Why     analyzer.Unknown
	Outside bool
}

// Dependents gives the files with all code that needs one of them, whatever it is that it needs,
// and what needs that in turn: a class that is named, also in a string, a member, an included file. It goes on from
// the whole file of the code that through accepts, and gives the rest without going on. Everything
// that may lead to a file is taken to do so, so code that is not there does not need the files unless
// something outside of the project has it do so. The error is that of ctx.
func (g *Graph) Dependents(ctx context.Context, through func(Code) bool, paths ...string) ([]Dependent, error) {
	if err := g.readWhole(ctx); err != nil {
		return nil, err
	}
	if g.fileUses == nil {
		l := fileUses{g: g, into: map[uint32][]edgeID{}, texts: map[uint32][]inward{}, outside: map[uint32]struct{}{}, files: map[string]*codex.File{}, fanned: map[uint32][]uint32{}}
		if err := l.read(ctx); err != nil {
			return nil, err
		}
		g.fileUses = &l
	}
	d := dependents{fileUses: g.fileUses, open: openFor{usage: &g.usage}, seen: map[uint32]struct{}{}, whole: map[uint32]struct{}{}, left: map[uint32][]edgeID{}}
	for _, path := range paths {
		d.take(path, len(d.found))
	}
	for at := 0; ; at++ {
		if at == len(d.found) {
			return d.found, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		from := d.found[at]
		if from.By != at && !through(from.Code) {
			continue
		}
		file := g.codes.names.number(from.Path)
		if _, done := d.whole[file]; done && from.By != at {
			continue
		}
		d.whole[file] = struct{}{}
		d.follow(file, at)
	}
}

// fileUses is what leads to each file, by the number of its path. A Graph reads it once.
type fileUses struct {
	g *Graph
	// into has the uses by the file that they lead to, but for those of the fans, and texts those by a
	// class or a template that a string names.
	into    map[uint32][]edgeID
	texts   map[uint32][]inward
	outside map[uint32]struct{}
	// fanned has the fans with code of each file.
	fanned map[uint32][]uint32
	// files are those that declare something, by their paths, as many of them have no number.
	files map[string]*codex.File
}

type dependents struct {
	*fileUses
	// open gives the unknown uses that led nowhere yet.
	open  openFor
	found []Dependent
	// seen has the numbers of the code that was found, and whole those of the files that were followed.
	seen  map[uint32]struct{}
	whole map[uint32]struct{}
	// left are the uses of each fan that was followed which are in the file that was.
	left map[uint32][]edgeID
}

func (d *dependents) take(path string, by int) {
	code := Code{Path: path}
	of := d.g.codes.number(code)
	if _, twice := d.seen[of]; twice {
		return
	}
	d.seen[of] = struct{}{}
	_, outside := d.outside[d.g.codes.file(of)]
	d.found = append(d.found, Dependent{Code: code, By: by, Outside: outside})
}

func (l *fileUses) read(ctx context.Context) error {
	g := l.g
	for code := range g.into.itself {
		l.outside[g.codes.file(code)] = struct{}{}
	}
	for i, e := range g.edges.all() {
		from := g.codes.file(e.from)
		for code := range g.codesOf(e) {
			to := g.codes.file(code)
			if e.by == Framework && e.kind.Outside() {
				l.outside[to] = struct{}{}
			}
			if into := l.into[to]; from != to && (len(into) == 0 || into[len(into)-1] != i) {
				l.into[to] = append(into, i)
			}
		}
	}
	for of := range uint32(g.into.fans.len()) {
		first, isUsed := firstOf(g.into.fans.of(of))
		if !isUsed {
			continue
		}
		framework := g.edges.at(first).by == Framework
		for _, to := range g.fans.all[of].members {
			file := g.codes.file(to.code)
			if framework && to.kind.Outside() {
				l.outside[file] = struct{}{}
			}
			if fanned := l.fanned[file]; len(fanned) == 0 || fanned[len(fanned)-1] != of {
				l.fanned[file] = append(fanned, of)
			}
		}
	}
	for _, waits := range g.registered {
		l.outside[g.codes.names.number(waits.to.Path)] = struct{}{}
	}
	g.s.Read(func(in Declarations) {
		for f := range in.Files() {
			l.files[f.Path()] = f
		}
	})
	return l.readStrings(ctx)
}

func compareInward(x, y inward) int {
	if order := compareCode(x.from, y.from); order != 0 {
		return order
	}
	return int(x.at.Start) - int(y.at.Start)
}

// readStrings finds the classes that strings name, which something outside of the project may make, and
// the templates that a call may render whose types do not tell what it is of.
func (l *fileUses) readStrings(ctx context.Context) error {
	l.g.nameTemplates()
	all := l.g.s.Files()
	paths := slices.DeleteFunc(slices.Clone(all), func(path string) bool {
		_, known := l.g.texts[path]
		return known
	})
	type named struct {
		uses []inward
		err  error
	}
	var failed error
	parallel.OrderedByCost(l.g.s.costs(paths), func(i int) (found named) {
		if ctx.Err() != nil {
			return named{err: ctx.Err()}
		}
		l.g.reading(paths[i], func(in *codex.Codebase) {
			f, err := l.g.s.file(paths[i])
			if err != nil {
				found.err = fmt.Errorf(errSource, paths[i], err)
				return
			}
			found.uses = l.named(f, in)
		})
		return found
	}, func(i int, found named) {
		failed = cmp.Or(failed, found.err)
		if found.err == nil {
			l.g.texts[paths[i]] = found.uses
		}
	})
	for _, path := range all {
		for _, use := range l.g.texts[path] {
			to := l.g.codes.names.number(use.to.Path)
			l.texts[to] = append(l.texts[to], use)
		}
	}
	return failed
}

func (l *fileUses) named(f *file, in Declarations) (found []inward) {
	tree, _ := f.read()
	src := f.body.text()
	add := func(n ast.Node, to Code) {
		if to.Path != f.path {
			found = append(found, inward{from: CodeAt(f.scan, n.Span().Start), path: f.path, to: to, node: n.ID(), at: n.Span(), certainty: ByName})
		}
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindLiteral {
			text, _ := lexer.Unquote(n.Span().Text(src))
			class, _, _ := strings.Cut(lexer.TrimLeadingSeparator(text), token.TextDoubleColon)
			if class == token.TextNone || !lexer.IsLabelChar(class[0]) {
				return true
			}
			if k, ok := in.Class(class); ok {
				add(n, Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()})
			}
			return true
		}
		for _, kind := range l.g.s.renders.mayRender(n, src) {
			for _, arg := range argsOf(n).All() {
				text, ok := ast.StringValue(arg.Value(), src)
				if !ok {
					continue
				}
				for _, template := range l.g.listed.templates()[templateName{kind, text}] {
					add(arg.Value().Node(), Code{Path: template})
				}
			}
		}
		return true
	})
	return found
}

// leading gives the uses that lead to a file from others, those of a fan only the first time.
func (d *dependents) leading(file uint32) []inward {
	uses := make([]inward, 0, len(d.into[file])+len(d.texts[file]))
	for _, id := range d.into[file] {
		uses = append(uses, d.g.inward(id))
	}
	uses = append(uses, d.texts[file]...)
	for _, of := range d.fanned[file] {
		from := d.g.into.fans.of(of)
		if left, followed := d.left[of]; followed {
			from = slices.Values(left)
		}
		var left []edgeID
		for id := range from {
			if d.g.codes.file(d.g.edges.at(id).from) == file {
				left = append(left, id)
			} else {
				uses = append(uses, d.g.inward(id))
			}
		}
		d.left[of] = left
	}
	slices.SortStableFunc(uses, compareInward)
	return uses
}

func (d *dependents) follow(file uint32, by int) {
	for _, use := range d.leading(file) {
		d.add(use, by, 0)
	}
	path := d.g.codes.names.all[file]
	for _, code := range codeIn(path, d.files[path]) {
		for _, id := range d.open.next(code.Symbol) {
			use := d.g.inward(id)
			d.add(use, by, use.open.Why)
		}
	}
}

// namesFor gives the names, in lower case, by which an unresolved use may be of a symbol.
func namesFor(of Symbol) []string {
	if of.Kind == SymbolClass {
		return []string{token.TextConstructor}
	}
	all := []string{token.ToLowerASCII(of.Name)}
	for newer, older := range olderMethods {
		if of.sameName(older) {
			all = append(all, token.ToLowerASCII(newer))
		}
	}
	return all
}

func (d *dependents) add(use inward, by int, why analyzer.Unknown) {
	of := d.g.codes.number(use.from)
	if _, twice := d.seen[of]; twice {
		return
	}
	d.seen[of] = struct{}{}
	_, outside := d.outside[d.g.codes.file(of)]
	if _, other := d.g.others[use.from.Path]; other {
		outside = true
	}
	d.found = append(d.found, Dependent{Code: use.from, At: use.at, By: by, Why: why, Outside: outside})
}

// CodeAt gives the code of an analysed file that an offset is in.
func (s *Session) CodeAt(path string, offset uint32) (Code, error) {
	if src, ok := s.written(path); ok {
		read, err := s.templates.declare(path, src)
		if err != nil {
			return Code{}, fmt.Errorf(errSource, path, err)
		}
		return CodeAt(read.Scan, offset), nil
	}
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return Code{}, fmt.Errorf(errSource, path, err)
	}
	return CodeAt(f.scan, offset), nil
}

// Named gives what a text names as code does: Class::method, Class::$property, Class::CONSTANT, and a
// class, a function or a constant by its full name. A member is given with the class that declares it.
func Named(in Declarations, text string) (found []Symbol) {
	text = strings.TrimSuffix(lexer.TrimLeadingSeparator(strings.TrimSpace(text)), callMark)
	class, member, ofClass := strings.CutLast(text, token.TextDoubleColon)
	if !ofClass {
		if k, ok := in.Class(text); ok {
			found = append(found, Symbol{Kind: SymbolClass, Name: k.Name()})
		}
		if fn, ok := in.Function(text); ok {
			found = append(found, SymbolOf(codex.ClassLike{}, fn))
		}
		if constant, ok := in.Constant(text); ok {
			found = append(found, Symbol{Kind: SymbolConstant, Name: constant.Name()})
		}
		return found
	}
	k, ok := in.Class(class)
	if !ok {
		return nil
	}
	name, property := strings.CutPrefix(member, token.TextVariablePrefix)
	kinds := []SymbolKind{SymbolMethod, SymbolClassConstant}
	if property {
		kinds = []SymbolKind{SymbolProperty}
	}
	for _, kind := range kinds {
		if look, ok := declares(k, Symbol{Kind: kind, Class: k.Name(), Name: name}); ok {
			found = append(found, SymbolOf(look.Declaring(), look.Member()))
		}
	}
	return found
}

const callMark = "()"

// Qualified writes a symbol so that Named finds it: App\Shop::$name for a property.
func (s Symbol) Qualified() string {
	switch {
	case s.Class == token.TextNone:
		return s.Name
	case s.Kind == SymbolProperty:
		return s.Class + token.TextDoubleColon + token.TextVariablePrefix + s.Name
	}
	return s.Class + token.TextDoubleColon + s.Name
}

// Environment gives patterns, as fs.Glob takes them in the directory of the project, of the files that set it up on one
// machine, such as .env. Version control mostly leaves them out, and what is not there now may come to be.
func (s *Session) Environment() []string { return slices.Clone(s.environment) }

// Templates gives the template languages of the project, as changes.Of asks for.
func (s *Session) Templates() plugins.Templates { return s.templates.Templates }
