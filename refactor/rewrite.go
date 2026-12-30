package refactor

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titlePromote = "Promote the properties of the constructor"
	titleArrow   = "Write an arrow function"
	titleMatch   = "Write a match"
	titleNative  = "Declare the type of the docblock"

	arrow       = " => "
	defaultArm  = "default"
	wordFn      = "fn"
	wordMatch   = "match "
	defaultNull = " = null"
)

func (w *work) toArrow() {
	c, i := innermost[ast.Closure](w.chain)
	if c.IsNil() || w.seen.Tree.Version < token.PHP74 || c.Body().Stmts().Len() != 1 {
		return
	}
	if f, ok := functionOf(w.chain); ok && f.node.ID() != c.ID() {
		return
	}
	result, ok := ast.As[ast.Return](c.Body().Stmts().At(0))
	if !ok || result.Value().IsNil() || w.opaque(c.Body().Node()) {
		return
	}
	value := result.Value()
	inside := map[string]bool{}
	for _, p := range c.Params().All() {
		inside[w.text(p.Var().Span())] = true
	}
	used := w.variables(value.Node())
	for _, use := range c.Uses().All() {
		name := w.text(use.Var().Span())
		if use.ByRef() || len(used[name]) == 0 || !slices.ContainsFunc(w.seen.VariablesAt(c.Span().Start), func(v analyzer.Variable) bool { return token.TextVariablePrefix+v.Name == name && !v.Possibly }) {
			return
		}
		inside[name] = true
	}
	for name := range used {
		if !inside[name] && name != nameThis {
			return
		}
	}
	open := c.Body().Span().Start
	head := ast.Span{Start: open, End: value.OuterSpan().Start}
	tail := ast.Span{Start: value.OuterSpan().End, End: c.Span().End}
	if w.commented(head) || w.commented(tail) {
		return
	}
	word, params := w.tokenIn(token.Function, c.Span()), w.closing(c)
	if word < 0 || params == 0 {
		return
	}
	edits := ast.TextEdits{{Span: ast.Span{Start: uint32(word), End: uint32(word) + uint32(len(token.TextFunction))}, Text: wordFn}}
	edits[0].Span = phpedit.After(w.seen.Src, edits[0].Span, phpedit.Blanks)
	before := strings.TrimRight(w.seen.Src[:open], phpedit.Spaces)
	if n := c.Uses().Len(); n > 0 {
		last := c.Uses().At(n - 1).Span().End
		closes := last + uint32(strings.IndexByte(w.seen.Src[last:], token.CharRightParen)) + 1
		edits = append(edits, phpedit.Removal(ast.Span{Start: params, End: closes}))
	}
	edits = append(edits, ast.TextEdit{Span: ast.Span{Start: uint32(len(before)), End: value.OuterSpan().Start}, Text: arrow}, phpedit.Removal(tail))
	if parent := w.chain[i-1]; !delimited(parent, c.Expr()) {
		edits = append(edits, phpedit.Insertion(c.Span().Start, token.TextLeftParen), phpedit.Insertion(c.Span().End, token.TextRightParen))
	}
	w.offer(Rewrite, titleArrow, ast.Span{}, edits...)
}

// tokenIn gives where the first token of a kind in a place starts, or -1.
func (w *work) tokenIn(kind token.Kind, at ast.Span) int {
	for _, t := range lexer.Lex(w.seen.Src, w.seen.Tree.Version) {
		if t.Kind == kind && t.Start >= at.Start && t.Start < at.End {
			return int(t.Start)
		}
	}
	return -1
}

// closing gives where the parameters of a closure end, with their parenthesis.
func (w *work) closing(c ast.Closure) uint32 {
	tokens := lexer.Lex(w.seen.Src, w.seen.Tree.Version)
	started := false
	for i, t := range tokens {
		if t.Start < c.Span().Start {
			continue
		}
		started = started || t.Kind == token.Function
		if started && t.Kind == token.LeftParen {
			return tokens[lexer.MatchingClose(tokens, i)].Start + 1
		}
	}
	return 0
}

// arm is a case of a switch as an arm of a match has it.
type arm struct {
	conds []string
	text  string
	other bool
}

