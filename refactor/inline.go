package refactor

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleInlineVariable = "Inline the variable"
	titleInlineCall     = "Inline the call"
)

func (w *work) inlineVariable() {
	v, _ := innermost[ast.Variable](w.chain)
	if v.IsNil() {
		return
	}
	name := w.text(v.Span())
	f, ok := functionOf(w.to(v.Node()))
	if !ok || name == nameThis || w.opaque(f.node) {
		return
	}
	places := w.variables(f.node)[name]
	at := slices.IndexFunc(places, w.writesTo)
	if at < 0 || slices.ContainsFunc(places[at+1:], w.writesTo) || len(places) < 2 {
		return
	}
	chain := w.to(places[at])
	n := len(chain)
	if n < 4 {
		return
	}
	assign, isAssign := ast.As[ast.Assign](chain[n-2])
	stmt, isStmt := ast.As[ast.ExprStmt](chain[n-3])
	list := statements(chain[n-4])
	if !isAssign || !isStmt || assign.Op() != token.Equals || assign.ByRef() || assign.Target().ID() != places[at].ID() || list.Len() == 0 || at != 0 || w.beforeTag(stmt.Span().Start) != stmt.Span().Start {
		return
	}
	value := assign.Value()
	if w.commented(ast.Span{Start: assign.Target().Span().End, End: value.OuterSpan().Start}) {
		return
	}
	reads := places[1:]
	if !w.readOnly(name, value, reads) || !isLiteral(value) && !w.next(list, stmt, reads) || w.destroyed(value) {
		return
	}
	removed := phpedit.Lines(w.seen.Src, stmt.Span())
	if removed.End == stmt.Span().End {
		removed = phpedit.After(w.seen.Src, removed, phpedit.Spaces)
	}
	if strings.HasSuffix(w.seen.Src[:removed.Start], leftBrace+token.TextNewline) && strings.HasPrefix(w.seen.Src[removed.End:], token.TextNewline) {
		removed.End++
	}
	edits := ast.TextEdits{phpedit.Removal(removed)}
	for _, read := range reads {
		text, ok := w.standsIn(read, w.text(value.Span()), value)
		if !ok {
			return
		}
		edits = append(edits, ast.TextEdit{Span: read.Span(), Text: text})
	}
	w.offer(Inline, titleInlineVariable, ast.Span{}, edits...)
}

// readOnly tells whether every place that reads a variable has the value of one expression.
func (w *work) readOnly(name string, value ast.Expr, reads []ast.Node) bool {
	sure := 0
	for r := range w.seen.VariableReads() {
		if token.TextVariablePrefix+r.Name != name || !slices.ContainsFunc(reads, func(n ast.Node) bool { return n.ID() == r.Node }) {
			continue
		}
		if r.Shared || r.Unnamed || len(r.By) != 1 || r.By[0] != value.ID() {
			return false
		}
		sure++
	}
	return sure == len(reads)
}

// next tells whether the only read is the first thing that the next statement does.
func (w *work) next(list ast.Nodes[ast.Stmt], stmt ast.ExprStmt, reads []ast.Node) bool {
	for i, s := range list.All() {
		if s.ID() != stmt.ID() || i+1 >= list.Len() || len(reads) != 1 {
			continue
		}
		chain := w.to(reads[0])
		at := slices.IndexFunc(chain, func(n ast.Node) bool { return n.ID() == list.At(i+1).ID() })
		return at >= 0 && w.first(chain[at:])
	}
	return false
}

