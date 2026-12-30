package fixes

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleDeclareMethod   = "Declare the method %s"
	titleDeclareProperty = "Declare the property $%s"
	titleArguments       = "Pass %s"
	titleReturns         = "Declare that it returns %s"
	titleArms            = "Add the arms for %s"

	typed        = ": "
	assigned     = " = "
	arrow        = " => "
	comma        = ","
	docReturns   = "/** @return %s */"
	emptyString  = "''"
	emptyArray   = "[]"
	zero         = "0"
	zeroFloat    = "0.0"
	notMatched   = `throw new \LogicException('Not implemented')`
	opensBody    = "\n{\n"
	closesBody   = "\n}"
	staticAccess = token.TextStatic + phpedit.Space
)

// lacking is the class that lacks a member, in the file that declares it.
type lacking struct {
	class    codex.Class
	decl     ast.Node
	seen     session.Inspection
	path     string
	importer Importer
	// inside tells that the code that wants the member is in the class.
	inside bool
}

// lacks finds the class of a type, if there is only one and the project declares it.
func (f *fixer) lacks(name string) (l lacking, ok bool) {
	k, found := f.in.Class(name)
	if !found || k.Decl().Kind() == symbols.Interface || !slices.Contains(f.s.Files(), k.Decl().File().Path()) {
		return l, false
	}
	around, _ := enclosing(f.seen, f.issue.Span.Start)
	l = lacking{class: k, path: k.Decl().File().Path(), seen: f.seen, inside: around == k.Name()}
	if l.path != f.path {
		seen, err := f.s.InspectUses(l.path)
		if err != nil || !seen.Tree.Clean() {
			return l, false
		}
		l.seen = seen
	}
	ast.Covering(l.seen.Tree, k.Decl().NameSpan(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClassDecl, ast.KindTraitDecl, ast.KindEnumDecl:
			l.decl = n
		}
		return true
	})
	if l.decl.IsNil() || l.decl.Span() != k.Decl().Span() || l.seen.Src[l.decl.Span().End-1] != token.CharRightBrace {
		return l, false
	}
	l.importer = NewImporter(l.seen, l.decl.Span().End-1)
	return l, true
}

// enclosing gives the name of the class around a place.
func enclosing(seen session.Inspection, at uint32) (string, bool) {
	class, _ := seen.Scan.Around(at)
	if class == (codex.ClassLike{}) {
		return token.TextNone, false
	}
	return class.Name(), true
}

// classOf gives the class of an object or of a name of one, when it is one.
func (f *fixer) classOf(e ast.Expr) (string, bool) {
	if written := ast.ClassName(f.seen.Src, e); e.Kind() == ast.KindConstFetch && written != token.TextNone {
		around, inside := enclosing(f.seen, e.Span().Start)
		switch {
		case strings.EqualFold(written, token.TextSelf), strings.EqualFold(written, token.TextStatic):
			return around, inside
		case strings.EqualFold(written, token.TextParent):
			k, known := f.in.Class(around)
			if !inside || !known {
				return token.TextNone, false
			}
			return k.Decl().Parent(), true
		}
		return f.seen.Names.Class(written, e.Span().Start), true
	}
	t := f.seen.TypeOf(e.ID())
	if t.IsNil() || t.Kind() != types.KindNamed && t.Kind() != types.KindEnumCase {
		return token.TextNone, false
	}
	return t.Class(), true
}

// native writes the kind of a value as the class has it, or mixed where PHP has no word for it.
func (l lacking) native(in session.Declarations, of types.Type) string {
	if !of.IsNil() {
		text, ok := phpedit.Native(l.seen.Tree.Version, func(name string) string {
			return l.importer.Reads(in, names.Class, name)
		}, of)
		switch text {
		case token.TextVoid, token.TextNever, token.TextStatic, token.TextNull, token.TextTrue, token.TextFalse:
		default:
			if ok {
				return text
			}
		}
		if text == token.TextTrue || text == token.TextFalse {
			return token.TextBool
		}
	}
	if l.seen.Tree.Version < token.PHP80 {
		return token.TextNone
	}
	return token.TextMixed
}

