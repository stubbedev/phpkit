package refactor

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleVariable  = "Extract a variable"
	titleConstant  = "Extract a constant"
	titleMethod    = "Extract a method"
	titleFunction  = "Extract a function"
	titleInterface = "Extract an interface"

	nameValue     = "value"
	nameConstant  = "VALUE"
	nameExtracted = "extracted"
	getterPrefix  = "get"
	suffix        = "Interface"
	phpExtension  = ".php"

	typed         = ": "
	docStart      = "/**"
	tagVar        = "@var"
	docOpens      = docStart + "\n"
	docLine       = " * "
	docCloses     = " */\n"
	opensBody     = "\n{\n"
	closesBody    = "}\n"
	longestInName = 32
)

func (w *work) selected() (ast.Expr, bool) {
	e := ast.ExprSpanning(w.seen.Tree.Program().Node(), w.at)
	if e.IsNil() || ast.IsMissing(e) {
		return e, false
	}
	switch e.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindIdentifierExpr, ast.KindBadExpr, ast.KindList:
		return e, false
	}
	return e, true
}

func (w *work) extractVariable() {
	e, ok := w.selected()
	if !ok {
		return
	}
	chain := w.to(e.Node())
	f, ok := functionOf(chain)
	if !ok || w.opaque(f.node) || w.destroyed(e) {
		return
	}
	at := len(chain) - 1
	for at > f.at && !slices.ContainsFunc(stmtNodes(chain[at-1]), func(s ast.Node) bool { return s.ID() == chain[at].ID() }) {
		at--
	}
	if at == f.at || len(chain)-at < 2 || chain[at].Kind() == ast.KindExprStmt && len(chain)-at == 2 || !w.first(chain[at:]) {
		return
	}
	taken := w.variables(f.node)
	name := free(nameOf(w.seen, e), func(name string) bool {
		_, used := taken[token.TextVariablePrefix+name]
		return used
	})
	stmt := w.beforeTag(chain[at].Span().Start)
	written := token.TextVariablePrefix + name
	edits := ast.TextEdits{
		phpedit.Insertion(stmt, written+assigned+w.text(e.Span())+statementEnds+token.TextNewline+phpedit.Indentation(w.seen.Src, stmt)),
		{Span: e.Span(), Text: written},
	}
	w.offer(Extract, titleVariable, placed(edits, 0, len(token.TextVariablePrefix), len(name)), edits...)
}

// beforeTag gives where the docblock before a statement starts if it is about a variable of it.
func (w *work) beforeTag(stmt uint32) uint32 {
	before := strings.TrimRight(w.seen.Src[:stmt], phpedit.Spaces)
	if !strings.HasSuffix(before, token.TextBlockCommentEnd) {
		return stmt
	}
	if at := strings.LastIndex(before, docStart); at >= 0 && strings.Contains(before[at:], tagVar) {
		return uint32(at)
	}
	return stmt
}

func stmtNodes(n ast.Node) (nodes []ast.Node) {
	for _, s := range statements(n).All() {
		nodes = append(nodes, s.Node())
	}
	return nodes
}