// standsIn writes an expression in place of another one, or false where only a variable can be.
func (w *work) standsIn(of ast.Node, text string, value ast.Expr) (string, bool) {
	chain := w.to(of)
	parent := chain[len(chain)-2]
	switch parent.Kind() {
	case ast.KindInterpolatedString, ast.KindVariableVariable, ast.KindClosureUse, ast.KindNew, ast.KindStaticCall, ast.KindStaticPropertyFetch, ast.KindClassConstFetch,
		ast.KindGlobal, ast.KindStaticVar, ast.KindUnset, ast.KindIsset, ast.KindEmpty, ast.KindCatch, ast.KindInstanceOf:
		return token.TextNone, false
	case ast.KindCall, ast.KindArrayItem:
		if item, ok := ast.As[ast.ArrayItem](parent); !ok || item.ByRef() {
			return token.TextNone, false
		}
	case ast.KindMethodCall:
		if ast.Narrow[ast.MethodCall](parent).Name().ID() == of.ID() {
			return token.TextNone, false
		}
	case ast.KindPropertyFetch:
		if ast.Narrow[ast.PropertyFetch](parent).Name().ID() == of.ID() {
			return token.TextNone, false
		}
	case ast.KindArg:
		call := chain[len(chain)-4]
		for i, arg := range ast.ArgsOf(call).Args().All() {
			if arg.ID() == parent.ID() && w.lent(call, i, arg) {
				return token.TextNone, false
			}
		}
	}
	e, _ := ast.As[ast.Expr](of)
	if delimited(parent, e) && !loose(value) || value.Kind() != ast.KindNew && phpedit.Alone(value) && !value.Parenthesized() {
		return text, true
	}
	return parenthesized(text), true
}

// called gives what a call at the place runs, when that is only one function of the project.
func (w *work) called() (call ast.Node, declared analyzer.Declared, ok bool) {
	for _, call = range slices.Backward(w.chain) {
		var name ast.Span
		switch call.Kind() {
		case ast.KindCall:
			name = ast.Narrow[ast.Call](call).Callee().Span()
		case ast.KindMethodCall:
			if ast.Narrow[ast.MethodCall](call).Nullsafe() {
				return call, declared, false
			}
			name = ast.Narrow[ast.MethodCall](call).Name().Span()
		case ast.KindStaticCall:
			name = ast.Narrow[ast.StaticCall](call).Name().Span()
		default:
			continue
		}
		if !name.Covers(w.at) {
			return call, declared, false
		}
		uses := slices.DeleteFunc(slices.Clone(w.seen.Uses(call.ID())), func(u analyzer.Use) bool { return u.Kind == analyzer.UseRelease })
		if len(uses) != 1 || !uses[0].Known() || uses[0].Kind != analyzer.UseCall {
			return call, declared, false
		}
		declared, ok = uses[0].Declared(w.in)
		return call, declared, ok && declared.Member.File() != nil
	}
	return call, declared, false
}

func (w *work) inlineCall() {
	call, of, ok := w.called()
	if !ok || !w.settled(call, of) || !slices.Contains(w.s.Files(), of.Member.File().Path()) {
		return
	}
	path := of.Member.File().Path()
	there, err := w.s.InspectUses(path)
	if err != nil || there.Scan.StrictTypes() != w.seen.Scan.StrictTypes() || !there.Tree.Clean() {
		return
	}
	code := declarationAt(there, of.Member.Span())
	f, isFunction := functionOf([]ast.Node{code})
	if !isFunction || ast.ReturnsReference(code) {
		return
	}
	body := statements(f.body)
	if body.Len() != 1 {
		return
	}
	result, ok := ast.As[ast.Return](body.At(0))
	if !ok || result.Value().IsNil() {
		return
	}
	value := result.Value()
	callee := &work{s: w.s, in: w.in, path: path, seen: there}
	if callee.opaque(f.body) || callee.writes(value.Node()) || !w.movable(callee, value, of) {
		return
	}
	given, ok := w.given(call, of.Member)
	if !ok || !w.gives(callee, value, of) {
		return
	}
	text, ok := carry(callee, value.Span(), w, w.at.Start, given)
	if !ok {
		return
	}
	e, _ := ast.As[ast.Expr](call)
	chain := w.to(call)
	parent := chain[len(chain)-2]
	if parent.Kind() == ast.KindExprStmt || slices.ContainsFunc(chain, func(n ast.Node) bool { return n.Kind() == ast.KindInterpolatedString }) {
		return
	}
	if (!delimited(parent, e) || loose(value)) && (!phpedit.Alone(value) || value.Parenthesized()) {
		text = parenthesized(text)
	}
	w.offer(Inline, titleInlineCall, ast.Span{}, ast.TextEdit{Span: call.Span(), Text: text})
}

