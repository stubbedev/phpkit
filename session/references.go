package session

import (
	"cmp"
	"context"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type SymbolKind uint8

const (
	SymbolClass SymbolKind = iota
	SymbolFunction
	SymbolConstant
	SymbolMethod
	SymbolProperty
	// SymbolClassConstant is of a constant of a class or a case of an enum.
	SymbolClassConstant
	// SymbolVariable is of a variable or a parameter. $this and the superglobals are none.
	SymbolVariable
	symbolKinds
)

const (
	textSymbolClass         = "class"
	textSymbolFunction      = "function"
	textSymbolConstant      = "constant"
	textSymbolMethod        = "method"
	textSymbolProperty      = "property"
	textSymbolClassConstant = "class constant"
	textSymbolVariable      = "variable"
)

var symbolKindTexts = [symbolKinds]string{
	SymbolClass: textSymbolClass, SymbolFunction: textSymbolFunction, SymbolConstant: textSymbolConstant,
	SymbolMethod: textSymbolMethod, SymbolProperty: textSymbolProperty, SymbolClassConstant: textSymbolClassConstant,
	SymbolVariable: textSymbolVariable,
}

func (k SymbolKind) String() string { return symbolKindTexts[k] }

var memberSymbols = map[symbols.MemberKind]SymbolKind{
	symbols.Method: SymbolMethod, symbols.Property: SymbolProperty, symbols.Constant: SymbolClassConstant, symbols.Case: SymbolClassConstant,
}

var namedSymbols = map[names.Symbol]SymbolKind{names.Class: SymbolClass, names.Function: SymbolFunction, names.Constant: SymbolConstant}

// Symbol is something that code declares under a name. Class is the class, interface,
// trait or enum that declares a member, and empty for the rest. Scope is the code that has a
// variable: a function, method, hook or closure, an arrow function for its parameters, and
// the whole file for what is outside of them. A closure shares what it takes by use.
type Symbol struct {
	Kind        SymbolKind
	Class, Name string
	Scope       Location
}

func (s Symbol) sameName(name string) bool {
	switch s.Kind {
	case SymbolProperty, SymbolClassConstant, SymbolConstant, SymbolVariable:
		return s.Name == name
	}
	return token.EqualFoldASCII(s.Name, name)
}

// writes tells whether a name without its namespace, as code writes it, is that of the symbol.
func (s Symbol) writes(name string) bool {
	s.Name = lexer.LastSegment(s.Name)
	return s.sameName(name)
}

// Location is where a name is written, without the $ of a variable and the namespace.
type Location struct {
	Path string
	Span ast.Span
}

type ReferenceKind uint8

const (
	// ReferenceDeclares is of the name in a declaration, also of a method that overrides
	// the one asked for or is overridden by it.
	ReferenceDeclares ReferenceKind = iota
	// ReferenceNames is of the name where it is used.
	ReferenceNames
	// ReferenceImplies is of a use without the name: under an alias, by a name that is
	// computed, or of a method that PHP calls by itself.
	ReferenceImplies
	// ReferenceMayName is of the same name on an object that is not known, and of a string
	// with the name of the class. For a variable it is of what may use any by its name, as
	// $$name, extract(), eval() and an include do, and of a global one in other code.
	ReferenceMayName
	referenceKinds
)

const (
	textReferenceDeclares = "declares"
	textReferenceNames    = "names"
	textReferenceImplies  = "implies"
	textReferenceMayName  = "may name"
)

var referenceKindTexts = [referenceKinds]string{
	ReferenceDeclares: textReferenceDeclares, ReferenceNames: textReferenceNames,
	ReferenceImplies: textReferenceImplies, ReferenceMayName: textReferenceMayName,
}

func (k ReferenceKind) String() string { return referenceKindTexts[k] }

// Reference is one place of a symbol. Node is what names or uses it there, as the
// call of a function or a method, and none in a declaration and a docblock. Value is the
// expression that gives the symbol its value there, if one does: what is assigned to it, what
// a call gives the parameter by its name, or the default or value in the declaration. Key
// is of a variable that compact() is given, as its name is then a key of the array too. Writes
// tells that the symbol gets a value there, also one that no expression gives: that of ++, of
// .= or of a foreach, or a part of an array.
type Reference struct {
	Location
	Kind  ReferenceKind
	Node  ast.NodeID
	Value ast.NodeID
	Key   bool
	// Writes is not set where a declaration leaves the symbol without a value.
	Writes bool
	// Prefix is what a template leaves out of the name, as "get" where it writes title for getTitle().
	Prefix string
}

// writing gives what is written at a reference for a symbol of another name.
func (r Reference) writing(name string) string {
	if short, ok := (analyzer.Reading{Kind: analyzer.ReadMethod, Prefix: r.Prefix}).Short(name); ok {
		return short
	}
	return name
}

// SymbolsAt gives what the name at an offset of a file declares or stands for: several
// where an object may be of several classes. In a docblock it knows classes and variables.
func (s *Session) SymbolsAt(path string, offset uint32) ([]Symbol, error) {
	seen, err := s.InspectUses(path)
	if err != nil {
		return nil, err
	}
	var found []Symbol
	add := func(sym Symbol) {
		if !slices.Contains(found, sym) {
			found = append(found, sym)
		}
	}
	holds := func(at ast.Span) bool { return at.Start <= offset && offset < at.End }
	s.Read(func(in Declarations) {
		for class := range seen.Scan.Classes() {
			for m := range class.Members(codex.Unnoted{}) {
				if m.Origin() == codex.Declared && holds(m.NameSpan()) {
					add(SymbolOf(class, m))
					return
				}
			}
		}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			if !holds(n.Span()) {
				return false
			}
			for _, arg := range ast.ArgsOf(n).Args().All() {
				if !arg.Name().IsNil() && holds(arg.Name().Span()) {
					parametersNamed(seen, n, arg.Name().Span().Text(seen.Src), in, add)
				}
			}
			if r, ok := seen.Names.Lookup(n.ID()); ok {
				add(Symbol{Kind: namedSymbols[r.Symbol], Name: resolvedName(r, in)})
				return true
			}
			if at, written := writtenName(n, seen.Src); written == token.TextNone || !holds(at) {
				return true
			}
			for _, use := range seen.Uses(n.ID()) {
				if of, ok := declared(use, in); ok {
					add(SymbolOf(of.Class, of.Member))
				}
			}
			return true
		})
		for at, name := range namesInDocs(seen) {
			if k, ok := in.Class(name); ok && holds(at) {
				add(Symbol{Kind: SymbolClass, Name: k.Name()})
			}
		}
		for at, look := range mentioned(seen, in) {
			if holds(at) {
				add(SymbolOf(look.Declaring(), look.Member()))
			}
		}
		for at, name := range functionsMentioned(seen, in) {
			if holds(at) {
				add(Symbol{Kind: SymbolFunction, Name: name})
			}
		}
	})
	for _, v := range variablesOf(seen) {
		if holds(v.at) && v.named() {
			add(v.symbol(path))
		}
	}
	// The name of a magic constant is a keyword, which names nothing where it is declared.
	if of, ok := stubOf(path); ok && len(found) == 0 {
		if at, ok := s.Declaration(of); ok && holds(at.Span) {
			add(of)
		}
	}
	return found, nil
}