// nameOf gives a name for the value of an expression, after what it is.
func nameOf(seen session.Inspection, e ast.Expr) string {
	var word string
	if class := ast.ClassName(seen.Src, e); class == token.TextNone {
		switch e.Kind() {
		case ast.KindNew:
			word = lexer.LastSegment(ast.ClassName(seen.Src, ast.Narrow[ast.New](e).Class()))
		case ast.KindCall:
			word = lexer.LastSegment(ast.FunctionName(seen.Src, ast.Narrow[ast.Call](e)))
		default:
			if _, name, _ := ast.MemberAccess(e.Node()); !name.IsNil() && name.Kind() == ast.KindIdentifierExpr {
				word = name.Span().Text(seen.Src)
			}
		}
	}
	if len(word) > len(getterPrefix) && strings.HasPrefix(word, getterPrefix) && unicode.IsUpper(rune(word[len(getterPrefix)])) {
		word = word[len(getterPrefix):]
	}
	var out strings.Builder
	for part := range strings.SplitSeq(word, noWord) {
		if part == token.TextNone {
			continue
		}
		if out.Len() == 0 {
			if strings.ToUpper(part) == part {
				part = strings.ToLower(part)
			}
			out.WriteString(strings.ToLower(part[:1]) + part[1:])
		} else {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	if name := out.String(); lexer.IsLabel(name) && name != token.TextThis {
		return name
	}
	return nameValue
}

// class gives the class that the place is in, with its declaration in the tree.
func (w *work) class() (k codex.Class, decl ast.Node, ok bool) {
	for _, n := range slices.Backward(w.chain) {
		switch n.Kind() {
		case ast.KindClassDecl, ast.KindEnumDecl, ast.KindInterfaceDecl, ast.KindTraitDecl:
			scanned, found := w.seen.Scan.ClassAt(n.Span())
			if !found {
				return k, decl, false
			}
			k, ok = w.in.Class(scanned.Name())
			return k, n, ok && k.Decl().File().Path() == w.path && k.Decl().Span() == n.Span()
		}
	}
	return k, decl, false
}

// opened gives where the body of a class begins.
func (w *work) opened(decl ast.Node) uint32 {
	from := decl.Span().Start
	if c, ok := ast.As[ast.ClassDecl](decl); ok && !c.Args().IsNil() {
		from = c.Args().Span().End
	}
	return from + uint32(strings.IndexByte(w.seen.Src[from:], token.CharLeftBrace)) + 1
}

func (w *work) extractConstant() {
	e, ok := w.selected()
	if !ok || !isLiteral(e) || strings.HasPrefix(w.text(e.Span()), token.TextHeredocStart) {
		return
	}
	k, decl, ok := w.class()
	if !ok || k.Decl().Kind() == symbols.Trait {
		return
	}
	member := false
	for _, n := range w.chainOf(e.Span()) {
		switch n.Kind() {
		case ast.KindMethod, ast.KindProperty:
			member = true
		case ast.KindClassDecl, ast.KindEnumDecl:
			member = false
		case ast.KindClosure, ast.KindArrowFunction, ast.KindInterpolatedString:
			return
		}
	}
	if !member || len(decl.Span().Text(w.seen.Src)) == 0 {
		return
	}
	private := token.TextPrivate + phpedit.Space
	if k.Decl().Kind() == symbols.Interface {
		private = token.TextNone
	}
	name := free(constantName(w.text(e.Span())), func(name string) bool {
		_, constant := k.Constant(name)
		_, enumCase := k.Case(name)
		return constant || enumCase
	})
	before := private + token.TextConst + phpedit.Space
	opens := w.opened(decl)
	inner := phpedit.Indentation(w.seen.Src, decl.Span().Start) + phpedit.Step
	text := token.TextNewline + inner + before + name + assigned + w.text(e.Span()) + statementEnds
	if rest := strings.TrimLeft(w.seen.Src[opens:], phpedit.Blanks); !strings.HasPrefix(rest, token.TextNewline) {
		text += token.TextNewline + inner
	} else if !strings.HasPrefix(strings.TrimLeft(rest, phpedit.Spaces), private+token.TextConst) {
		text += token.TextNewline
	}
	edits := ast.TextEdits{phpedit.Insertion(opens, text), {Span: e.Span(), Text: token.TextSelf + token.TextDoubleColon + name}}
	w.offer(Extract, titleConstant, placed(edits, 0, len(token.TextNewline+inner+before), len(name)), edits...)
}

// constantName makes a name of the words in a literal.
func constantName(literal string) string {
	if first := literal[0]; first != token.CharSingleQuote && first != token.CharDoubleQuote {
		return nameConstant
	}
	name := strings.Join(strings.FieldsFunc(literal, func(r rune) bool { return r > unicode.MaxASCII || !lexer.IsLabelChar(byte(r)) }), noWord)
	name = strings.Trim(strings.ToUpper(name), noWord)
	if len(name) > longestInName || !lexer.IsLabel(name) {
		return nameConstant
	}
	return name
}

// selectedStatements gives the statements that are selected as a whole, with the list that they are in.
func (w *work) selectedStatements() (chain []ast.Node, list ast.Nodes[ast.Stmt], from, to int, ok bool) {
	for i, n := range slices.Backward(w.chain) {
		list = statements(n)
		if list.Len() == 0 {
			continue
		}
		from, to = -1, -1
		for at, s := range list.All() {
			if s.Span().Start == w.at.Start {
				from = at
			}
			if s.Span().End == w.at.End {
				to = at
			}
		}
		if from >= 0 && to >= from {
			return w.chain[:i+1], list, from, to, true
		}
	}
	return nil, list, 0, 0, false
}

// leaves tells what of some code depends on the function that it is in.
type leaves struct {
	bound   bool
	returns []ast.Return
}

func (w *work) leavesOf(stmts []ast.Stmt) (l leaves) {
	for _, stmt := range stmts {
		l.walk(w, stmt.Node(), 0)
	}
	return l
}

// walk goes through code of which loops says how many loops around it are in the selection.
func (l *leaves) walk(w *work, n ast.Node, loops int) {
	switch n.Kind() {
	case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindConst,
		ast.KindGoto, ast.KindLabel, ast.KindYield, ast.KindYieldFrom, ast.KindStatic, ast.KindGlobal, ast.KindUnset, ast.KindInlineHTML, ast.KindMagicConst:
		l.bound = true
		return
	case ast.KindReturn:
		l.returns = append(l.returns, ast.Narrow[ast.Return](n))
	case ast.KindBreak:
		l.bound = l.bound || loops == 0 || !ast.Narrow[ast.Break](n).Levels().IsNil()
	case ast.KindContinue:
		l.bound = l.bound || loops == 0 || !ast.Narrow[ast.Continue](n).Levels().IsNil()
	case ast.KindFor, ast.KindForeach, ast.KindWhile, ast.KindDoWhile, ast.KindSwitch:
		loops++
	case ast.KindCall:
		l.bound = l.bound || readsArguments[token.ToLowerASCII(ast.FunctionName(w.seen.Src, ast.Narrow[ast.Call](n)))]
	case ast.KindAssign:
		l.bound = l.bound || ast.Narrow[ast.Assign](n).ByRef()
	case ast.KindClosure, ast.KindArrowFunction:
		if c, ok := ast.As[ast.Closure](n); ok {
			for _, use := range c.Uses().All() {
				l.bound = l.bound || use.ByRef()
			}
		}
		return
	}
	ast.Children(n, func(child ast.Node) { l.walk(w, child, loops) })
}

// ends tells whether control never gets behind a statement.
func ends(s ast.Node) bool {
	switch s.Kind() {
	case ast.KindReturn:
		return true
	case ast.KindExprStmt:
		kind := ast.Narrow[ast.ExprStmt](s).Expr().Kind()
		return kind == ast.KindThrow || kind == ast.KindExit
	case ast.KindBlock:
		stmts := ast.Narrow[ast.Block](s).Stmts()
		return stmts.Len() > 0 && ends(stmts.At(stmts.Len()-1).Node())
	case ast.KindIf:
		n := ast.Narrow[ast.If](s)
		all := !n.Else().IsNil() && ends(n.Then().Node()) && ends(n.Else().Node())
		for _, other := range n.ElseIfs().All() {
			all = all && ends(other.Body().Node())
		}
		return all
	case ast.KindTry:
		n := ast.Narrow[ast.Try](s)
		all := ends(n.Body().Node())
		for _, c := range n.Catches().All() {
			all = all && ends(c.Body().Node())
		}
		return all || !n.Finally().IsNil() && ends(n.Finally().Node())
	}
	return false
}

// flow is what goes into selected code and comes out of it.
type flow struct {
	in  []input
	out []string
}

type input struct {
	name string
	// read is the first place in the selection that has the variable.
	read ast.Node
}

// flowOf follows the variables of a function into the selected statements and out of them.
func (w *work) flowOf(f function, first ast.Stmt) (found flow, ok bool) {
	inside := func(id ast.NodeID) bool { return w.at.Covers(w.seen.Tree.Node(id).Span()) }
	reads, out := map[string]bool{}, map[string]bool{}
	outside := map[string]bool{}
	for r := range w.seen.VariableReads() {
		if r.Code != f.node.ID() && r.Code != f.body.ID() {
			continue
		}
		name := token.TextVariablePrefix + r.Name
		if r.Unnamed || r.Shared {
			return found, false
		}
		if inside(r.Node) {
			if len(r.By) == 0 {
				return found, false
			}
			reads[name] = reads[name] || slices.ContainsFunc(r.By, func(by ast.NodeID) bool { return !inside(by) })
			continue
		}
		outside[name] = true
		out[name] = out[name] || slices.ContainsFunc(r.By, inside)
	}
	entry, reached := w.seen.Variables(first.ID())
	if !reached {
		return found, false
	}
	sure, there := map[string]bool{}, map[string]bool{}
	for _, v := range entry {
		name := token.TextVariablePrefix + v.Name
		there[name], sure[name] = true, !v.Possibly
	}
	lent := map[string]bool{}
	for _, p := range ast.ParamsOf(f.node).All() {
		if p.ByRef() {
			lent[w.text(p.Var().Span())] = true
		}
	}
	own := map[string]bool{}
	ast.WalkOwnCode(f.body, func(n ast.Node) bool {
		if n.Kind() == ast.KindVariable {
			own[w.text(n.Span())] = true
		}
		return true
	})
	places := w.variables(f.node)
	for _, name := range slices.Sorted(maps.Keys(places)) {
		here := slices.DeleteFunc(slices.Clone(places[name]), func(n ast.Node) bool { return !w.at.Covers(n.Span()) })
		if len(here) == 0 || name == nameThis || analyzer.Superglobal(strings.TrimPrefix(name, token.TextVariablePrefix)) {
			continue
		}
		written := slices.ContainsFunc(here, w.writesTo)
		if written && lent[name] {
			return found, false
		}
		if reads[name] || there[name] && w.partly(here) {
			if !sure[name] {
				return found, false
			}
			found.in = append(found.in, input{name, here[0]})
		} else if !written && (there[name] || own[name]) {
			return found, false
		}
		if out[name] {
			found.out = append(found.out, name)
			if there[name] && !reads[name] && !w.partly(here) && !w.assigned(name) {
				return found, false
			}
		}
	}
	slices.SortFunc(found.in, func(x, y input) int { return int(x.read.Span().Start) - int(y.read.Span().Start) })
	return found, len(found.out) <= 1
}

// assigned tells whether a statement of the selection itself gives a variable another value.
func (w *work) assigned(name string) bool {
	_, list, from, to, _ := w.selectedStatements()
	for i := from; i <= to; i++ {
		if stmt, ok := ast.As[ast.ExprStmt](list.At(i)); ok {
			if a, ok := ast.As[ast.Assign](stmt.Expr()); ok && a.Op() == token.Equals && w.text(a.Target().Span()) == name {
				return true
			}
		}
	}
	return false
}

// writesTo tells whether a variable stands where it, or something in it, gets a value.
func (w *work) writesTo(v ast.Node) bool {
	chain := w.to(v)
	for i := len(chain) - 2; i >= 0; i-- {
		parent, child := chain[i], chain[i+1]
		switch parent.Kind() {
		case ast.KindArrayDimFetch:
			if ast.Narrow[ast.ArrayDimFetch](parent).Array().ID() == child.ID() {
				continue
			}
			return false
		case ast.KindArrayItem, ast.KindArray, ast.KindList:
			continue
		case ast.KindAssign:
			return ast.Narrow[ast.Assign](parent).Target().ID() == child.ID()
		case ast.KindPostfix, ast.KindCatch:
			return true
		case ast.KindUnary:
			op := ast.Narrow[ast.Unary](parent).Op()
			return op == token.Increment || op == token.Decrement
		case ast.KindForeach:
			return ast.Narrow[ast.Foreach](parent).Subject().ID() != child.ID()
		case ast.KindArg:
			call := chain[i-2]
			for at, arg := range ast.ArgsOf(call).Args().All() {
				if arg.ID() == parent.ID() {
					return w.lent(call, at, arg)
				}
			}
			return true
		}
		return false
	}
	return false
}

// partly tells whether one of the places of a variable changes only something in it.
func (w *work) partly(places []ast.Node) bool {
	return slices.ContainsFunc(places, func(v ast.Node) bool {
		chain := w.to(v)
		if len(chain) < 2 || !w.writesTo(v) {
			return false
		}
		switch parent := chain[len(chain)-2]; parent.Kind() {
		case ast.KindAssign:
			return ast.Narrow[ast.Assign](parent).Op() != token.Equals
		case ast.KindArrayItem, ast.KindForeach, ast.KindCatch:
			return false
		}
		return true
	})
}

// native writes a type in the file, which is mixed when PHP has no word for it.
func (w *work) native(of ...types.Type) string {
	text, ok := phpedit.Native(w.seen.Tree.Version, w.className, of...)
	switch {
	case ok:
		return text
	case w.seen.Tree.Version >= token.PHP80:
		return token.TextMixed
	}
	return token.TextNone
}

// told writes a type for a docblock where it says more than what PHP makes sure of. It is that
// of the kind of values, as those of the moment are no promise.
func told(arena *types.Arena, known, enforced types.Type) string {
	if known.IsNil() || types.HasTemplate(known) {
		return token.TextNone
	}
	known = usual(arena, known)
	if known.Kind() == types.KindMixed || !enforced.IsNil() && !contains(known) && types.Equal(known, usual(arena, enforced)) {
		return token.TextNone
	}
	return string(known.AppendSource(nil))
}

// contains tells whether a type has others in it, which PHP has no words for.
func contains(t types.Type) bool {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindIterable, types.KindCallable, types.KindShape:
			return true
		}
		if atom.Len() > 0 {
			return true
		}
	}
	return false
}