// declarationAt gives the function or method that is declared at a place.
func declarationAt(seen session.Inspection, at ast.Span) (code ast.Node) {
	ast.Covering(seen.Tree, at, func(n ast.Node) bool {
		if n.Kind() == ast.KindMethod || n.Kind() == ast.KindFunctionDecl {
			code = n
		}
		return code.IsNil()
	})
	return code
}

// settled tells whether a call runs the code of one declaration and nothing else.
func (w *work) settled(call ast.Node, of analyzer.Declared) bool {
	if of.Member.NumParams() > 0 && of.Member.Flags()&symbols.Abstract != 0 {
		return false
	}
	if call.Kind() == ast.KindCall {
		return of.Class == codex.ClassLike{}
	}
	k, _, ok := w.class()
	if !ok || k.Decl() != of.Class || k.Decl().Kind() == symbols.Trait {
		return false
	}
	if c, ok := ast.As[ast.MethodCall](call); ok && w.text(c.Object().Span()) != nameThis {
		return false
	}
	if of.Member.Visibility() == symbols.Private || of.Member.Flags()&symbols.Final != 0 || k.Decl().Flags()&symbols.Final != 0 || k.Decl().Kind() == symbols.Enum {
		return true
	}
	return false
}

// movable tells whether the value of a function is the same in the code that calls it.
func (w *work) movable(callee *work, value ast.Expr, of analyzer.Declared) bool {
	static := of.Member.Flags()&symbols.Static != 0
	fine := true
	ast.Walk(value, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMagicConst, ast.KindClosure, ast.KindArrowFunction, ast.KindMatch, ast.KindNew, ast.KindYield, ast.KindYieldFrom, ast.KindThrow, ast.KindInterpolatedString:
			fine = fine && n.Kind() == ast.KindNew && ast.Narrow[ast.New](n).Anonymous().IsNil()
		case ast.KindCall:
			fine = fine && !readsArguments[token.ToLowerASCII(ast.FunctionName(callee.seen.Src, ast.Narrow[ast.Call](n)))]
		case ast.KindName:
			fine = fine && (!static || !strings.EqualFold(callee.text(n.Span()), token.TextStatic))
		}
		return fine
	})
	return fine
}

// given gives the text for each parameter of a call, when evaluating it there makes no difference.
func (w *work) given(call ast.Node, m codex.Member) (map[string]string, bool) {
	given := map[string]string{}
	args := ast.ArgsOf(call)
	if args.RestPlaceholder() || args.Args().Len() > m.NumParams() {
		return nil, false
	}
	params := slices.Collect(m.Params())
	checker := types.NewChecker(w.in)
	for i, p := range params {
		if p.Flags()&(symbols.ByRef|symbols.Variadic) != 0 {
			return nil, false
		}
		name := token.TextVariablePrefix + p.Name()
		if i >= args.Args().Len() {
			value := p.Default()
			if value.IsNil() || !value.Constant() || value.Kind() == types.KindEnumCase {
				return nil, false
			}
			text, ok := w.defaultOf(m, i)
			if !ok {
				return nil, false
			}
			given[name] = text
			continue
		}
		arg := args.Args().At(i)
		if arg.Unpack() || arg.Placeholder() || !arg.Name().IsNil() || !inert(arg.Value(), false) || arg.Value().Kind() == ast.KindMagicConst {
			return nil, false
		}
		passed := w.seen.NativeTypeOf(arg.Value().ID())
		if takes := p.Native(); !takes.IsNil() && (passed.IsNil() || !checker.Contains(takes, passed) || floats(takes) != floats(passed)) {
			return nil, false
		}
		if arg.Value().Kind() == ast.KindVariable && !w.sure(w.text(arg.Value().Span())) {
			return nil, false
		}
		given[name] = w.text(arg.Value().Span())
	}
	return given, true
}