func (l lacking) indent() string { return phpedit.Indentation(l.seen.Src, l.decl.Span().Start) }

func (l lacking) visibility() string {
	if l.inside && l.class.Decl().Kind() != symbols.Trait {
		return token.TextPrivate + phpedit.Space
	}
	return token.TextPublic + phpedit.Space
}

func spaced(word string) string {
	if word == token.TextNone {
		return word
	}
	return word + phpedit.Space
}

// method declares the method that a call wants, with parameters for what it is given.
func (f *fixer) method() {
	at := f.issue.Focus()
	var call ast.Node
	var on, name ast.Expr
	static := token.TextNone
	inStatement := false
	var parent ast.Node
	ast.Covering(f.seen.Tree, at, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethodCall:
			c := ast.Narrow[ast.MethodCall](n)
			call, on, name, static = n, c.Object(), c.Name(), token.TextNone
			inStatement = parent.Kind() == ast.KindExprStmt
		case ast.KindStaticCall:
			c := ast.Narrow[ast.StaticCall](n)
			call, on, name, static = n, c.Class(), c.Name(), staticAccess
			inStatement = parent.Kind() == ast.KindExprStmt
		}
		parent = n
		return true
	})
	if call.IsNil() || name.Kind() != ast.KindIdentifierExpr {
		return
	}
	class, ok := f.classOf(on)
	if !ok {
		return
	}
	l, ok := f.lacks(class)
	word := f.text(name.Span())
	if !ok {
		return
	}
	if _, has := l.class.Method(word); has {
		return
	}
	params, ok := f.params(l, ast.ArgsOf(call))
	if !ok {
		return
	}
	result := l.native(f.in, types.Type{})
	if inStatement {
		result = token.TextVoid
	}
	if result != token.TextNone {
		result = typed + result
	}
	text := l.visibility() + static + spaced(token.TextFunction) + word + token.TextLeftParen + params + token.TextRightParen + result + opensBody + phpedit.Step + phpedit.NotDone + closesBody
	f.stub(fmt.Sprintf(titleDeclareMethod, word), l.path, phpedit.Last(l.seen.Src, l.decl.Span().End-1, l.indent(), text))
}

// params writes parameters for the arguments of a call.
func (f *fixer) params(l lacking, args ast.ArgList) (string, bool) {
	arena := types.NewArena()
	var out []string
	taken := map[string]bool{token.TextThis: true}
	for i, arg := range args.Args().All() {
		if arg.Placeholder() {
			return token.TextNone, args.Args().Len() == 1
		}
		if arg.Unpack() {
			if i+1 < args.Args().Len() {
				return token.TextNone, false
			}
			spread := untaken(phpedit.NameOf(f.seen.Src, arg.Value()), taken)
			out = append(out, spaced(l.native(f.in, types.Type{}))+token.TextEllipsis+token.TextVariablePrefix+spread)
			break
		}
		name := phpedit.NameOf(f.seen.Src, arg.Value())
		if n := arg.Name(); !n.IsNil() {
			name = f.text(n.Span())
		}
		name = untaken(name, taken)
		kind := f.seen.TypeOf(arg.Value().ID())
		if !kind.IsNil() {
			kind = arena.GeneralizeLessSpecific(kind)
		}
		out = append(out, spaced(l.native(f.in, kind))+token.TextVariablePrefix+name)
	}
	return strings.Join(out, phpedit.And), true
}

// untaken gives a name with a number if others have it, and takes it.
func untaken(name string, taken map[string]bool) string {
	free := name
	for n := 2; taken[free]; n++ {
		free = name + strconv.Itoa(n)
	}
	taken[free] = true
	return free
}