// Declaration tells where a symbol is declared. For what PHP itself declares that is a path of
// which only Source has the text.
// A variable is where the code first gives it a value: as a parameter, or by a write.
func (s *Session) Declaration(of Symbol) (at Location, ok bool) {
	if of.Kind == SymbolVariable {
		return s.variableDeclared(of)
	}
	s.Read(func(in Declarations) { at, ok = declarationOf(of, in) })
	return at, ok
}

// declarationOf gives where anything but a variable is declared, of PHP itself in its stub.
func declarationOf(of Symbol, in Declarations) (at Location, ok bool) {
	if at, ok = declaredIn(of, in); ok && at.Path == builtins.Path {
		at = stubbed(of, in)
	}
	return at, ok
}

// declaredIn gives where anything but a variable is declared.
func declaredIn(of Symbol, in Declarations) (Location, bool) {
	switch of.Kind {
	case SymbolClass:
		if k, found := in.Class(of.Name); found {
			return Location{Path: k.Decl().File().Path(), Span: k.Decl().NameSpan()}, true
		}
	case SymbolConstant:
		if c, found := in.Constant(of.Name); found {
			return Location{Path: c.File().Path(), Span: c.NameSpan()}, true
		}
	case SymbolFunction:
		if fn, found := in.Function(of.Name); found {
			return memberAt(fn), true
		}
	default:
		if k, found := in.Class(of.Class); found {
			if look, found := declares(k, of); found {
				return memberAt(look.Member()), true
			}
		}
	}
	return Location{}, false
}