func usual(arena *types.Arena, t types.Type) types.Type {
	return arena.MapWider(arena.GeneralizeLessSpecific(t), func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindArray:
			return arena.Array(atom.Key(), usual(arena, atom.Value()), types.MaybeEmpty), true
		case types.KindList:
			return arena.List(usual(arena, atom.Value()), types.MaybeEmpty), true
		case types.KindMixed:
			return arena.Mixed(types.MixedAny), true
		}
		return types.Type{}, false
	})
}

func (w *work) extractMethod() {
	chain, list, from, to, ok := w.selectedStatements()
	if !ok || w.beforeTag(w.at.Start) != w.at.Start {
		return
	}
	f, ok := functionOf(chain)
	if !ok || f.node.Kind() == ast.KindClosure || w.opaque(f.node) || ast.ReturnsReference(f.node) {
		return
	}
	method, isMethod := ast.As[ast.Method](f.node)
	if !isMethod && (f.at == 0 || statements(chain[f.at-1]).Len() == 0 || chain[f.at-1].Kind() == ast.KindBlock) {
		return
	}
	stmts := make([]ast.Stmt, 0, to-from+1)
	for i := from; i <= to; i++ {
		stmts = append(stmts, list.At(i))
	}
	l := w.leavesOf(stmts)
	always := ends(stmts[len(stmts)-1].Node())
	if l.bound || len(l.returns) > 0 && !always {
		return
	}
	flows, ok := w.flowOf(f, stmts[0])
	if !ok || len(l.returns) > 0 && len(flows.out) > 0 {
		return
	}
	sig := w.signature(flows, l.returns, list, to)
	if sig == nil {
		return
	}
	outer := phpedit.Indentation(w.seen.Src, f.node.Span().Start)
	title, before, call := titleFunction, token.TextFunction+phpedit.Space, token.TextNone
	var taken func(string) bool
	if isMethod {
		k, _, found := w.class()
		if !found || k.Decl().Kind() == symbols.Trait || k.Decl().Kind() == symbols.Interface {
			return
		}
		below, _ := w.in.Below(k.Name())
		taken = func(name string) bool {
			_, has := k.Method(name)
			return has || slices.ContainsFunc(below, func(b codex.ClassLike) bool {
				sub, _ := w.in.Class(b.Name())
				_, has := sub.Method(name)
				return has
			})
		}
		title, call = titleMethod, nameThis+token.TextObjectOperator
		if hasModifier(method.Modifiers(), token.Static) {
			before, call = token.TextStatic+phpedit.Space+before, token.TextSelf+token.TextDoubleColon
		}
		before = token.TextPrivate + phpedit.Space + before
	} else {
		namespace := w.seen.Names.Namespace(w.at.Start)
		if namespace != token.TextNone {
			namespace += token.TextNamespaceSeparator
		}
		taken = func(name string) bool {
			_, has := w.in.Function(namespace + name)
			_, global := w.in.Function(name)
			_, imported := w.seen.Names.Imported(names.Function, name, w.at.Start)
			return has || global || imported
		}
	}
	name := free(nameExtracted, taken)
	call += name + parenthesized(strings.Join(sig.args, phpedit.And)) + statementEnds
	switch {
	case len(flows.out) > 0:
		call = flows.out[0] + assigned + call
	case sig.value:
		call = token.TextReturn + phpedit.Space + call
	case len(l.returns) > 0:
		call += token.TextNewline + phpedit.Indentation(w.seen.Src, w.at.Start) + token.TextReturn + statementEnds
	}
	body := w.dedented(w.at, outer+phpedit.Step)
	if len(flows.out) > 0 {
		body += token.TextNewline + token.TextNewline + outer + phpedit.Step + token.TextReturn + phpedit.Space + flows.out[0] + statementEnds
	}
	head := token.TextNewline + token.TextNewline + phpedit.Indented(sig.doc, outer) + outer + before
	text := head + name + parenthesized(strings.Join(sig.params, phpedit.And)) + sig.result + token.TextNewline + outer + leftBrace + token.TextNewline + outer + phpedit.Step + body + token.TextNewline + outer + rightBrace
	edits := ast.TextEdits{{Span: w.at, Text: call}, phpedit.Insertion(f.node.Span().End, text)}
	w.offer(Extract, title, placed(edits, 1, len(head), len(name)), edits...)
}