// property declares the property that an access wants, of the type that it is given there.
func (f *fixer) property() {
	at := f.issue.Focus()
	var on, name ast.Expr
	var value ast.Expr
	static, word := token.TextNone, token.TextNone
	var parent ast.Node
	ast.Covering(f.seen.Tree, at, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindPropertyFetch:
			p := ast.Narrow[ast.PropertyFetch](n)
			on, name, static, value = p.Object(), p.Name(), token.TextNone, ast.Expr{}
			if name.Kind() == ast.KindIdentifierExpr {
				word = f.text(name.Span())
			}
		case ast.KindStaticPropertyFetch:
			p := ast.Narrow[ast.StaticPropertyFetch](n)
			on, static, value = p.Class(), staticAccess, ast.Expr{}
			if v, ok := ast.As[ast.Variable](p.Name()); ok {
				word = ast.VariableName(f.seen.Src, v)
			}
		default:
			parent = n
			return true
		}
		if assign, ok := ast.As[ast.Assign](parent); ok && assign.Op() == token.Equals && assign.Target().ID() == n.ID() && !assign.ByRef() {
			value = assign.Value()
		}
		parent = n
		return true
	})
	if on.IsNil() || word == token.TextNone {
		return
	}
	class, ok := f.classOf(on)
	if !ok {
		return
	}
	l, ok := f.lacks(class)
	if !ok || l.class.Decl().Kind() == symbols.Enum || l.class.Decl().Flags()&symbols.Readonly != 0 {
		return
	}
	if _, has := l.class.Property(word); has {
		return
	}
	kind, initial := l.native(f.in, types.Type{}), assigned+token.TextNull
	if !value.IsNil() {
		if t := f.seen.TypeOf(value.ID()); !t.IsNil() {
			kind = l.native(f.in, types.NewArena().GeneralizeLessSpecific(t))
		}
		if initial = token.TextNone; strings.HasPrefix(kind, phpedit.Nullable) {
			initial = assigned + token.TextNull
		}
	}
	if strings.Contains(kind, token.TextCallable) {
		kind = l.native(f.in, types.Type{})
	}
	member := l.visibility() + static + spaced(kind) + token.TextVariablePrefix + word + initial + importEnds
	edit, _ := phpedit.First(l.seen.Src, l.decl, member, isProperty)
	f.stub(fmt.Sprintf(titleDeclareProperty, word), l.path, edit)
}

func isProperty(line string) bool {
	before, _, found := strings.Cut(line, token.TextVariablePrefix)
	return found && !strings.Contains(before, token.TextLeftParen)
}

// arguments passes a value for each parameter that has to have one.
func (f *fixer) arguments() {
	var call ast.Node
	var declared analyzer.Declared
	ast.Covering(f.seen.Tree, f.issue.Focus(), func(n ast.Node) bool {
		var found []analyzer.Declared
		for _, use := range f.seen.Uses(n.ID()) {
			if d, ok := use.Declared(f.in); ok && use.Known() && use.Kind == analyzer.UseCall {
				found = append(found, d)
			}
		}
		if made, is := ast.As[ast.New](n); is && made.Class().Kind() != ast.KindConstFetch {
			return true
		}
		if args := ast.ArgsOf(n); len(found) == 1 && !args.IsNil() {
			call, declared = n, found[0]
		}
		return true
	})
	if call.IsNil() {
		return
	}
	args := ast.ArgsOf(call)
	given, byName := map[string]bool{}, false
	params := slices.Collect(declared.Member.Params())
	for i, arg := range args.Args().All() {
		if arg.Unpack() || arg.Placeholder() {
			return
		}
		if n := arg.Name(); !n.IsNil() {
			given[f.text(n.Span())], byName = true, true
		} else if i < len(params) {
			given[params[i].Name()] = true
		}
	}
	var values, called []string
	for _, p := range params {
		if given[p.Name()] || p.Flags()&(symbols.Variadic|symbols.Optional) != 0 || !p.Default().IsNil() {
			continue
		}
		value, ok := placeholder(p)
		if !ok {
			return
		}
		if byName {
			value = p.Name() + typed + value
		}
		values, called = append(values, value), append(called, token.TextVariablePrefix+p.Name())
	}
	end := args.Span().End - 1
	if len(values) == 0 || f.seen.Src[end] != token.CharRightParen {
		return
	}
	text := strings.Join(values, phpedit.And)
	at := uint32(len(strings.TrimRight(f.seen.Src[:end], phpedit.Spaces)))
	if n := args.Args().Len(); n > 0 {
		at = args.Args().At(n - 1).Span().End
		text = phpedit.And + text
	}
	f.stub(fmt.Sprintf(titleArguments, strings.Join(called, phpedit.And)), f.path, phpedit.Insertion(at, text))
}