// References finds where the project declares and uses any of the symbols, in the order of
// Files. A rename writes the new name at each that ReferenceDeclares or ReferenceNames;
// those that ReferenceImplies keep working or have to be looked at, and those that
// ReferenceMayName are not known. A member comes with those it overrides, implements or
// that do so to it, as they have to keep the same name, and a promoted property with the
// parameter that it is. Search tells where it looks. The error is that of ctx, which ends the search.
func (s *Session) References(ctx context.Context, in Search, of ...Symbol) ([]Reference, error) {
	_, found, err := s.search(ctx, in, of)
	if err != nil {
		return nil, err
	}
	return found, nil
}

// ReferencesIn is References in one file only, which may be one that PHP or a plugin declares.
func (s *Session) ReferencesIn(path string, of ...Symbol) ([]Reference, error) {
	seen, err := s.InspectUses(path)
	if err != nil {
		return nil, err
	}
	found := s.findIn(s.widened(of), path, seen)
	if _, ok := s.written(path); ok {
		for _, one := range of {
			if at, ok := s.Declaration(one); ok && at.Path == path {
				found = append(found, Reference{Location: at, Kind: ReferenceDeclares})
			}
		}
	}
	return found, nil
}

func (s *Session) search(ctx context.Context, in Search, of []Symbol) (search *referenceSearch, found []Reference, err error) {
	search = s.widened(of)
	if path, ok := search.onlyIn(); ok {
		if seen, err := s.InspectUses(path); err == nil {
			found = s.findIn(search, path, seen)
		}
		return search, found, ctx.Err()
	}
	err = inspectAll(ctx, s, s.naming(in, search), s.InspectUses, func(path string, seen Inspection) []Reference { return s.findIn(search, path, seen) },
		func(_ string, here []Reference) { found = append(found, here...) })
	return search, found, err
}

// findIn only reads the search, which all files share.
func (s *Session) findIn(search *referenceSearch, path string, seen Inspection) (found []Reference) {
	s.Read(func(in Declarations) {
		f := &fileReferences{referenceSearch: search, path: path, seen: seen, in: in, calls: map[ast.NodeID]ast.NodeID{}, values: map[uint32]ast.NodeID{}, written: map[uint32]bool{}}
		f.find()
		found = f.found
	})
	return found
}

// widened starts a search with all that has to keep the name of the symbols.
func (s *Session) widened(of []Symbol) *referenceSearch {
	search := &referenceSearch{of: slices.Clone(of), members: map[Location]bool{}, parameters: map[Location][]string{}, related: map[Location][]string{}, globals: map[Symbol]bool{}, families: map[string]struct{}{}}
	for widened := 0; widened < len(search.of); {
		next := search.of[widened]
		widened++
		if next.Kind == SymbolVariable {
			s.widenVariable(search, next)
			continue
		}
		s.Read(func(in Declarations) { search.widen(next, in) })
	}
	return search
}

type referenceSearch struct {
	of      []Symbol
	members map[Location]bool
	// parameters holds the names of parameters by the function or method that has them, and
	// related by the methods that may run in its place or for which it does.
	parameters, related map[Location][]string
	// globals tells of the variables whether other files may mean the same.
	globals map[Symbol]bool
	// families are the classes that have one of the members.
	families map[string]struct{}
	// implicit tells of a method that PHP calls by itself, where nothing of its name is written.
	implicit bool
}