func (w *work) toMatch() {
	s, _ := innermost[ast.Switch](w.chain)
	if s.IsNil() || w.seen.Tree.Version < token.PHP80 {
		return
	}
	if first := s.Cases(); first.Len() == 0 || w.at.Start > first.At(0).Span().Start {
		return
	}
	f, ok := functionOf(w.chain)
	if ok && ast.ReturnsReference(f.node) {
		return
	}
	var arms []arm
	var open arm
	target := token.TextNone
	returns, assigns := false, false
	for at, c := range s.Cases().All() {
		if c.Cond().IsNil() {
			open.other = true
		} else {
			if !w.sameAs(s.Subject(), c.Cond()) {
				return
			}
			open.conds = append(open.conds, w.text(c.Cond().Span()))
		}
		if c.Stmts().Len() == 0 {
			if at == s.Cases().Len()-1 {
				return
			}
			continue
		}
		value, to, throws, ok := w.armOf(c.Stmts(), at == s.Cases().Len()-1)
		if !ok || w.commentsAround(c, value) {
			return
		}
		returns = returns || !throws && to == token.TextNone
		assigns = assigns || to != token.TextNone
		if to != token.TextNone && target != token.TextNone && target != to {
			return
		}
		if to != token.TextNone {
			target = to
		}
		open.text = w.text(value.Span())
		if value.Parenthesized() {
			open.text = w.text(value.OuterSpan())
		}
		arms = append(arms, open)
		open = arm{}
	}
	others := 0
	for _, a := range arms {
		if a.other {
			others++
		}
	}
	if others != 1 || returns == assigns {
		return
	}
	outer := phpedit.Indentation(w.seen.Src, s.Span().Start)
	var out strings.Builder
	if returns {
		out.WriteString(token.TextReturn + phpedit.Space)
	} else {
		out.WriteString(target + assigned)
	}
	out.WriteString(wordMatch + parenthesized(w.text(s.Subject().Span())) + phpedit.Space + leftBrace + token.TextNewline)
	for _, a := range arms {
		cond := strings.Join(a.conds, phpedit.And)
		if a.other {
			cond = defaultArm
		}
		out.WriteString(outer + phpedit.Step + cond + arrow + a.text + commaEnds)
	}
	out.WriteString(outer + rightBrace + statementEnds)
	w.offer(Rewrite, titleMatch, ast.Span{}, ast.TextEdit{Span: s.Span(), Text: out.String()})
}

const commaEnds = ",\n"

// armOf reads what a case does when that is one value to return, to assign or to throw.
func (w *work) armOf(stmts ast.Nodes[ast.Stmt], last bool) (value ast.Expr, target string, throws, ok bool) {
	stmt := stmts.At(0)
	if r, is := ast.As[ast.Return](stmt); is {
		return r.Value(), target, false, stmts.Len() == 1 && !r.Value().IsNil()
	}
	e, is := ast.As[ast.ExprStmt](stmt)
	if !is {
		return value, target, false, false
	}
	if e.Expr().Kind() == ast.KindThrow {
		return e.Expr(), target, true, stmts.Len() == 1
	}
	a, is := ast.As[ast.Assign](e.Expr())
	if !is || a.Op() != token.Equals || a.ByRef() || a.Target().Kind() != ast.KindVariable {
		return value, target, false, false
	}
	breaks := last && stmts.Len() == 1
	if stmts.Len() == 2 {
		b, is := ast.As[ast.Break](stmts.At(1))
		breaks = is && b.Levels().IsNil()
	}
	return a.Value(), w.text(a.Target().Span()), false, breaks
}

func (w *work) commentsAround(c ast.Case, value ast.Expr) bool {
	after := c.Span().Start
	if !c.Cond().IsNil() {
		after = c.Cond().OuterSpan().End
	}
	return w.commented(ast.Span{Start: after, End: value.Span().Start}) || w.commented(ast.Span{Start: value.Span().End, End: c.Span().End})
}

// sameAs tells whether == of two values is the same as ===.
func (w *work) sameAs(subject, cond ast.Expr) bool {
	x, y := w.seen.NativeTypeOf(subject.ID()), w.seen.NativeTypeOf(cond.ID())
	if x.IsNil() || y.IsNil() {
		return false
	}
	kind := types.KindNone
	for _, t := range [...]types.Type{x, y} {
		for atom := range t.Atoms() {
			is := atom.Kind()
			switch is {
			case types.KindInt, types.KindIntLit:
				is = types.KindInt
			case types.KindString, types.KindStringLit:
				is = types.KindString
			case types.KindEnumCase:
			case types.KindNamed:
				k, ok := w.in.Class(atom.Class())
				if !ok || k.Decl().Kind() != symbols.Enum {
					return false
				}
				is = types.KindEnumCase
			default:
				return false
			}
			if kind != types.KindNone && kind != is {
				return false
			}
			kind = is
		}
	}
	if kind == types.KindString {
		text, ok := y.StringValue()
		return ok && !lexer.IsNumeric(text)
	}
	return true
}