// placeholder gives a value of the type of a parameter, where one can be written without knowing
// more. There is none for what is written to.
func placeholder(p codex.Param) (string, bool) {
	t := p.Type()
	if t.IsNil() || p.Flags()&symbols.ByRef != 0 {
		return token.TextNull, p.Flags()&symbols.ByRef == 0
	}
	found := map[string]bool{}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindNull, types.KindMixed:
			return token.TextNull, true
		case types.KindInt, types.KindArrayKey, types.KindScalar:
			found[zero] = true
		case types.KindFloat:
			found[zeroFloat] = true
		case types.KindString:
			found[emptyString] = true
		case types.KindBool, types.KindFalse:
			found[token.TextFalse] = true
		case types.KindArray, types.KindList, types.KindIterable:
			if !atom.NonEmpty() {
				found[emptyArray] = true
			}
		}
	}
	for _, value := range [...]string{zero, zeroFloat, emptyString, token.TextFalse, emptyArray} {
		if found[value] {
			return value, true
		}
	}
	return token.TextNone, false
}

// returnType declares what PHP makes sure that a function returns, unless another class overrides
// it and would have to declare as much.
func (f *fixer) returnType() {
	var code, body ast.Node
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethod:
			code, body = n, ast.Narrow[ast.Method](n).Body().Node()
		case ast.KindFunctionDecl:
			code, body = n, ast.Narrow[ast.FunctionDecl](n).Body().Node()
		}
		return true
	})
	if code.IsNil() || body.IsNil() {
		return
	}
	if code.Kind() == ast.KindMethod {
		class, _ := f.seen.Scan.Around(code.Span().Start)
		if class == (codex.ClassLike{}) || class.Kind() == symbols.Trait {
			return
		}
		if below, _ := f.in.Below(class.Name()); len(below) > 0 && !isPrivate(ast.Narrow[ast.Method](code)) {
			return
		}
	}
	text, told, ok := f.returned(body)
	head := strings.TrimRight(f.seen.Src[:body.Span().Start], phpedit.Spaces)
	if !ok || !strings.HasSuffix(head, token.TextRightParen) {
		return
	}
	if text == token.TextVoid && f.marksResult(code) {
		return
	}
	edits := ast.TextEdits{phpedit.Insertion(uint32(len(head)), typed+text)}
	if told != token.TextNone {
		if ast.DocOf(code) != (ast.Span{}) {
			return
		}
		at := code.Span().Start
		edits = append(edits, phpedit.Insertion(at, fmt.Sprintf(docReturns, told)+token.TextNewline+phpedit.Indentation(f.seen.Src, at)))
	}
	f.offer(fmt.Sprintf(titleReturns, text), edits...)
}

// marksResult tells whether code has the attribute that asks to use its result.
func (f *fixer) marksResult(code ast.Node) (found bool) {
	groups := ast.Nodes[ast.AttributeGroup]{}
	if m, ok := ast.As[ast.Method](code); ok {
		groups = m.Attrs()
	} else if fn, ok := ast.As[ast.FunctionDecl](code); ok {
		groups = fn.Attrs()
	}
	for _, group := range groups.All() {
		for _, attr := range group.Attrs().All() {
			r, ok := f.seen.Names.Lookup(attr.Name().ID())
			found = found || ok && strings.EqualFold(r.Name, token.TextNoDiscard)
		}
	}
	return found
}

func isPrivate(m ast.Method) bool {
	for _, modifier := range m.Modifiers().All() {
		if modifier.Token() == token.Private {
			return true
		}
	}
	return false
}