func hasModifier(modifiers ast.Nodes[ast.Modifier], kind token.Kind) bool {
	for _, m := range modifiers.All() {
		if m.Token() == kind {
			return true
		}
	}
	return false
}

// dedented gives a text of whole statements for another indentation. It stays as it is when a
// text over several lines is in it, whose white space counts.
func (w *work) dedented(at ast.Span, indent string) string {
	text := w.text(at)
	was := phpedit.Indentation(w.seen.Src, at.Start)
	if was == indent {
		return text
	}
	for _, t := range lexer.Lex(w.seen.Src, w.seen.Tree.Version) {
		if t.Start >= at.Start && t.Start < at.End && (t.Kind == token.ConstantString || t.Kind == token.EncapsedAndWhitespace || t.Kind == token.StartHeredoc) && strings.Contains(t.Text(w.seen.Src), token.TextNewline) {
			return text
		}
	}
	return strings.ReplaceAll(text, token.TextNewline+was, token.TextNewline+indent)
}

type signature struct {
	doc          string
	params, args []string
	result       string
	value        bool
}

// signature writes what the code takes and gives, or is nil when a type of that is not known.
func (w *work) signature(flows flow, returns []ast.Return, list ast.Nodes[ast.Stmt], to int) *signature {
	sig := &signature{}
	arena := types.NewArena()
	var lines []string
	for _, in := range flows.in {
		enforced := w.seen.NativeTypeOf(in.read.ID())
		native := w.native(enforced)
		switch strings.TrimPrefix(native, phpedit.Nullable) {
		case token.TextNever, token.TextVoid:
			return nil
		case token.TextStatic:
			native = strings.Replace(native, token.TextStatic, token.TextSelf, 1)
		}
		if doc := told(arena, w.seen.TypeOf(in.read.ID()), enforced); doc != token.TextNone {
			lines = append(lines, phpdocParam+doc+phpedit.Space+in.name)
		}
		sig.args = append(sig.args, in.name)
		if native != token.TextNone {
			native += phpedit.Space
		}
		sig.params = append(sig.params, native+in.name)
	}
	var known, enforced []types.Type
	switch {
	case len(flows.out) > 0:
		sig.value = true
		out := flows.out[0]
		if to+1 >= list.Len() {
			return nil
		}
		after, reached := w.seen.Variables(list.At(to + 1).ID())
		at := slices.IndexFunc(after, func(v analyzer.Variable) bool { return token.TextVariablePrefix+v.Name == out })
		if !reached || at < 0 || after[at].Possibly || types.IsEmptyShape(after[at].Type) {
			return nil
		}
		known = append(known, after[at].Type)
		enforced = w.enforcedAt(out)
	default:
		for _, r := range returns {
			if r.Value().IsNil() {
				continue
			}
			sig.value = true
			known = append(known, w.seen.TypeOf(r.Value().ID()))
			enforced = append(enforced, w.seen.NativeTypeOf(r.Value().ID()))
		}
		if sig.value && slices.ContainsFunc(returns, func(r ast.Return) bool { return r.Value().IsNil() }) {
			return nil
		}
	}
	native := token.TextVoid
	if len(returns) == 0 && ends(list.At(to).Node()) && w.seen.Tree.Version >= token.PHP81 {
		native = token.TextNever
	}
	if sig.value {
		var sure types.Type
		if len(enforced) > 0 && !slices.ContainsFunc(enforced, types.Type.IsNil) {
			sure = arena.Union(enforced...)
		}
		if native = w.native(enforced...); native == token.TextVoid || native == token.TextNever {
			return nil
		}
		if !slices.ContainsFunc(known, types.Type.IsNil) {
			if doc := told(arena, arena.Union(known...), sure); doc != token.TextNone {
				lines = append(lines, phpdocReturn+doc)
			}
		}
	}
	if native != token.TextNone {
		sig.result = typed + native
	}
	if len(lines) > 0 {
		sig.doc = docOpens
		for _, line := range lines {
			sig.doc += docLine + line + token.TextNewline
		}
		sig.doc += docCloses
	}
	return sig
}