// onlyIn gives the file that has all there is to find: that of the variables of its functions.
func (r *referenceSearch) onlyIn() (path string, ok bool) {
	if len(r.of) == 0 || len(r.parameters) > 0 {
		return token.TextNone, false
	}
	path = r.of[0].Scope.Path
	return path, !slices.ContainsFunc(r.of, func(of Symbol) bool {
		return of.Kind != SymbolVariable || r.globals[of] || of.Scope.Path != path
	})
}

func (r *referenceSearch) include(of Symbol) {
	if !slices.Contains(r.of, of) {
		r.of = append(r.of, of)
	}
}

// widen takes in all declarations that have to keep the name of a member.
func (r *referenceSearch) widen(of Symbol, in Declarations) {
	if of.Class == token.TextNone {
		if fn, ok := in.Function(of.Name); ok && of.Kind == SymbolFunction {
			r.members[memberAt(fn)] = true
		}
		return
	}
	pending, asked := []string{of.Class}, map[string]bool{}
	for len(pending) > 0 {
		class := pending[0]
		pending = pending[1:]
		k, ok := in.Class(class)
		if !ok || asked[k.Name()] {
			continue
		}
		asked[k.Name()] = true
		look, ok := declares(k, of)
		if !ok {
			continue
		}
		r.members[memberAt(look.Member())] = true
		r.families[k.Name()] = struct{}{}
		r.implicit = r.implicit || of.Kind == SymbolMethod && runsUnasked(look, in)
		if of.Kind == SymbolProperty && look.Member().Flags()&symbols.Promoted != 0 {
			if constructor, ok := k.Method(token.TextConstructor); ok {
				r.include(Symbol{Kind: SymbolVariable, Name: of.Name, Scope: codeAtMember(constructor.Member())})
			}
		}
		pending = append(pending, look.Declaring().Name())
		for _, user := range in.TraitUsers(k.Name()) {
			pending = append(pending, user.Class.Name())
		}
		if look.Visibility() == symbols.Private {
			continue
		}
		subtypes, _ := in.Subtypes(k.Name())
		for _, sub := range subtypes {
			pending = append(pending, sub.Name())
		}
		for ancestor := range k.Ancestors() {
			pending = append(pending, ancestor.Name())
		}
	}
}

// runsUnasked tells of a method that PHP calls by itself, as those of its interfaces. A constructor
// is not one, as what makes an object names the class.
func runsUnasked(method codex.Lookup, in Declarations) bool {
	name := method.Member().Name()
	return magic(name) && !token.EqualFoldASCII(name, token.TextConstructor) ||
		method.Declaring().Kind() == symbols.Interface && in.Builtin(method.Member().File())
}

type fileReferences struct {
	*referenceSearch
	path string
	seen Inspection
	in   Declarations
	// calls are those of functions, by the name they call.
	calls map[ast.NodeID]ast.NodeID
	// values are the expressions that give something its value, by where the name of that ends.
	values map[uint32]ast.NodeID
	// written are the places where the names end of what is written to.
	written map[uint32]bool
	found   []Reference
}

func (f *fileReferences) find() {
	f.declarations()
	f.docblocks()
	f.variables()
	ast.Walk(f.seen.Tree.Program(), func(n ast.Node) bool {
		f.used(n)
		return true
	})
	f.namesResolved()
	here := f.found
	if len(here) == 0 {
		return
	}
	ast.Walk(f.seen.Tree.Program(), func(n ast.Node) bool {
		f.gives(n)
		return true
	})
	for i, r := range here {
		here[i].Value = f.values[r.Span.End]
		here[i].Writes = here[i].Value != 0 || f.written[r.Span.End]
	}
	slices.SortStableFunc(here, func(x, y Reference) int {
		return cmp.Or(cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(x.Span.End, y.Span.End), cmp.Compare(x.Kind, y.Kind))
	})
	f.found = slices.CompactFunc(here, func(x, y Reference) bool { return x.Span == y.Span })
}

