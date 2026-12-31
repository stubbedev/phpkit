package session

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Completion is a symbol that can stand at a position. Type is what it holds, or returns for a
// function and a method, as the object sees it that the member is of, and none for a class.
type Completion struct {
	Symbol Symbol
	// Word tells what Text is, if there is no symbol for it.
	Word WordKind
	Type types.Type
	// Text is what is written for the symbol, if that is not its name: in a template of a language that
	// has its own, as a filter for the method that it runs and "title" for getTitle().
	Text string
	// Call tells, in such a template, that the symbol needs parentheses there.
	Call bool
	// Argument is of a parameter that the call around the position can name.
	Argument bool
	// Possibly is of a variable that may not be set, and of a member that not every object has
	// which may be there.
	Possibly bool
	Fits     Fit
}

// Fit tells whether a value has the type that the place asks for: that of a parameter, of what the
// function returns, or of the property that is written.
type Fit uint8

const (
	// FitUnknown is of what does not have the type, and of all where the place asks for none.
	FitUnknown Fit = iota
	// FitPossible is of a value whose type has that which is asked for among others.
	FitPossible
	FitCertain
	fits
)

const (
	textFitUnknown  = "unknown"
	textFitPossible = "possible"
	textFitCertain  = "certain"
)

var fitTexts = [fits]string{FitUnknown: textFitUnknown, FitPossible: textFitPossible, FitCertain: textFitCertain}

func (f Fit) String() string { return fitTexts[f] }

// CompletionsAt gives what can stand at an offset of a file: the visible members of an object
// or a class after -> or ::, the classes that fit after new, extends, a type and the like, and
// else the variables, functions, classes and constants, first of all the parameters that an
// argument can name. They are those whose name begins with prefix, whatever its case, with or
// without the namespace, and all of them if it is empty: what is typed at the offset is not
// looked at. A docblock takes classes in its types, and the string between the brackets behind an
// array the keys that it has. There is none in another string or comment, where a name is declared, and for an object that is not known. Those that have the type
// which the place asks for come first, the variables and members before what the project declares. Keywords and builtin types are no symbols.
func (s *Session) CompletionsAt(path string, offset uint32, prefix string) (found []Completion, err error) {
	seen, err := s.InspectUses(path)
	if err != nil {
		return nil, err
	}
	at, language := slotAt(seen, offset), s.languageOf(path)
	if language != nil {
		if tag, ok := tagSlot(seen, language, offset); ok {
			at = tag
		}
	}
	s.Read(func(in Declarations) {
		c := completing{path: path, seen: seen, in: in, at: at, offset: offset, language: language, prefix: lexer.TrimLeadingSeparator(prefix), builtin: s.offered(), arena: types.NewArena()}
		c.around, _ = seen.Scan.Around(at.start)
		if err = c.find(s); err != nil {
			return
		}
		c.ranked()
		found = c.found
	})
	return found, err
}

// slot is what the tokens before a position leave room for.
type slot struct {
	kind slotKind
	// start is where the name begins that is being typed, or else the position.
	start uint32
	// fits tells which classes a slot for them takes, and all of them if it is nil.
	fits func(codex.Class) bool
	// tokens are those before the start without white space and comments.
	tokens []lexer.Token
}

// uses tells what a name in the slot is of in a template, by the token before it.
func (s slot) uses() token.Kind {
	if s.kind == slotTemplateUse {
		return s.tokens[len(s.tokens)-1].Kind
	}
	return token.TemplateFunction
}

// languageOf gives the language of a template that has no PHP in it, if it is one.
func (s *Session) languageOf(path string) analyzer.TemplateExtension {
	return analyzer.TemplateLanguageOf(s.pool.languages(), path)
}

type slotKind uint8

const (
	slotNone slotKind = iota
	slotExpression
	slotVariable
	slotClass
	slotNewObject
	slotMember
	slotStaticMember
	slotStaticProperty
	// slotTemplateUse is of the name of a filter or test in a template.
	slotTemplateUse
	// slotTag is of the name of a tag in a template.
	slotTag
)