const (
	phpdocParam  = "@param "
	phpdocReturn = "@return "
)

// enforcedAt gives the types that PHP makes sure of for a variable that the selection only assigns
// to, and none for another.
func (w *work) enforcedAt(name string) (of []types.Type) {
	for _, n := range slices.Backward(w.chain) {
		if statements(n).Len() == 0 {
			continue
		}
		for _, v := range w.variables(n)[name] {
			if !w.at.Covers(v.Span()) || !w.writesTo(v) {
				continue
			}
			chain := w.to(v)
			assign, ok := ast.As[ast.Assign](chain[len(chain)-2])
			if !ok {
				return nil
			}
			of = append(of, w.seen.NativeTypeOf(assign.ID()))
		}
		return of
	}
	return nil
}

func (w *work) extractInterface() {
	k, decl, ok := w.class()
	if !ok || !k.Decl().NameSpan().Covers(w.at) || k.Decl().Kind() != symbols.Class && k.Decl().Kind() != symbols.Enum {
		return
	}
	short := lexer.LastSegment(k.Name())
	if filepath.Base(w.path) != short+phpExtension {
		return
	}
	namespace := w.seen.Names.Namespace(decl.Span().Start)
	prefix := token.TextNone
	if namespace != token.TextNone {
		prefix = namespace + token.TextNamespaceSeparator
	}
	name := free(short+suffix, func(name string) bool {
		_, taken := w.in.Class(prefix + name)
		return taken
	})
	var methods strings.Builder
	class, _ := ast.As[ast.ClassDecl](decl)
	enum, _ := ast.As[ast.EnumDecl](decl)
	members := class.Members()
	if class.IsNil() {
		members = enum.Members()
	}
	for _, m := range members.All() {
		method, is := ast.As[ast.Method](m)
		if !is || hasModifier(method.Modifiers(), token.Private) || hasModifier(method.Modifiers(), token.Protected) || strings.HasPrefix(w.text(method.Name().Span()), token.TextMagicPrefix) {
			continue
		}
		head := w.headOf(method)
		if head == token.TextNone {
			return
		}
		if methods.Len() > 0 {
			methods.WriteString(token.TextNewline)
		}
		methods.WriteString(head)
	}
	if methods.Len() == 0 {
		return
	}
	var file strings.Builder
	file.WriteString(token.TextOpenTag + token.TextNewline + token.TextNewline)
	if w.seen.Scan.StrictTypes() {
		file.WriteString(strictTypes)
	}
	if namespace != token.TextNone {
		file.WriteString(token.TextNamespace + phpedit.Space + namespace + statementEnds + token.TextNewline + token.TextNewline)
	}
	if uses := w.usesFor(methods.String()); uses != token.TextNone {
		file.WriteString(uses + token.TextNewline)
	}
	file.WriteString(token.TextInterface + phpedit.Space + name + opensBody + methods.String() + closesBody)
	at, text := w.implementing(decl, name)
	edits := ast.TextEdits{phpedit.Insertion(at, text)}
	w.found = append(w.found, Refactoring{
		Kind: Extract, Title: titleInterface, Edits: map[string]ast.TextEdits{w.path: edits},
		Files: map[string]string{filepath.Join(filepath.Dir(w.path), name+phpExtension): file.String()},
		Name:  placed(edits, 0, len(text)-len(name), len(name)),
	})
}

