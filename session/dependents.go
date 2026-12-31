package session

import (
	"cmp"
	"context"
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
	if err := g.readAll(ctx); err != nil {
		return nil, err
	}
	if g.fileUses == nil {
		l := fileUses{g: g, into: map[string][]inward{}, outside: map[string]struct{}{}, names: map[string][]inward{}, files: map[string]*codex.File{}, fanned: map[string][]*fan{}}
		if err := l.read(ctx); err != nil {
			return nil, err
		}
		g.fileUses = &l
	}
	d := dependents{fileUses: g.fileUses, open: slices.Clone(g.fileUses.unknown), seen: map[Code]struct{}{}, whole: map[string]struct{}{}, left: map[*fan][]inward{}}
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
		if _, done := d.whole[from.Path]; done && from.By != at {
			continue
		}
		d.whole[from.Path] = struct{}{}
		d.follow(from.Path, at)
	}
}

// fileUses is what leads to each file. A Graph reads it once.
type fileUses struct {
	g *Graph
	// into has the uses by the file that they lead to.
	into    map[string][]inward
	outside map[string]struct{}
	files   map[string]*codex.File
	// unknown are the uses that may be of anything of a kind, and names those of a member of that
	// name in lower case. Each is one of several that say the same.
	unknown []unresolvedUses
	names   map[string][]inward
	// fanned has the fans with code of each file.
	fanned map[string][]*fan
}

type dependents struct {
	*fileUses
	// open are the unknown uses that lead nowhere yet.
	open  []unresolvedUses
	found []Dependent
	seen  map[Code]struct{}
	whole map[string]struct{}
	// left are the uses of each fan that was followed which are in the file that was.
	left map[*fan][]inward
}

type unresolvedUses struct {
	use analyzer.Use
	in  []inward
}

func (d *dependents) take(path string, by int) {
	code := Code{Path: path}
	if _, twice := d.seen[code]; twice {
		return
	}
	d.seen[code] = struct{}{}
	_, outside := d.outside[path]
	d.found = append(d.found, Dependent{Code: code, By: by, Outside: outside})
}

func (l *fileUses) read(ctx context.Context) error {
	g := l.g
	for _, uses := range g.into {
		for _, use := range uses {
			if use.from == (Code{}) || use.by == Framework && use.kind.Outside() {
				l.outside[use.to.Path] = struct{}{}
			}
			if use.from != (Code{}) && use.from.Path != use.to.Path {
				l.into[use.to.Path] = append(l.into[use.to.Path], use)
			}
		}
	}
	for code, fanned := range g.fanned {
		for _, of := range fanned {
			if !slices.Contains(l.fanned[code.Path], of) {
				l.fanned[code.Path] = append(l.fanned[code.Path], of)
			}
		}
	}
	for _, waits := range g.registered {
		l.outside[waits.to.Path] = struct{}{}
	}
	at := map[analyzer.Use]int{}
	for _, open := range g.open {
		use := open.open
		if ofOneName(use) {
			key := token.ToLowerASCII(use.Method)
			l.names[key] = append(l.names[key], open)
			continue
		}
		use.Closure, use.Leading = 0, 0
		i, known := at[use]
		if !known {
			i, at[use] = len(l.unknown), len(l.unknown)
			l.unknown = append(l.unknown, unresolvedUses{use: use})
		}
		l.unknown[i].in = append(l.unknown[i].in, open)
	}
	g.s.Read(func(in Declarations) {
		for f := range in.Files() {
			l.files[f.Path()] = f
		}
	})
	if err := l.readStrings(ctx); err != nil {
		return err
	}
	for _, uses := range l.into {
		slices.SortStableFunc(uses, compareInward)
	}
	return nil
}

func compareInward(x, y inward) int {
	if order := compareCode(x.from, y.from); order != 0 {
		return order
	}
	return int(x.at.Start) - int(y.at.Start)
}

// ofOneName tells whether an unresolved use is of a member of one name.
func ofOneName(use analyzer.Use) bool {
	switch use.Why {
	case analyzer.UnknownValue, analyzer.UnknownHeld, analyzer.UnknownName:
		return use.Method != token.TextNone
	}
	return false
}