// implied tells of a last token that a template only implies where its text ends, which is any but
// a parenthesis behind something that is complete.
func implied(tokens []lexer.Token, typed string) bool {
	last := tokens[len(tokens)-1]
	return last.Start == last.End && (last.Kind != token.LeftParen || typed != token.TextNone && lexer.IsLabelChar(typed[len(typed)-1]))
}

func slotAt(seen Inspection, offset uint32) slot {
	tokens := seen.Tree.Tokens(nil, seen.Src[:offset])
	for n := len(tokens); n > 0 && implied(tokens, seen.Src[:offset]); n = len(tokens) {
		tokens = tokens[:n-1]
	}
	typed := token.Whitespace
	start := offset
	if n := len(tokens); n > 0 {
		switch last := tokens[n-1]; {
		case last.Kind == token.InlineHTML, last.Kind == token.EncapsedAndWhitespace:
			return slot{}
		case last.Kind == token.Comment || last.Kind == token.DocComment:
			if text := last.Text(seen.Src); !strings.HasSuffix(text, token.TextBlockCommentEnd) && !strings.HasSuffix(text, token.TextNewline) {
				return docSlot(text, offset)
			}
		case last.End < offset:
		case last.Kind == token.Variable || last.Kind == token.Dollar || lexer.IsLabel(lexer.LastSegment(last.Text(seen.Src))) || strings.HasSuffix(last.Text(seen.Src), token.TextNamespaceSeparator):
			typed, start, tokens = last.Kind, last.Start, tokens[:n-1]
		}
	}
	tokens = slices.DeleteFunc(tokens, func(t lexer.Token) bool {
		return t.Kind == token.Comment || t.Kind == token.DocComment
	})
	kind, fits := (leading{seen: seen, tokens: tokens, start: start}).slot()
	if typed == token.Variable || typed == token.Dollar {
		switch kind {
		case slotStaticMember:
			kind = slotStaticProperty
		case slotNone, slotClass:
			kind = slotNone
		default:
			kind = slotVariable
		}
	}
	return slot{kind: kind, start: start, fits: fits, tokens: tokens}
}

// docSlot is that of a docblock which is read up to an offset.
func docSlot(text string, offset uint32) slot {
	partial, ok := cursor.DocTypeAt(text)
	if !ok || strings.IndexByte(partial, token.CharMinus) >= 0 {
		return slot{}
	}
	return slot{kind: slotClass, start: offset - uint32(len(partial)), fits: isType}
}

// leading is what is written before the start of a slot, without white space and comments.
type leading struct {
	seen   Inspection
	tokens []lexer.Token
	start  uint32
}

func (l leading) slot() (slotKind, func(codex.Class) bool) {
	seen, tokens, start := l.seen, l.tokens, l.start
	before := len(tokens) - 1
	if before < 0 {
		return slotNone, nil
	}
	switch kind := tokens[before].Kind; kind {
	case token.ObjectOperator, token.NullsafeObjectOperator, token.TemplateMember, token.TemplateSafeMember:
		return slotMember, nil
	case token.TemplateFilter, token.TemplateTest:
		return slotTemplateUse, nil
	case token.DoubleColon:
		return slotStaticMember, nil
	case token.New:
		return slotNewObject, isInstantiable
	case token.InstanceOf:
		return slotNewObject, isType
	case token.Attribute:
		return slotClass, isInstantiable
	case token.Extends:
		return slotClass, extensible(seen, start)
	case token.Implements:
		return slotClass, isInterface
	case token.Function, token.Class, token.Interface, token.Trait, token.Enum, token.Const, token.Namespace, token.Goto, token.As, token.Case:
		if kind != token.Case || inClassBody(seen, start) {
			return slotNone, nil
		}
	case token.Use:
		if inClassBody(seen, start) {
			return slotClass, isTrait
		}
		return slotClass, nil
	case token.LeftParen:
		if before > 0 && tokens[before-1].Kind == token.Catch {
			return slotClass, isThrowable
		}
	}
	if l.typed() || namesClassAt(seen, start) {
		return slotClass, isType
	}
	if inClassBody(seen, start) {
		return slotNone, nil
	}
	return slotExpression, nil
}