// gives notes the expressions that a node gives to something with a name as its value.
func (f *fileReferences) gives(n ast.Node) {
	given := func(name ast.Span, value ast.Expr) {
		if !value.IsNil() {
			f.values[name.End] = value.ID()
		}
	}
	if n.Kind() != ast.KindUnset {
		codex.WriteTargets(n, func(target ast.Expr) {
			if !target.IsNil() {
				f.written[f.nameEnd(codex.OffsetsRemoved(target))] = true
			}
		})
	}
	switch n.Kind() {
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		if name, written := writtenName(as.Target().Node(), f.seen.Src); as.Op() == token.Equals && (written != token.TextNone || as.Target().Kind() == ast.KindVariable) {
			given(name, as.Value())
		}
	case ast.KindArg:
		if arg := ast.Narrow[ast.Arg](n); !arg.Name().IsNil() {
			given(arg.Name().Span(), arg.Value())
		}
	case ast.KindParam:
		p := ast.Narrow[ast.Param](n)
		given(p.Var().Span(), p.Default())
	case ast.KindStaticVar:
		v := ast.Narrow[ast.StaticVar](n)
		given(v.Var().Span(), v.Default())
	case ast.KindPropertyItem:
		item := ast.Narrow[ast.PropertyItem](n)
		given(item.Var().Span(), item.Default())
	case ast.KindConstItem:
		item := ast.Narrow[ast.ConstItem](n)
		given(item.Name().Span(), item.Value())
	case ast.KindEnumCase:
		c := ast.Narrow[ast.EnumCase](n)
		given(c.Name().Span(), c.Value())
	}
}

func (f *fileReferences) nameEnd(e ast.Expr) uint32 {
	at, _ := writtenName(e.Node(), f.seen.Src)
	return at.End
}

func (f *fileReferences) add(kind ReferenceKind, at ast.Span, node ast.NodeID) {
	f.found = append(f.found, Reference{Kind: kind, Path: f.path, Span: at, Node: node})
}

func (f *fileReferences) declarations() {
	for at := range f.members {
		if at.Path == f.path {
			f.add(ReferenceDeclares, at.Span, 0)
		}
	}
	for _, of := range f.of {
		switch of.Kind {
		case SymbolClass:
			for c := range f.seen.Scan.Classes() {
				if of.sameName(c.Name()) {
					f.add(ReferenceDeclares, c.NameSpan(), 0)
				}
			}
		case SymbolConstant:
			for c := range f.seen.Scan.Constants() {
				if of.sameName(c.Name()) {
					f.add(ReferenceDeclares, c.NameSpan(), 0)
				}
			}
		}
	}
}

func (f *fileReferences) namesResolved() {
	for id, r := range f.seen.Names.All() {
		if r.Role == names.Declaration {
			continue
		}
		name := resolvedName(r, f.in)
		for _, of := range f.of {
			if of.Class == token.TextNone && of.Kind == namedSymbols[r.Symbol] && of.sameName(name) {
				f.named(of, f.seen.Tree.Node(id).Span(), cmp.Or(f.calls[id], id))
			}
		}
	}
}

// named adds a name, which may be qualified, or an alias.
func (f *fileReferences) named(of Symbol, at ast.Span, node ast.NodeID) {
	last := at
	last.Start = at.End - uint32(len(lexer.LastSegment(at.Text(f.seen.Src))))
	if of.writes(last.Text(f.seen.Src)) {
		f.add(ReferenceNames, last, node)
		return
	}
	f.add(ReferenceImplies, at, node)
}

func (f *fileReferences) docblocks() {
	if len(f.members) > 0 {
		for at, look := range mentioned(f.seen, f.in) {
			if _, wanted := f.members[memberAt(look.Member())]; wanted {
				f.add(ReferenceNames, at, 0)
			}
		}
	}
	if slices.ContainsFunc(f.of, func(of Symbol) bool { return of.Kind == SymbolFunction }) {
		for at, name := range functionsMentioned(f.seen, f.in) {
			for _, of := range f.of {
				if of.Kind == SymbolFunction && of.sameName(name) {
					f.named(of, at, 0)
				}
			}
		}
	}
	if !slices.ContainsFunc(f.of, func(of Symbol) bool { return of.Kind == SymbolClass }) {
		return
	}
	for at, name := range namesInDocs(f.seen) {
		for _, of := range f.of {
			if of.Kind == SymbolClass && of.sameName(name) {
				f.named(of, at, 0)
			}
		}
	}
}