const strictTypes = "declare(strict_types=1);\n\n"

// implementing gives where a class names one more interface, and how.
func (w *work) implementing(decl ast.Node, name string) (uint32, string) {
	var last ast.Span
	var implements ast.Nodes[ast.Name]
	if c, ok := ast.As[ast.ClassDecl](decl); ok {
		implements, last = c.Implements(), c.Name().Span()
		if !c.Extends().IsNil() {
			last = c.Extends().Span()
		}
	} else {
		e := ast.Narrow[ast.EnumDecl](decl)
		implements, last = e.Implements(), e.Name().Span()
		if !e.BackingType().IsNil() {
			last = e.BackingType().Span()
		}
	}
	if n := implements.Len(); n > 0 {
		return implements.At(n - 1).Span().End, phpedit.And + name
	}
	return last.End, phpedit.Space + token.TextImplements + phpedit.Space + name
}

// headOf writes a method as an interface has it, or nothing when that would mean something else there.
func (w *work) headOf(m ast.Method) string {
	end := m.Body().Span().Start
	if m.Body().IsNil() {
		end = m.Span().End
	}
	start := m.Span().Start
	if n := m.Attrs().Len(); n > 0 {
		start = phpedit.After(w.seen.Src, m.Attrs().At(n-1).Span(), phpedit.Spaces).End
	}
	for _, p := range m.Params().All() {
		if p.Attrs().Len() > 0 {
			return token.TextNone
		}
	}
	head := strings.TrimRight(w.text(ast.Span{Start: start, End: end}), phpedit.Spaces+statementEnds)
	relative := false
	ast.Walk(m.Node(), func(n ast.Node) bool {
		if n.Span().Start >= end {
			return false
		}
		if n.Kind() == ast.KindName {
			word := w.text(n.Span())
			relative = relative || strings.EqualFold(word, token.TextSelf) || strings.EqualFold(word, token.TextParent)
		}
		return true
	})
	if relative {
		return token.TextNone
	}
	for _, m := range m.Modifiers().All() {
		if m.Token() == token.Final || m.Token() == token.Abstract {
			head = strings.Replace(head, w.text(phpedit.After(w.seen.Src, m.Span(), phpedit.Blanks)), token.TextNone, 1)
		}
	}
	doc := token.TextNone
	if m.Doc() != (ast.Span{}) {
		text := w.text(m.Doc())
		if strings.Contains(text, token.TextSelf) || strings.Contains(text, token.TextParent) {
			return token.TextNone
		}
		doc = phpedit.Step + text + token.TextNewline
	}
	return doc + phpedit.Step + head + statementEnds + token.TextNewline
}

// usesFor gives the use statements of the file whose names a text has.
func (w *work) usesFor(text string) string {
	var out strings.Builder
	words := map[string]bool{}
	for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return r <= unicode.MaxASCII && !lexer.IsLabelChar(byte(r)) }) {
		words[strings.ToLower(word)] = true
	}
	for _, n := range w.chain {
		for _, stmt := range statements(n).All() {
			use, ok := ast.As[ast.Use](stmt)
			if !ok {
				continue
			}
			for _, item := range use.Items().All() {
				alias := lexer.LastSegment(w.text(item.Name().Span()))
				if !item.Alias().IsNil() {
					alias = w.text(item.Alias().Span())
				}
				if words[strings.ToLower(alias)] {
					out.WriteString(w.text(use.Span()) + token.TextNewline)
					break
				}
			}
		}
	}
	return out.String()
}