func (w *work) promote() {
	method, _ := innermost[ast.Method](w.chain)
	k, decl, ok := w.class()
	if !ok || w.seen.Tree.Version < token.PHP80 {
		return
	}
	class, is := ast.As[ast.ClassDecl](decl)
	if !is {
		return
	}
	property, _ := innermost[ast.Property](w.chain)
	if method.IsNil() && property.IsNil() || !method.IsNil() && !strings.EqualFold(w.text(method.Name().Span()), token.TextConstructor) {
		return
	}
	properties := map[string]ast.Property{}
	var order []string
	constructor := -1
	for _, m := range class.Members().All() {
		if p, is := ast.As[ast.Property](m); is {
			for _, item := range p.Items().All() {
				name := w.text(item.Var().Span())
				order = append(order, name)
				properties[name] = p
			}
			continue
		}
		if c, is := ast.As[ast.Method](m); is && strings.EqualFold(w.text(c.Name().Span()), token.TextConstructor) {
			method, constructor = c, len(order)
		}
	}
	if constructor < 0 || method.Body().IsNil() {
		return
	}
	statics := func(p ast.Property) bool { return hasModifier(p.Modifiers(), token.Static) }
	params := map[string]ast.Param{}
	for _, p := range method.Params().All() {
		params[w.text(p.Var().Span())] = p
	}
	var edits ast.TextEdits
	promoted := map[string]bool{}
	for _, stmt := range method.Body().Stmts().All() {
		name, given, simple := w.assignsProperty(stmt)
		if !simple {
			break
		}
		target, declared := properties[name]
		if !declared || target.Hooks().Len() > 0 || statics(target) {
			break
		}
		param, passed := params[given]
		if !passed || given != name || promoted[name] || !w.promotes(k, target, param, method) {
			continue
		}
		promoted[name] = true
		end := target.Modifiers().At(target.Modifiers().Len() - 1).Span().End
		text := strings.ReplaceAll(w.text(ast.Span{Start: target.Modifiers().At(0).Span().Start, End: end}), token.TextVar, token.TextPublic) + phpedit.Space
		if target.Doc() != (ast.Span{}) {
			text = w.text(target.Doc()) + phpedit.Space + text
		}
		edits = append(edits, phpedit.Insertion(w.paramStart(param), text), phpedit.Removal(w.withDoc(target)), phpedit.Removal(phpedit.Lines(w.seen.Src, stmt.Span())))
	}
	if len(promoted) == 0 || !property.IsNil() && !promoted[w.text(property.Items().At(0).Var().Span())] {
		return
	}
	var after []string
	for i := 0; i <= len(order); i++ {
		if i == constructor {
			for _, p := range method.Params().All() {
				if name := w.text(p.Var().Span()); promoted[name] || p.Modifiers().Len() > 0 {
					after = append(after, name)
				}
			}
		}
		if i < len(order) && !promoted[order[i]] {
			after = append(after, order[i])
		}
	}
	before := slices.Clone(order)
	for _, p := range slices.Backward(slices.Collect(paramsOf(method))) {
		if p.Modifiers().Len() > 0 {
			before = slices.Insert(before, constructor, w.text(p.Var().Span()))
		}
	}
	if slices.Equal(before, after) {
		w.offer(Rewrite, titlePromote, ast.Span{}, edits...)
	}
}

func paramsOf(m ast.Method) func(func(ast.Param) bool) {
	return func(yield func(ast.Param) bool) {
		for _, p := range m.Params().All() {
			if !yield(p) {
				return
			}
		}
	}
}

func (w *work) paramStart(p ast.Param) uint32 {
	if !p.Type().IsNil() {
		return p.Type().Span().Start
	}
	return p.Var().Span().Start
}

// withDoc gives the lines of a property with its docblock and an empty line behind it.
func (w *work) withDoc(p ast.Property) ast.Span {
	at := p.Span()
	if doc := p.Doc(); doc != (ast.Span{}) {
		at.Start = min(at.Start, doc.Start)
	}
	at = phpedit.Lines(w.seen.Src, at)
	if rest := w.seen.Src[at.End:]; strings.HasPrefix(rest, token.TextNewline) {
		at.End++
	}
	return at
}