// returned writes the type of what a body returns, and that for the docblock if it says more. An
// array of which nothing is known has none.
func (f *fixer) returned(body ast.Node) (text, told string, ok bool) {
	importer := NewImporter(f.seen, body.Span().Start)
	class := func(name string) string {
		return importer.Reads(f.in, names.Class, name)
	}
	if ast.HasYield(body) {
		return class(token.TextGenerator), token.TextNone, true
	}
	var values, known []types.Type
	bare := false
	for r := range ast.Returns(body) {
		if r.Value().IsNil() {
			bare = true
			continue
		}
		values = append(values, f.seen.NativeTypeOf(r.Value().ID()))
		known = append(known, f.seen.TypeOf(r.Value().ID()))
	}
	switch {
	case len(values) == 0:
		return token.TextVoid, token.TextNone, true
	case bare || !phpedit.Ends(body) || slices.ContainsFunc(values, types.Type.IsNil), slices.ContainsFunc(known, types.Type.IsNil):
		return token.TextNone, token.TextNone, false
	}
	text, ok = phpedit.Native(f.seen.Tree.Version, class, values...)
	if !ok || text == token.TextVoid || text == token.TextNever || text == token.TextMixed {
		return token.TextNone, token.TextNone, false
	}
	arena := types.NewArena()
	told = phpedit.Told(arena, arena.Union(known...), arena.Union(values...))
	return text, told, told != token.TextNone || !strings.Contains(text, token.TextArray)
}

// matchArms adds an arm for each case of the subject that has none.
func (f *fixer) matchArms() {
	match, ok := around(f, f.issue.Span, func(m ast.Match) bool { return m.Subject().Span() == f.issue.Span })
	if !ok {
		return
	}
	known := map[string]bool{}
	for _, arm := range match.Arms().All() {
		for _, cond := range arm.Conds().All() {
			t := f.seen.TypeOf(cond.ID())
			if t.IsNil() {
				return
			}
			known[t.String()] = true
		}
	}
	subject := f.seen.TypeOf(match.Subject().ID())
	if subject.IsNil() {
		return
	}
	var missing []string
	for atom := range subject.Atoms() {
		cases, ok := f.cases(atom, match.Span().Start)
		if !ok {
			return
		}
		for _, c := range cases {
			if !known[c.of] {
				missing = append(missing, c.written)
			}
		}
	}
	end := match.Span().End - 1
	if len(missing) == 0 || f.seen.Src[end] != token.CharRightBrace {
		return
	}
	outer := phpedit.Indentation(f.seen.Src, end)
	at := uint32(len(strings.TrimRight(f.seen.Src[:end], phpedit.Spaces)))
	var text strings.Builder
	if n := match.Arms().Len(); n > 0 && !strings.HasPrefix(strings.TrimLeft(f.seen.Src[match.Arms().At(n-1).Span().End:], phpedit.Spaces), comma) {
		text.WriteString(comma)
		at = match.Arms().At(n - 1).Span().End
	}
	for _, c := range missing {
		text.WriteString(token.TextNewline + outer + phpedit.Step + c + arrow + notMatched + comma)
	}
	edit := ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: text.String()}
	if !strings.Contains(f.seen.Src[at:end], token.TextNewline) {
		edit.Text += token.TextNewline + outer
	}
	f.stub(fmt.Sprintf(titleArms, strings.Join(missing, phpedit.And)), f.path, edit)
}

// matched is a value to match with how its type is written and how it is.
type matched struct {
	of, written string
}

// cases gives the values of a type, if they can be counted.
func (f *fixer) cases(atom types.Type, at uint32) (found []matched, ok bool) {
	switch atom.Kind() {
	case types.KindBool:
		arena := types.NewArena()
		return []matched{{arena.True().String(), token.TextTrue}, {arena.False().String(), token.TextFalse}}, true
	case types.KindTrue, types.KindFalse, types.KindNull, types.KindIntLit, types.KindStringLit:
		return []matched{{atom.String(), atom.String()}}, true
	case types.KindNamed, types.KindEnumCase:
	default:
		return nil, false
	}
	k, ok := f.in.Class(atom.Class())
	if !ok || k.Decl().Kind() != symbols.Enum {
		return nil, false
	}
	enum := NewImporter(f.seen, at).Reads(f.in, names.Class, k.Name())
	arena := types.NewArena()
	for look := range k.Members() {
		if _, is := k.Case(look.Name()); is && look.Member().Kind() == symbols.Case {
			of := arena.EnumCase(k.Name(), look.Name()).String()
			if atom.Kind() == types.KindNamed || of == atom.String() {
				found = append(found, matched{of, enum + token.TextDoubleColon + look.Name()})
			}
		}
	}
	return found, true
}