// readStrings finds the classes that strings name, which something outside of the project may make, and
// the templates that a call may render whose types do not tell what it is of.
func (l *fileUses) readStrings(ctx context.Context) error {
	l.g.nameTemplates()
	paths := l.g.s.Files()
	type named struct {
		uses []inward
		err  error
	}
	var failed error
	parallel.Ordered(len(paths), func(i int) (found named) {
		if ctx.Err() != nil {
			return named{err: ctx.Err()}
		}
		seen, err := l.g.s.InspectUses(paths[i])
		if err != nil {
			return named{err: err}
		}
		l.g.s.Read(func(in Declarations) { found.uses = l.named(seen, in, paths[i]) })
		return found
	}, func(_ int, found named) {
		failed = cmp.Or(failed, found.err)
		for _, use := range found.uses {
			l.into[use.to.Path] = append(l.into[use.to.Path], use)
		}
	})
	return failed
}

func (l *fileUses) named(seen Inspection, in Declarations, path string) (found []inward) {
	add := func(n ast.Node, to Code) {
		if to.Path != path {
			found = append(found, inward{from: CodeAt(seen.Scan, n.Span().Start), path: path, to: to, node: n.ID(), at: n.Span(), certainty: ByName})
		}
	}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindLiteral {
			text, _ := lexer.Unquote(n.Span().Text(seen.Src))
			class, _, _ := strings.Cut(lexer.TrimLeadingSeparator(text), token.TextDoubleColon)
			if class == token.TextNone || !lexer.IsLabelChar(class[0]) {
				return true
			}
			if k, ok := in.Class(class); ok {
				add(n, Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()})
			}
			return true
		}
		for _, kind := range l.g.s.renders.mayRender(n, seen.Src) {
			for _, arg := range argsOf(n).All() {
				text, ok := ast.StringValue(arg.Value(), seen.Src)
				if !ok {
					continue
				}
				for _, template := range l.g.templates[templateName{kind, text}] {
					add(arg.Value().Node(), Code{Path: template})
				}
			}
		}
		return true
	})
	return found
}

// leading gives the uses that lead to a file from others, those of a fan only the first time.
func (d *dependents) leading(path string) []inward {
	fanned := d.fanned[path]
	if len(fanned) == 0 {
		return d.into[path]
	}
	uses := slices.Clone(d.into[path])
	for _, of := range fanned {
		from, followed := d.left[of]
		if !followed {
			from = of.uses
		}
		var left []inward
		for _, use := range from {
			if use.from.Path == path {
				left = append(left, use)
			} else {
				uses = append(uses, use)
			}
		}
		d.left[of] = left
	}
	slices.SortStableFunc(uses, compareInward)
	return uses
}

func (d *dependents) follow(path string, by int) {
	for _, use := range d.leading(path) {
		d.add(use, by, 0)
	}
	for _, code := range codeIn(path, d.files[path]) {
		d.open = slices.DeleteFunc(d.open, func(uses unresolvedUses) bool {
			leads := mayLeadTo(uses.use, code.Symbol) && d.g.mayHold(uses.use, code.Symbol)
			if leads {
				for _, use := range uses.in {
					d.add(use, by, use.open.Why)
				}
			}
			return leads
		})
		for _, name := range namesFor(code.Symbol) {
			for _, use := range d.names[name] {
				if mayLeadTo(use.open, code.Symbol) && d.g.mayHold(use.open, code.Symbol) {
					d.add(use, by, use.open.Why)
				}
			}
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
	if _, twice := d.seen[use.from]; twice {
		return
	}
	d.seen[use.from] = struct{}{}
	_, outside := d.outside[use.from.Path]
	if _, other := d.g.others[use.from.Path]; other {
		outside = true
	}
	d.found = append(d.found, Dependent{Code: use.from, At: use.at, By: by, Why: why, Outside: outside})
}

// CodeAt gives the code of an analysed file that an offset is in.
func (s *Session) CodeAt(path string, offset uint32) (Code, error) {
	seen, err := s.Inspect(path)
	if err != nil {
		return Code{}, err
	}
	return CodeAt(seen.Scan, offset), nil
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