// assignsProperty reads $this->name = $variable, where the value may also be a literal.
func (w *work) assignsProperty(stmt ast.Stmt) (name, given string, ok bool) {
	e, is := ast.As[ast.ExprStmt](stmt)
	if !is {
		return name, given, false
	}
	a, is := ast.As[ast.Assign](e.Expr())
	if !is || a.ByRef() || a.Op() != token.Equals || !inert(a.Value(), false) {
		return name, given, false
	}
	fetch, is := ast.As[ast.PropertyFetch](a.Target())
	if !is || w.text(fetch.Object().Span()) != nameThis || fetch.Name().Kind() != ast.KindIdentifierExpr {
		return name, given, false
	}
	return token.TextVariablePrefix + w.text(fetch.Name().Span()), w.text(a.Value().Span()), true
}

func (w *work) promotes(k codex.Class, p ast.Property, param ast.Param, constructor ast.Method) bool {
	if p.Items().Len() != 1 || !p.Items().At(0).Default().IsNil() || p.Attrs().Len() > 0 || param.Attrs().Len() > 0 || p.Modifiers().Len() == 0 ||
		param.ByRef() || param.Variadic() || param.Modifiers().Len() > 0 || p.Type().IsNil() != param.Type().IsNil() {
		return false
	}
	if !p.Type().IsNil() && !strings.EqualFold(w.text(p.Type().Span()), w.text(param.Type().Span())) {
		return false
	}
	if d := param.Default(); !d.IsNil() && strings.EqualFold(w.text(d.Span()), token.TextNull) && !param.Type().IsNil() && !strings.HasPrefix(w.text(param.Type().Span()), phpedit.Nullable) && !strings.Contains(strings.ToLower(w.text(param.Type().Span())), token.TextNull) {
		return false
	}
	return !w.commented(ast.Span{Start: p.Span().Start, End: p.Span().End}) && k.Decl().Kind() == symbols.Class && !ast.ReturnsReference(constructor.Node())
}

// toNative declares the type that only a docblock gives a parameter, a result or a property.
func (w *work) toNative() {
	if p, i := innermost[ast.Param](w.chain); !p.IsNil() && i > 0 && p.Var().Span().Covers(w.at) {
		w.nativeParameter(p, w.chain[i-1])
		return
	}
	for _, n := range slices.Backward(w.chain) {
		switch n.Kind() {
		case ast.KindMethod:
			if m := ast.Narrow[ast.Method](n); m.Name().Span().Covers(w.at) && m.ReturnType().IsNil() {
				w.nativeResult(n, m.Name())
			}
			return
		case ast.KindFunctionDecl:
			if f := ast.Narrow[ast.FunctionDecl](n); f.Name().Span().Covers(w.at) && f.ReturnType().IsNil() {
				w.nativeResult(n, f.Name())
			}
			return
		case ast.KindProperty:
			w.nativeProperty(ast.Narrow[ast.Property](n))
			return
		}
	}
}

// memberOf gives the declaration of a function or a method, and its place in its class.
func (w *work) memberOf(n ast.Node, name string) (m codex.Member, look codex.Lookup, k codex.Class, ok bool) {
	if n.Kind() == ast.KindFunctionDecl {
		m, ok = w.seen.Scan.FunctionAt(n.Span())
		return m, look, k, ok
	}
	if k, _, ok = w.class(); !ok || k.Decl().Kind() == symbols.Trait {
		return m, look, k, false
	}
	look, ok = k.Method(name)
	return look.Member(), look, k, ok && look.Declaring() == k.Decl()
}

// alone tells whether no other class has something to say about the signature of a method.
func (w *work) alone(n ast.Node, look codex.Lookup, k codex.Class) bool {
	if n.Kind() == ast.KindFunctionDecl || strings.EqualFold(look.Name(), token.TextConstructor) || look.Visibility() == symbols.Private {
		return true
	}
	for range look.Overridden() {
		return false
	}
	below, _ := w.in.Below(k.Name())
	return len(below) == 0
}

func (w *work) nativeOf(doc types.Type) (string, bool) {
	if doc.IsNil() {
		return token.TextNone, false
	}
	return phpedit.Native(w.seen.Tree.Version, w.className, doc)
}

// hasStatic tells of a type with static, which only a result can have.
func hasStatic(written string) bool {
	return slices.Contains(strings.Split(strings.TrimPrefix(written, phpedit.Nullable), alternative), token.TextStatic)
}