// floats tells whether a type has floats, of which PHP makes one from an int.
func floats(t types.Type) bool {
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindFloat || atom.Kind() == types.KindFloatLit {
			return true
		}
	}
	return false
}

// sure tells whether a variable is set where the refactoring is.
func (w *work) sure(name string) bool {
	return name == nameThis || slices.ContainsFunc(w.seen.VariablesAt(w.at.Start), func(v analyzer.Variable) bool {
		return token.TextVariablePrefix+v.Name == name && !v.Possibly
	})
}

// defaultOf gives the default of a parameter where that is a literal.
func (w *work) defaultOf(m codex.Member, i int) (string, bool) {
	seen, err := w.s.InspectUses(m.File().Path())
	if err != nil {
		return token.TextNone, false
	}
	params := ast.ParamsOf(declarationAt(seen, m.Span()))
	if i >= params.Len() || !isLiteral(params.At(i).Default()) {
		return token.TextNone, false
	}
	return params.At(i).Default().Span().Text(seen.Src), true
}

// gives tells whether the value of a function is what a call of it gives, which PHP makes the
// declared type of.
func (w *work) gives(callee *work, value ast.Expr, of analyzer.Declared) bool {
	declared := of.Member.Native()
	if declared.IsNil() {
		return true
	}
	found := callee.seen.NativeTypeOf(value.ID())
	return !found.IsNil() && types.NewChecker(w.in).Contains(declared, found) && floats(declared) == floats(found)
}

// carry gives the text of some code as it means the same at a place of another file, with other
// texts for some variables. It is false when something in it cannot be written there.
func carry(from *work, span ast.Span, to *work, at uint32, instead map[string]string) (string, bool) {
	importer := fixes.NewImporter(to.seen, at)
	var edits ast.TextEdits
	fine := true
	write := func(place ast.Span, text string) {
		edits = append(edits, ast.TextEdit{Span: ast.Span{Start: place.Start - span.Start, End: place.End - span.Start}, Text: text})
	}
	class := func(place ast.Span, name string) {
		if text := from.text(place); !strings.HasPrefix(text, token.TextNamespaceSeparator) && !strings.EqualFold(to.seen.Names.Class(text, at), name) {
			write(place, importer.Reads(from.in, names.Class, name))
		}
	}
	ast.Walk(from.seen.Tree.Program(), func(n ast.Node) bool {
		place := n.Span()
		if place.End <= span.Start || place.Start >= span.End {
			return n.Kind() == ast.KindProgram
		}
		if !span.Covers(place) {
			return true
		}
		if text, ok := instead[from.text(place)]; ok && n.Kind() == ast.KindVariable {
			write(place, text)
			return false
		}
		r, ok := from.seen.Names.Lookup(n.ID())
		if !ok || token.IsClassFetchWord(from.text(place)) {
			return true
		}
		if r.Symbol == names.Class {
			class(place, r.Name)
		} else if from.path != to.path && !strings.HasPrefix(from.text(place), token.TextNamespaceSeparator) {
			name := r.Name
			if !fixes.Declared(from.in, r.Symbol, name) {
				name = r.Global()
			}
			if text := from.text(place); r.Fallback && name == r.Global() && !fixes.Declared(from.in, r.Symbol, prefixed(to.seen.Names.Namespace(at), text)) {
				return true
			}
			write(place, importer.Reads(from.in, r.Symbol, name))
		}
		return true
	})
	var doc phpdoc.Doc
	for comment := range from.seen.Tree.Docs() {
		if !span.Covers(comment.Doc) {
			continue
		}
		doc.Parse(from.seen.Src, comment.Doc)
		for name := range doc.Names() {
			if full := from.seen.Names.Class(name.Text(), comment.Next); fixes.Declared(from.in, names.Class, full) {
				class(name.Span(), full)
			}
		}
	}
	text, err := edits.Apply(from.text(span))
	return text, fine && err == nil
}

func prefixed(namespace, name string) string {
	if namespace == token.TextNone {
		return name
	}
	return namespace + token.TextNamespaceSeparator + name
}