// namesInDocs gives the names that types in the docblocks of a file have, and those that tags like
// @see point at, as those of classes.
func namesInDocs(seen Inspection) iter.Seq2[ast.Span, string] {
	return func(yield func(ast.Span, string) bool) {
		var doc phpdoc.Doc
		for comment := range seen.Tree.Docs() {
			doc.Parse(seen.Src, comment.Doc)
			for name := range doc.Names() {
				if !yield(name.Span(), seen.Names.Class(name.Text(), comment.Next)) {
					return
				}
			}
			for m := range phpdoc.Mentions(seen.Src, comment.Doc) {
				if (!m.Call || m.Member.Start < m.Member.End) && !yield(m.Name, seen.Names.Class(m.Name.Text(seen.Src), comment.Next)) {
					return
				}
			}
		}
	}
}

func (f *fileReferences) used(n ast.Node) {
	at, written := writtenName(n, f.seen.Src)
	if callsName(n) {
		f.calls[ast.Narrow[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee()).Name().ID()] = n.ID()
	}
	for _, use := range f.seen.Uses(n.ID()) {
		if !use.Known() {
			if slices.ContainsFunc(f.of, func(of Symbol) bool { return mayUse[of.Kind][use.Kind] && of.sameName(written) }) {
				f.add(ReferenceMayName, at, n.ID())
			}
			continue
		}
		of, ok := declared(use, f.in)
		if !ok {
			continue
		}
		declaration := memberAt(of.Member)
		f.argumentsNamed(ReferenceNames, n, f.parameters[declaration])
		f.argumentsNamed(ReferenceMayName, n, f.related[declaration])
		switch {
		case !f.members[declaration]:
		case use.Kind != analyzer.UseImplicitCall && SymbolOf(of.Class, of.Member).writes(written):
			f.add(ReferenceNames, at, n.ID())
		case leftOut(n, of.Member.Name(), written) != token.TextNone:
			f.found = append(f.found, Reference{Kind: ReferenceNames, Path: f.path, Span: at, Node: n.ID(), Prefix: leftOut(n, of.Member.Name(), written)})
		case f.handed(n, SymbolOf(of.Class, of.Member)):
		case !callsName(n) || use.Kind == analyzer.UseCallable && !ast.ArgsOf(n).CreatesClosure():
			f.add(ReferenceImplies, n.Span(), n.ID())
		}
	}
	if n.Kind() == ast.KindLiteral {
		text, _ := lexer.Unquote(n.Span().Text(f.seen.Src))
		for _, of := range f.of {
			if of.Kind == SymbolClass && of.sameName(strings.TrimPrefix(text, token.TextNamespaceSeparator)) {
				f.add(ReferenceMayName, n.Span(), n.ID())
			}
		}
	}
}

// leftOut gives what a template leaves out of the name of a method, as "get" where it writes title for
// getTitle().
func leftOut(n ast.Node, method, written string) string {
	u, ok := ast.As[ast.TemplateUse](n)
	if !ok || u.Use() != token.TemplateMember && u.Use() != token.TemplateSafeMember || written == token.TextNone {
		return token.TextNone
	}
	at := len(method) - len(written)
	if at <= 0 || !token.EqualFoldASCII(method[at:], written) {
		return token.TextNone
	}
	return method[:at]
}

func (f *fileReferences) argumentsNamed(kind ReferenceKind, n ast.Node, parameters []string) {
	if len(parameters) == 0 {
		return
	}
	for _, arg := range ast.ArgsOf(n).Args().All() {
		if !arg.Name().IsNil() && slices.Contains(parameters, arg.Name().Span().Text(f.seen.Src)) {
			f.add(kind, arg.Name().Span(), n.ID())
		}
	}
}