func (w *work) nativeParameter(p ast.Param, of ast.Node) {
	if !p.Type().IsNil() || of.Kind() != ast.KindMethod && of.Kind() != ast.KindFunctionDecl {
		return
	}
	name := token.TextNone
	if m, ok := ast.As[ast.Method](of); ok {
		name = w.text(m.Name().Span())
	}
	m, look, k, ok := w.memberOf(of, name)
	if !ok || !w.alone(of, look, k) {
		return
	}
	for declared := range m.Params() {
		if token.TextVariablePrefix+declared.Name() != w.text(p.Var().Span()) {
			continue
		}
		text, ok := w.nativeOf(declared.DocType())
		if !ok || text == token.TextVoid || text == token.TextNever || hasStatic(text) || !w.takesDefault(declared) {
			return
		}
		at := p.Var().Span().Start
		if p.ByRef() || p.Variadic() {
			at -= uint32(len(w.seen.Src[:at]) - len(strings.TrimRight(w.seen.Src[:at], byReference+spread+phpedit.Blanks)))
			at = phpedit.After(w.seen.Src, ast.Span{Start: at, End: at}, phpedit.Blanks).End
		}
		w.offer(Rewrite, titleNative, ast.Span{}, phpedit.Insertion(at, text+phpedit.Space))
	}
}

const (
	alternative = "|"
	byReference = "&"
	spread      = "."
)

// takesDefault tells whether the default of a parameter is of its documented type.
func (w *work) takesDefault(p codex.Param) bool {
	return p.Default().IsNil() || types.NewChecker(w.in).Contains(p.DocType(), p.Default())
}

func (w *work) nativeResult(n ast.Node, name ast.Identifier) {
	word := w.text(name.Span())
	m, look, k, ok := w.memberOf(n, word)
	if !ok || !w.alone(n, look, k) || strings.EqualFold(word, token.TextConstructor) || strings.EqualFold(word, token.TextDestructor) {
		return
	}
	text, ok := w.nativeOf(m.DocType())
	if !ok || text == token.TextCallable {
		return
	}
	f, ok := functionOf([]ast.Node{n})
	end := n.Span().End
	if ok {
		end = f.body.Span().Start
	}
	head := strings.TrimRight(w.seen.Src[:end], phpedit.Spaces+statementEnds)
	if !strings.HasSuffix(head, token.TextRightParen) || ok && !w.holds(f, text) {
		return
	}
	w.offer(Rewrite, titleNative, ast.Span{}, phpedit.Insertion(uint32(len(head)), typed+text))
}

// holds tells whether PHP takes the code of a function with a type for its result.
func (w *work) holds(f function, native string) bool {
	value, none := false, false
	for r := range ast.Returns(f.body) {
		value, none = value || !r.Value().IsNil(), none || r.Value().IsNil()
	}
	switch native {
	case token.TextVoid:
		return !value && !ast.HasYield(f.body)
	case token.TextNever:
		return !value && !none && !ast.HasYield(f.body)
	}
	return !none && (!ast.HasYield(f.body) || native == token.TextIterable || yielding[token.ToLowerASCII(lexer.LastSegment(native))])
}

const (
	lowerGenerator   = "generator"
	lowerIterator    = "iterator"
	lowerTraversable = "traversable"
)

// yielding are the types that a generator is of.
var yielding = map[string]bool{lowerGenerator: true, lowerIterator: true, lowerTraversable: true}

func (w *work) nativeProperty(p ast.Property) {
	k, _, ok := w.class()
	if !ok || p.Items().Len() != 1 || !p.Type().IsNil() || k.Decl().Kind() == symbols.Trait || !p.Items().At(0).Var().Span().Covers(w.at) || p.Hooks().Len() > 0 {
		return
	}
	item := p.Items().At(0)
	name := strings.TrimPrefix(w.text(item.Var().Span()), token.TextVariablePrefix)
	look, ok := k.Property(name)
	if !ok || look.Declaring() != k.Decl() {
		return
	}
	if parent, has := w.in.Class(k.Decl().Parent()); has {
		if _, above := parent.Property(name); above {
			return
		}
	}
	below, _ := w.in.Below(k.Name())
	for _, b := range below {
		if sub, ok := w.in.Class(b.Name()); ok {
			if other, ok := sub.Property(name); ok && other.Declaring() != k.Decl() {
				return
			}
		}
	}
	doc := look.Member().DocType()
	text, ok := w.nativeOf(doc)
	if !ok || text == token.TextVoid || text == token.TextNever || hasStatic(text) || strings.Contains(text, token.TextCallable) {
		return
	}
	at := item.Var().Span()
	edits := ast.TextEdits{phpedit.Insertion(at.Start, text+phpedit.Space)}
	switch value := item.Default(); {
	case value.IsNil() && !doc.HasAtom(types.NewArena().Null()):
		return
	case value.IsNil():
		edits = append(edits, phpedit.Insertion(at.End, defaultNull))
	case !types.NewChecker(w.in).Contains(doc, look.Member().Value()):
		return
	}
	w.offer(Rewrite, titleNative, ast.Span{}, edits...)
}