// typed tells whether the type of a parameter, a result or a property is to follow.
func (l leading) typed() bool {
	tokens := l.tokens
	at := len(tokens) - 1
	for at >= 0 && (tokens[at].Kind == token.Question || at > 0 && joinsTypes(tokens[at].Kind) && l.named(at-1)) {
		if tokens[at].Kind == token.Question {
			at--
			continue
		}
		at -= 2
	}
	if at < 0 {
		return false
	}
	switch kind := tokens[at].Kind; kind {
	case token.Public, token.Protected, token.Private, token.Readonly, token.Var, token.PublicSet, token.ProtectedSet, token.PrivateSet:
		return true
	case token.Colon:
		return at > 0 && tokens[at-1].Kind == token.RightParen && l.declaresParameters(l.opening(at-1))
	case token.LeftParen:
		return l.declaresParameters(at)
	case token.Comma:
		return l.declaresParameters(l.opening(at))
	}
	return false
}

func joinsTypes(kind token.Kind) bool {
	return kind == token.BitwiseOr || kind.Canonical() == token.Ampersand
}

// opening gives the parenthesis that is open before a token, or that it closes.
func (l leading) opening(at int) int {
	depth := 0
	for i := at - 1; i >= 0; i-- {
		switch l.tokens[i].Kind {
		case token.RightParen, token.RightBracket, token.RightBrace:
			depth++
		case token.LeftParen, token.LeftBracket, token.LeftBrace, token.Attribute:
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

func (l leading) named(at int) bool {
	return lexer.IsLabel(lexer.LastSegment(l.tokens[at].Text(l.seen.Src)))
}

func (l leading) declaresParameters(open int) bool {
	tokens := l.tokens
	if open < 1 || tokens[open].Kind != token.LeftParen {
		return false
	}
	at := open - 1
	if tokens[at].Kind != token.Function && tokens[at].Kind != token.Fn && l.named(at) {
		at--
	}
	if at > 0 && tokens[at].Kind.Canonical() == token.Ampersand {
		at--
	}
	return at >= 0 && (tokens[at].Kind == token.Function || tokens[at].Kind == token.Fn)
}

// namesClassAt tells whether the name that begins at an offset is one of a class wherever it
// stands, as in a type.
func namesClassAt(seen Inspection, start uint32) (is bool) {
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if span := n.Span(); start < span.Start || start >= span.End {
			return false
		}
		if r, ok := seen.Names.Lookup(n.ID()); ok && r.Symbol == names.Class && n.Span().Start == start {
			is = true
		}
		return true
	})
	return is
}

func inClassBody(seen Inspection, offset uint32) bool {
	class, member := seen.Scan.Around(offset)
	return class != (codex.ClassLike{}) && member == (codex.Member{})
}

func extensible(seen Inspection, offset uint32) func(codex.Class) bool {
	if class, _ := seen.Scan.Around(offset); class != (codex.ClassLike{}) && class.Kind() == symbols.Interface {
		return isInterface
	}
	return func(k codex.Class) bool {
		return k.Decl().Kind() == symbols.Class && k.Decl().Flags()&symbols.Final == 0
	}
}

func isInstantiable(k codex.Class) bool {
	return k.Decl().Kind() == symbols.Class && k.Decl().Flags()&symbols.Abstract == 0
}

func isInterface(k codex.Class) bool { return k.Decl().Kind() == symbols.Interface }
func isTrait(k codex.Class) bool     { return k.Decl().Kind() == symbols.Trait }
func isType(k codex.Class) bool      { return !isTrait(k) }
func isThrowable(k codex.Class) bool { return k.Extends(token.TextThrowable) }

type completing struct {
	path   string
	seen   Inspection
	in     Declarations
	at     slot
	offset uint32
	prefix string
	// builtin is what offers gives for PHP's own symbols.
	builtin []Completion
	// language is that of a template which has no PHP in it.
	language analyzer.TemplateExtension
	around   codex.ClassLike
	arena    *types.Arena
	found    []Completion
}

func (c *completing) begins(name string) bool {
	return c.prefix == token.TextNone || token.HasPrefixFold(name, c.prefix) || token.HasPrefixFold(lexer.LastSegment(name), c.prefix)
}

func (c *completing) find(s *Session) error {
	if array, ok := arrayKeyedAt(c.seen, c.offset); ok {
		c.items(c.objectType(array))
		return nil
	}
	if c.language != nil {
		return c.inTemplate(s)
	}
	switch c.at.kind {
	case slotMember, slotStaticMember, slotStaticProperty:
		c.members()
	case slotVariable:
		c.variables()
	case slotClass:
		c.declared(false)
	case slotNewObject:
		c.variables()
		c.declared(false)
	case slotExpression:
		c.arguments()
		c.variables()
		c.declared(true)
	}
	return nil
}

// inTemplate adds what a language has that knows no classes, functions and constants of PHP.
func (c *completing) inTemplate(s *Session) error {
	switch c.at.kind {
	case slotMember:
		c.members()
		return nil
	case slotTag:
		c.tags()
		return nil
	case slotTemplateUse:
	case slotExpression, slotVariable:
		if err := c.ofTemplates(s); err != nil {
			return err
		}
		c.arguments()
		c.variables()
	default:
		return c.attributes(s)
	}
	first, use := len(c.found), c.at.uses()
	for name := range c.language.Names(use) {
		if !c.begins(name) {
			continue
		}
		runs, _ := c.language.Callable(c.arena, use, name)
		one := Completion{Symbol: Symbol{Kind: SymbolFunction, Name: runs.Callee.Name}, Text: name, Type: runs.Returns, Call: use == token.TemplateFunction}
		if of, ok := declared(analyzer.Use{Kind: analyzer.UseCall, Class: runs.Callee.Class, Name: runs.Callee.Name}, c.in); ok {
			one.Symbol = SymbolOf(of.Class, of.Member)
			if one.Type.IsNil() {
				one.Type = c.arena.Import(of.Member.Type())
			}
		}
		c.found = append(c.found, one)
	}
	added := c.found[first:]
	slices.SortStableFunc(added, func(x, y Completion) int { return cmp.Compare(x.Text, y.Text) })
	c.found = append(c.found[:first], slices.CompactFunc(added, func(x, y Completion) bool { return x.Text == y.Text })...)
	return nil
}

// readAs gives the shortest name by which a template reads a member, and whether it can.
func (c *completing) readAs(m codex.Member, name string) (short string, ok bool) {
	if m.Kind() == symbols.Method && magic(name) {
		return token.TextNone, false
	}
	for _, reading := range c.language.Readings() {
		if !reading.Kind.Of(m.Kind()) || reading.Prefix != token.TextNone && requiresArguments(m) {
			continue
		}
		if text, fits := reading.Short(name); fits && (!ok || len(text) < len(short)) {
			short, ok = text, true
		}
	}
	return short, ok
}

func requiresArguments(m codex.Member) bool {
	for p := range m.Params() {
		return p.Flags()&(symbols.Optional|symbols.Variadic) == 0
	}
	return false
}

func (c *completing) declared(all bool) {
	for _, own := range c.builtin {
		if c.begins(own.Symbol.Name) && (all || own.Symbol.Kind == SymbolClass) && c.fits(own.Symbol) {
			c.found = append(c.found, own)
		}
	}
	first := len(c.found)
	for f := range c.in.Files() {
		if f.Path() == builtins.Path {
			continue
		}
		for of := range offers(f) {
			if c.begins(of.Symbol.Name) && (all || of.Symbol.Kind == SymbolClass) && c.fits(of.Symbol) && !isOffered(c.builtin, of) {
				c.found = append(c.found, of)
			}
		}
	}
	slices.SortStableFunc(c.found[first:], compareOffers)
	c.found = slices.CompactFunc(c.found, func(x, y Completion) bool { return x.Symbol.Kind != SymbolVariable && compareOffers(x, y) == 0 })
	for i := first; i < len(c.found); i++ {
		c.found[i].Type = c.arena.Import(c.found[i].Type)
	}
}

func (c *completing) fits(of Symbol) bool {
	if c.at.fits == nil {
		return true
	}
	k, ok := c.in.Class(of.Name)
	return ok && c.at.fits(k)
}

// offers gives the classes, functions and constants that a file declares.
func offers(f *codex.File) iter.Seq[Completion] {
	return func(yield func(Completion) bool) {
		for class := range f.Classes() {
			if !anonymous(class) && !yield(Completion{Symbol: Symbol{Kind: SymbolClass, Name: class.Name()}}) {
				return
			}
		}
		for fn := range f.Functions() {
			// That of a directive has a name that no code can write.
			if lexer.IsLabel(lexer.LastSegment(fn.Name())) && !yield(Completion{Symbol: SymbolOf(codex.ClassLike{}, fn), Type: fn.Type()}) {
				return
			}
		}
		for constant := range f.Constants() {
			if !yield(Completion{Symbol: Symbol{Kind: SymbolConstant, Name: constant.Name()}, Type: constant.Type()}) {
				return
			}
		}
	}
}

// compareOffers orders by kind and name, and finds those equal that PHP takes for the same.
func compareOffers(x, y Completion) int {
	if order := cmp.Compare(x.Symbol.Kind, y.Symbol.Kind); order != 0 {
		return order
	}
	if order := token.CompareFoldASCII(x.Symbol.Name, y.Symbol.Name); order != 0 || x.Symbol.Kind != SymbolConstant {
		return order
	}
	return cmp.Compare(x.Symbol.Name, y.Symbol.Name)
}

func isOffered(sorted []Completion, of Completion) bool {
	_, found := slices.BinarySearchFunc(sorted, of, compareOffers)
	return found
}

func offeredBy(f *codex.File) []Completion { return slices.SortedFunc(offers(f), compareOffers) }

func anonymous(class codex.ClassLike) bool {
	_, _, anonymous := codex.ParseAnonymousClassName(class.Name())
	return anonymous
}

// members adds what the code around the position may use of an object or a class.
func (c *completing) members() {
	access := cursor.MemberAccessAt(c.seen.Tree.Program().Node(), c.at.start)
	if access.IsNil() {
		return
	}
	object, _, _ := ast.MemberAccess(access.Node())
	if c.language != nil {
		c.items(c.objectType(object))
	}
	receivers := c.receivers(object)
	var scope codex.Class
	if c.around != (codex.ClassLike{}) {
		scope, _ = c.in.Class(c.around.Name())
	}
	at, had := map[Symbol]int{}, map[Symbol]int{}
	add := func(of Symbol, text string, needs bool, t func() types.Type) {
		named := Symbol{Kind: of.Kind, Name: of.Name}
		had[named]++
		if _, known := at[named]; !known {
			at[named] = len(c.found)
			one := Completion{Symbol: of, Type: t()}
			if text != of.Name {
				one.Text = text
			}
			one.Call = needs
			c.found = append(c.found, one)
		}
	}
	for _, k := range receivers {
		if k.Decl().Kind() == symbols.Enum && c.at.kind == slotMember {
			if c.begins(token.TextEnumName) {
				add(Symbol{Kind: SymbolProperty, Class: k.Name(), Name: token.TextEnumName}, token.TextEnumName, false, func() types.Type { return c.arena.String(0) })
			}
			if backing := k.Decl().Backing(); !backing.IsNil() && c.begins(token.TextEnumValue) {
				add(Symbol{Kind: SymbolProperty, Class: k.Name(), Name: token.TextEnumValue}, token.TextEnumValue, false, func() types.Type { return c.arena.Import(backing) })
			}
		}
		for look := range k.Members() {
			m := look.Member()
			of := SymbolOf(look.Declaring(), m)
			of.Name = look.Name()
			text, readable := of.Name, true
			if c.language != nil {
				text, readable = c.readAs(m, of.Name)
			}
			if !readable || !c.begins(text) && !c.begins(of.Name) || c.language == nil && !c.takes(m, scope != (codex.Class{}) && scope.Extends(k.Name())) || !k.Shows(look, look.Visibility(), scope) {
				continue
			}
			add(of, text, c.language != nil && requiresArguments(m), func() types.Type {
				if m.Kind() == symbols.Case {
					return c.arena.Named(k.Name(), types.Exact)
				}
				return look.Type(c.arena)
			})
		}
	}
	for named, i := range at {
		c.found[i].Possibly = had[named] < len(receivers)
	}
}

// takes tells whether a member can follow what is written: a method of an object also after
// parent:: and the like in a class that has it.
func (c *completing) takes(m codex.Member, inherits bool) bool {
	static := m.Flags()&symbols.Static != 0
	switch m.Kind() {
	case symbols.Property:
		return static == (c.at.kind != slotMember)
	case symbols.Method:
		return c.at.kind == slotMember || c.at.kind == slotStaticMember && (static || inherits)
	}
	return c.at.kind == slotStaticMember
}

// receivers gives the classes of what stands before -> or ::.
func (c *completing) receivers(object ast.Expr) (classes []codex.Class) {
	add := func(name string) {
		if k, ok := c.in.Class(name); ok && !slices.Contains(classes, k) {
			classes = append(classes, k)
		}
	}
	src := codex.Source{Text: c.seen.Src, Names: c.seen.Names}
	if c.around != (codex.ClassLike{}) {
		src.In = c.around.Enclosing()
	}
	if r, ok := codex.ClassOf(object, src); ok && c.at.kind != slotMember {
		add(r.Name)
		return classes
	}
	var visit func(t types.Type)
	visit = func(t types.Type) {
		for atom := range t.Atoms() {
			switch atom.Kind() {
			case types.KindNamed, types.KindEnumCase:
				add(atom.Class())
			case types.KindIntersection:
				for part := range atom.Elems() {
					visit(part)
				}
			case types.KindClassStringLit, types.KindStringLit:
				add(atom.Literal())
			case types.KindClassString:
				if !atom.Of().IsNil() {
					visit(atom.Of())
				}
			}
		}
	}
	visit(c.objectType(object))
	return classes
}

// objectType gives the type of what stands before -> or ::, also where nothing was read of it
// as the name after it is missing.
func (c *completing) objectType(object ast.Expr) types.Type {
	if t := c.seen.TypeOf(object.ID()); !t.IsNil() {
		return t
	}
	if v, ok := ast.As[ast.Variable](object); ok {
		return c.variableAt(object.Span().Start, ast.VariableName(c.seen.Src, v))
	}
	return types.Type{}
}

func (c *completing) variableAt(offset uint32, name string) types.Type {
	for _, v := range c.seen.VariablesAt(offset) {
		if v.Name == name {
			return v.Type
		}
	}
	return types.Type{}
}

// callAround gives the call whose argument the position is in, if that may still be named.
func (c *completing) callAround() (call cursor.CallArg, ok bool) {
	call, ok = cursor.CallArgAt(c.seen.Tree, c.seen.Src, c.at.start)
	return call, ok && !call.InArray && call.Name == token.TextNone && !call.Call.IsNil()
}

// arguments adds the parameters that a call around the position may still name.
func (c *completing) arguments() {
	arg, ok := c.callAround()
	if !ok {
		return
	}
	for _, use := range c.seen.Uses(arg.Call.ID()) {
		if of, ok := declared(use, c.in); ok {
			c.nameable(arg, parametersOfMember(of.Member), use.Leading)
		}
	}
}

// ofTemplates is arguments for a function that is written in a template, which is found across files.
func (c *completing) ofTemplates(s *Session) error {
	arg, ok := c.callAround()
	if !ok {
		return nil
	}
	call, ok := ast.As[ast.TemplateUse](arg.Call)
	if !ok || call.Use() != token.TemplateFunction {
		return nil
	}
	functions, err := s.functionsNamed(c.path, call.Name().Span().Start)
	for _, of := range functions {
		c.nameable(arg, slices.Values(of), 0)
	}
	return err
}

// nameable adds the parameters of a function that an argument may name, but for those that the call
// gives already, of which some lead before the written ones.
func (c *completing) nameable(arg cursor.CallArg, of iter.Seq[parameterAt], leading int) {
	given, named := leading, map[string]bool{}
	for i, other := range ast.ArgsOf(arg.Call.Node()).Args().All() {
		switch {
		case !other.Name().IsNil():
			named[other.Name().Span().Text(c.seen.Src)] = true
		case i < arg.Index:
			given++
		}
	}
	i := 0
	for p := range of {
		if i >= given && c.begins(p.Name) && !named[p.Name] && !p.variadic {
			c.parameter(p)
		}
		i++
	}
}

// variables adds those that are set where the position is reached. What is known is what the
// statement after it starts with, or else that of the one before or around it with what this
// one sets.
func (c *completing) variables() {
	search := searchVariables(c.seen)
	around := search.aroundOffset(c.at.start)
	owner := owning(around)
	place := placeIn(owner, c.at.start)
	from, since := place.after, owner.Span().Start
	if from.IsNil() {
		if from = place.before; from.IsNil() {
			from = place.within
		}
	}
	at := map[string]int{}
	add := func(v analyzer.Variable) {
		if !c.begins(v.Name) {
			return
		}
		i, known := at[v.Name]
		if !known {
			i = len(c.found)
			at[v.Name] = i
			c.found = append(c.found, Completion{Symbol: Symbol{Kind: SymbolVariable, Name: v.Name, Scope: Location{Path: c.path, Span: search.scopeOf(v.Name, around)}}})
		}
		c.found[i].Type, c.found[i].Possibly = c.arena.Import(v.Type), v.Possibly
	}
	if !from.IsNil() {
		held, _ := c.seen.Variables(from.ID())
		for _, v := range held {
			add(v)
		}
		since = from.Span().Start
	} else if this, ok := c.this(owner); ok {
		add(analyzer.Variable{Name: token.TextThis, Type: this})
	}
	if !place.after.IsNil() {
		return
	}
	for _, p := range search.found {
		if !p.given || p.at.Start < since || p.at.End > c.at.start || p.owner != owner.ID() || p.scope != search.scopeOf(p.name, around) || c.assigning(p) {
			continue
		}
		v := analyzer.Variable{Name: p.name, Type: c.typeOf(p)}
		if by := placeIn(owner, p.at.Start).within; !by.IsNil() && by.ID() != from.ID() {
			if from.ID() != place.before.ID() {
				continue
			}
			if i, known := at[p.name]; known {
				v.Type, v.Possibly = c.arena.Union(c.found[i].Type, c.arena.Import(v.Type)), c.found[i].Possibly
			} else {
				v.Possibly = true
			}
		}
		add(v)
	}
}

// this gives $this in a body that has no statement.
func (c *completing) this(owner ast.Node) (types.Type, bool) {
	if closure, ok := ast.As[ast.Closure](owner); ok {
		this := c.variableAt(owner.Span().Start, token.TextThis)
		return this, !closure.Static() && !this.IsNil()
	}
	class, m, ok := memberOf(c.seen.Scan, owner.Span())
	if !ok || class == (codex.ClassLike{}) || m.Flags()&symbols.Static != 0 {
		return types.Type{}, false
	}
	return c.arena.Named(class.Name(), types.This), true
}

// typeOf gives the type of a variable where it is set.
func (c *completing) typeOf(p variablePlace) types.Type {
	if p.code == 0 {
		return c.seen.TypeOf(p.node)
	}
	code := c.seen.Tree.Node(p.code)
	switch code.Kind() {
	case ast.KindClosure, ast.KindArrowFunction:
		if t, ok := c.closureParameter(code, p.name); ok {
			return t
		}
		return c.variableAt(code.Span().Start, p.name)
	}
	class, m, ok := memberOf(c.seen.Scan, code.Span())
	if !ok {
		return types.Type{}
	}
	look, inherits := codex.Lookup{}, false
	if k, ok := c.in.Class(class.Name()); class != (codex.ClassLike{}) && ok {
		look, inherits = k.Method(m.Name())
	}
	i := 0
	for param := range m.Params() {
		switch {
		case param.Name() != p.name:
			i++
		case inherits:
			return look.ParamType(c.arena, i)
		default:
			return param.Type()
		}
	}
	return types.Type{}
}

func (c *completing) closureParameter(closure ast.Node, name string) (types.Type, bool) {
	i := slices.IndexFunc(slices.Collect(parametersOf(closure)), func(p ast.Param) bool { return ast.VariableName(c.seen.Src, p.Var()) == name })
	if i < 0 {
		return types.Type{}, false
	}
	for atom := range c.seen.TypeOf(closure.ID()).Atoms() {
		if atom.Kind() != types.KindCallable {
			continue
		}
		for param := range atom.Elems() {
			if param.Kind() != types.KindParam {
				continue
			}
			if i == 0 {
				return param.ParamType(), true
			}
			i--
		}
	}
	return types.Type{}, true
}

func parametersOf(closure ast.Node) iter.Seq[ast.Param] {
	return func(yield func(ast.Param) bool) {
		params := ast.Nodes[ast.Param]{}
		if fn, ok := ast.As[ast.Closure](closure); ok {
			params = fn.Params()
		} else if fn, ok := ast.As[ast.ArrowFunction](closure); ok {
			params = fn.Params()
		}
		for _, p := range params.All() {
			if !yield(p) {
				return
			}
		}
	}
}

// assigning tells whether the position is in the assignment that sets a variable, before which
// it has no value.
func (c *completing) assigning(p variablePlace) bool {
	if p.by == 0 {
		return false
	}
	by := c.seen.Tree.Node(p.by)
	return by.Kind() == ast.KindAssign && c.at.start <= by.Span().End
}

// owning gives the innermost code that does not share the variables of the code around it.
func owning(around []ast.Node) ast.Node {
	for _, n := range slices.Backward(around) {
		if n.Kind() != ast.KindArrowFunction {
			return n
		}
	}
	return around[0]
}

// placeInCode tells where a position is among the statements of a body: in one, or right after
// and before others of the innermost list.
type placeInCode struct{ within, before, after ast.Node }

func placeIn(code ast.Node, offset uint32) (at placeInCode) {
	ast.Children(code, func(n ast.Node) {
		span := n.Span()
		_, statement := ast.As[ast.Stmt](n)
		statement = statement && n.Kind() != ast.KindBlock
		switch {
		case !at.after.IsNil():
		case span.Start <= offset && offset < span.End:
			within := at.within
			if statement {
				within = n
			}
			if at = placeIn(n, offset); at.within.IsNil() {
				at.within = within
			}
		case statement && span.End <= offset:
			at.before = n
		case statement && at.within.IsNil():
			at.after = n
		}
	})
	return at
}