// handed adds the names in the arguments that are the callables which a call hands on, and
// tells whether any has it. One that a first-class callable makes has a use of its own.
func (f *fileReferences) handed(n ast.Node, of Symbol) (found bool) {
	for _, arg := range ast.ArgsOf(n).Args().All() {
		value := arg.Value()
		if value.IsNil() {
			continue
		}
		at, written := writtenName(value.Node(), f.seen.Src)
		switch {
		case ast.ArgsOf(value.Node()).CreatesClosure():
			found = true
		case (value.Kind() == ast.KindLiteral || value.Kind() == ast.KindArray) && of.writes(written):
			f.add(ReferenceNames, at, n.ID())
			found = true
		}
	}
	return found
}

var mayUse = [symbolKinds]map[analyzer.UseKind]bool{
	SymbolMethod:        {analyzer.UseCall: true, analyzer.UseCallable: true},
	SymbolProperty:      {analyzer.UseRead: true, analyzer.UseWrite: true, analyzer.UseTest: true, analyzer.UseUnset: true},
	SymbolClassConstant: {analyzer.UseConstant: true},
}

// declared leaves out the hook that using a property calls, as the property is used too.
func declared(use analyzer.Use, in Declarations) (analyzer.Declared, bool) {
	if _, hook := use.Hook(); hook {
		return analyzer.Declared{}, false
	}
	return use.Declared(in)
}

func declares(k codex.Class, of Symbol) (codex.Lookup, bool) {
	switch of.Kind {
	case SymbolMethod:
		return k.Method(of.Name)
	case SymbolProperty:
		return k.Property(of.Name)
	}
	if look, ok := k.Case(of.Name); ok {
		return look, true
	}
	return k.Constant(of.Name)
}

func memberAt(m codex.Member) Location {
	at := m.NameSpan()
	if m.Kind() == symbols.Property {
		at.Start = at.End - uint32(len(m.Name()))
	}
	return Location{Path: m.File().Path(), Span: at}
}

func resolvedName(r names.Resolved, in Declarations) string {
	if !r.Fallback {
		return r.Name
	}
	found := false
	if r.Symbol == names.Function {
		_, found = in.Function(r.Name)
	} else {
		_, found = in.Constant(r.Name)
	}
	if found {
		return r.Name
	}
	return r.Global()
}

func withoutDollar(at ast.Span, src string) ast.Span {
	if strings.HasPrefix(at.Text(src), token.TextVariablePrefix) {
		at.Start += uint32(len(token.TextVariablePrefix))
	}
	return at
}

// callsName tells of a call of a function by its name, which names.Table resolves.
func callsName(n ast.Node) bool {
	call, ok := ast.As[ast.Call](n)
	return ok && call.Callee().Kind() == ast.KindConstFetch
}

// writtenName gives where a node names the member or function it uses, which a callable
// does in a string.
func writtenName(n ast.Node, src string) (ast.Span, string) {
	at := n.Span()
	switch n.Kind() {
	case ast.KindCall:
		if !callsName(n) {
			return writtenName(ast.Narrow[ast.Call](n).Callee().Node(), src)
		}
		return at, token.TextNone
	case ast.KindArray:
		items := ast.Narrow[ast.Array](n).Items()
		if items.Len() == 0 {
			return at, token.TextNone
		}
		return writtenName(items.At(items.Len()-1).Value().Node(), src)
	case ast.KindLiteral:
		text, _ := lexer.Unquote(at.Text(src))
		if _, member, ok := strings.Cut(text, token.TextDoubleColon); ok {
			text = member
		}
		text = lexer.LastSegment(text)
		within := ast.Span{Start: at.End - uint32(len(text)) - 1, End: at.End - 1}
		if len(text)+1 < len(at.Text(src)) && within.Text(src) == text {
			return within, text
		}
		return at, token.TextNone
	}
	if _, name, _ := ast.MemberAccess(n); !name.IsNil() {
		at = withoutDollar(name.Span(), src)
		return at, at.Text(src)
	}
	return at, token.TextNone
}
