// Package refactor changes how code is written and not what it does. It offers a change only
// where the code shows that it does the same after it. Two things may still differ: when an
// object is let go of, and what code finds that looks at the source or at the stack.
//
// Rewrites of docblock types to native ones are the exception: PHP then checks what the
// docblock only said.
package refactor

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Kind groups what is offered, as editors do.
type Kind uint8

const (
	Extract Kind = iota
	Inline
	MoveCode
	Rewrite
	kinds
)

const (
	textExtract = "extract"
	textInline  = "inline"
	textMove    = "move"
	textRewrite = "rewrite"

	statementEnds = ";"
	assigned      = " = "
	noWord        = "_"
	leftBrace     = "{"
	rightBrace    = "}"
)

var kindTexts = [kinds]string{Extract: textExtract, Inline: textInline, MoveCode: textMove, Rewrite: textRewrite}

func (k Kind) String() string { return kindTexts[k] }

// Refactoring is one change that is offered, by a rule and of the code in Span. Edits are by the
// path of the file and Files are the new ones with their source. Name is where the first file of
// the edits has the name that was made up, once they are made, without a $: for somebody to give it
// a better one. It is empty when there is none.
type Refactoring struct {
	Kind  Kind
	Rule  Rule
	Title string
	Span  ast.Span
	Edits map[string]ast.TextEdits
	Files map[string]string
	Name  ast.Span
}

// work is a question about one place of a file.
type work struct {
	s    *session.Session
	in   session.Declarations
	path string
	seen session.Inspection
	at   ast.Span
	// rule is the one that is looked for, of a kind, and chain are the nodes that the place lies in from the
	// program down.
	rule  Rule
	kind  Kind
	chain []ast.Node
	found []Refactoring
	once
}

// once is what several places of a file ask for, found when the first one does.
type once struct {
	tokens []lexer.Token
	reads  []analyzer.VariableRead
	// code is the function that names and unnamed are of: the places of its variables, and
	// whether it may use them without their names.
	code    ast.NodeID
	names   map[string][]ast.Node
	unnamed bool
}

// At gives what can be done with a place in a file, as the session found it there with Inspect or
// InspectUses: the text that is selected, or an empty span for a cursor. In a template that is
// nothing.
func At(s *session.Session, path string, seen session.Inspection, span ast.Span) []Refactoring {
	if !readable(seen) || span.End > uint32(len(seen.Src)) {
		return nil
	}
	w := &work{s: s, path: path, seen: seen, at: trimmed(seen.Src, span)}
	chain := w.chainOf(w.at)
	s.Read(func(in session.Declarations) {
		w.in = in
		for r := range rules {
			is := &ruleTable[r]
			w.rule, w.kind, w.chain = r, is.kind, chain
			if is.selects == (w.at.Start < w.at.End) {
				is.start(w)
			}
		}
	})
	return w.found
}

func readable(seen session.Inspection) bool { return seen.Tree.Template == nil && seen.Tree.Clean() }

// In gives all that some rules find in a part of a file, in the order of the code. Rules for what
// somebody selects find nothing: they are for At. Of what overlaps Apart makes a choice, and what
// one refactoring uncovers is for another call.
func In(s *session.Session, path string, seen session.Inspection, within ast.Span, of RuleSet) []Refactoring {
	if !readable(seen) {
		return nil
	}
	l := looking{s: s, path: path, seen: seen, within: within}
	asked := false
	for r := range rules {
		if of.Has(r) && !ruleTable[r].selects {
			asked = true
			for _, kind := range ruleTable[r].kinds {
				l.by[kind] = append(l.by[kind], r)
			}
		}
	}
	if !asked {
		return nil
	}
	l.each = l.visit
	s.Read(func(in session.Declarations) {
		l.in = in
		l.visit(seen.Tree.Program().Node())
	})
	return l.found
}

// looking goes through a part of a file with the rules for each kind of node.
type looking struct {
	work
	within ast.Span
	by     [ast.NumKinds][]Rule
	each   func(ast.Node)
}

func (l *looking) visit(n ast.Node) {
	at := n.Span()
	if at.End < l.within.Start || at.Start > l.within.End {
		return
	}
	l.chain = append(l.chain, n)
	for _, r := range l.by[n.Kind()] {
		l.rule, l.kind, l.at = r, ruleTable[r].kind, ast.Span{Start: at.Start, End: at.Start}
		before := len(l.found)
		ruleTable[r].find(&l.work, n)
		if len(l.found) > before && !l.within.Covers(l.found[before].Span) {
			l.found = l.found[:before]
		}
	}
	ast.Children(n, l.each)
	l.chain = l.chain[:len(l.chain)-1]
}

// Apart gives those of some refactorings of a file that can be made together, the first ones
// where two are about the same code.
func Apart(found []Refactoring) []Refactoring {
	var code phpedit.Taken
	changed := map[string]*phpedit.Taken{}
	return slices.DeleteFunc(slices.Clone(found), func(f Refactoring) bool {
		if code.Overlaps(f.Span) {
			return true
		}
		for path, edits := range f.Edits {
			if changed[path] != nil && changed[path].Meets(edits) {
				return true
			}
		}
		code.Add(f.Span)
		for path, edits := range f.Edits {
			if changed[path] == nil {
				changed[path] = &phpedit.Taken{}
			}
			changed[path].Edits(edits)
		}
		return false
	})
}

func trimmed(src string, span ast.Span) ast.Span {
	text := span.Text(src)
	span.Start += uint32(len(text) - len(strings.TrimLeft(text, phpedit.Spaces)))
	span.End = max(span.Start, span.End-uint32(len(text)-len(strings.TrimRight(text, phpedit.Spaces))))
	return span
}

func (w *work) chainOf(at ast.Span) (chain []ast.Node) {
	ast.Covering(w.seen.Tree, at, func(n ast.Node) bool {
		chain = append(chain, n)
		return true
	})
	return chain
}

// to gives the nodes from the program down to one.
func (w *work) to(n ast.Node) []ast.Node {
	chain := w.chainOf(n.Span())
	at := slices.IndexFunc(chain, func(c ast.Node) bool { return c.ID() == n.ID() })
	return chain[:at+1]
}

func (w *work) text(at ast.Span) string { return at.Text(w.seen.Src) }

func (w *work) offer(title string, of, name ast.Span, edits ...ast.TextEdit) {
	w.found = append(w.found, w.made(title, of, name, map[string]ast.TextEdits{w.path: edits}))
}

func (w *work) made(title string, of, name ast.Span, edits map[string]ast.TextEdits) Refactoring {
	return Refactoring{Kind: w.kind, Rule: w.rule, Title: title, Span: of, Edits: edits, Name: name}
}

// placed gives where a part of the text of an edit is once all edits of a file are made.
func placed(edits ast.TextEdits, edit int, from, length int) ast.Span {
	start := int(edits[edit].Span.Start) + from
	for i, e := range edits {
		if i != edit && (e.Span.Start < edits[edit].Span.Start || e.Span.Start == edits[edit].Span.Start && i < edit) {
			start += len(e.Text) - int(e.Span.End-e.Span.Start)
		}
	}
	return ast.Span{Start: uint32(start), End: uint32(start + length)}
}

// function is code with variables of its own.
type function struct {
	node ast.Node
	body ast.Node
	at   int
}

// functionOf gives the function, method or closure that a chain ends in.
func functionOf(chain []ast.Node) (f function, ok bool) {
	for i, node := range slices.Backward(chain) {
		f = function{node: node, at: i}
		switch f.node.Kind() {
		case ast.KindFunctionDecl:
			f.body = ast.Narrow[ast.FunctionDecl](f.node).Body().Node()
		case ast.KindMethod:
			f.body = ast.Narrow[ast.Method](f.node).Body().Node()
		case ast.KindClosure:
			f.body = ast.Narrow[ast.Closure](f.node).Body().Node()
		case ast.KindArrowFunction, ast.KindPropertyHook, ast.KindClassDecl, ast.KindEnumDecl, ast.KindTraitDecl, ast.KindInterfaceDecl:
			return f, false
		default:
			continue
		}
		return f, !f.body.IsNil()
	}
	return f, false
}

// statements gives those of a node that is a list of them.
func statements(n ast.Node) ast.Nodes[ast.Stmt] {
	switch n.Kind() {
	case ast.KindProgram:
		return ast.Narrow[ast.Program](n).Stmts()
	case ast.KindNamespace:
		return ast.Narrow[ast.Namespace](n).Stmts()
	case ast.KindBlock:
		return ast.Narrow[ast.Block](n).Stmts()
	case ast.KindCase:
		return ast.Narrow[ast.Case](n).Stmts()
	}
	return ast.Nodes[ast.Stmt]{}
}

func isLiteral(e ast.Expr) bool { return e.Kind() == ast.KindLiteral }

const nameThis = token.TextVariablePrefix + token.TextThis

const (
	callExtract  = "extract"
	callCompact  = "compact"
	callDefined  = "get_defined_vars"
	callParse    = "parse_str"
	callArgs     = "func_get_args"
	callArg      = "func_get_arg"
	callNumArgs  = "func_num_args"
	errorControl = "@"
)

var (
	namesVariables = map[string]bool{callExtract: true, callCompact: true, callDefined: true, callParse: true}
	readsArguments = map[string]bool{callArgs: true, callArg: true, callNumArgs: true}
)

// opaque tells whether code may use its variables without naming them.
func (w *work) opaque(code ast.Node) (found bool) {
	ast.Walk(code, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariableVariable, ast.KindInclude, ast.KindEval:
			found = true
		case ast.KindCall:
			found = found || namesVariables[token.ToLowerASCII(ast.FunctionName(w.seen.Src, ast.Narrow[ast.Call](n)))]
		}
		return !found
	})
	return found
}

// variables gives the places of the variables in some code by their name with the $.
func (w *work) variables(code ast.Node) map[string][]ast.Node {
	found := map[string][]ast.Node{}
	ast.Walk(code, func(n ast.Node) bool {
		if n.Kind() == ast.KindVariable {
			name := w.text(n.Span())
			found[name] = append(found[name], n)
		}
		return true
	})
	return found
}

// inside gives the variables of a function by their name with the $, and whether it may use them
// without.
func (w *work) inside(f ast.Node) (places map[string][]ast.Node, unnamed bool) {
	if w.code != f.ID() {
		w.code, w.names, w.unnamed = f.ID(), w.variables(f), w.opaque(f)
	}
	return w.names, w.unnamed
}

// readsAt gives what a place reads, once for each code that may have set it.
func (w *work) readsAt(n ast.NodeID) []analyzer.VariableRead {
	if w.reads == nil {
		w.reads = slices.SortedStableFunc(w.seen.VariableReads(), func(x, y analyzer.VariableRead) int { return cmp.Compare(x.Node, y.Node) })
	}
	at, _ := slices.BinarySearchFunc(w.reads, n, func(r analyzer.VariableRead, n ast.NodeID) int { return cmp.Compare(r.Node, n) })
	end := at
	for end < len(w.reads) && w.reads[end].Node == n {
		end++
	}
	return w.reads[at:end]
}

// tokensIn gives the tokens of a place.
func (w *work) tokensIn(at ast.Span) []lexer.Token {
	if w.tokens == nil {
		w.tokens = lexer.Lex(w.seen.Src, w.seen.Tree.Version)
	}
	starts := func(t lexer.Token, at uint32) int { return cmp.Compare(t.Start, at) }
	from, _ := slices.BinarySearchFunc(w.tokens, at.Start, starts)
	to, _ := slices.BinarySearchFunc(w.tokens, at.End, starts)
	return w.tokens[from:to]
}

// free gives a name that is not taken, with a number if it has to.
func free(name string, taken func(string) bool) string {
	for i := 1; ; i++ {
		try := name
		if i > 1 {
			try += strconv.Itoa(i)
		}
		if !taken(try) {
			return try
		}
	}
}

// parameter gives that which takes an argument of a call, and false where it is not known.
func (w *work) parameter(call ast.Node, i int, named string) (param codex.Param, none, known bool) {
	calls := 0
	for _, use := range w.seen.Uses(call.ID()) {
		if use.Kind != analyzer.UseCall {
			continue
		}
		declared, ok := use.Declared(w.in)
		if !use.Known() || !ok || calls > 0 {
			return param, false, false
		}
		calls++
		at, last := 0, codex.Param{}
		none = true
		for p := range declared.Member.Params() {
			if named == p.Name() || named == token.TextNone && (at == i || at < i && p.Flags()&symbols.Variadic != 0) {
				last, none = p, false
			}
			at++
		}
		param = last
	}
	return param, none, calls == 1
}

// lent tells whether a call may take an argument by reference.
func (w *work) lent(call ast.Node, i int, arg ast.Arg) bool {
	named := token.TextNone
	if n := arg.Name(); !n.IsNil() {
		named = w.text(n.Span())
	}
	param, none, known := w.parameter(call, i, named)
	return !known || !none && param.Flags()&symbols.ByRef != 0
}

// writes tells whether an expression may change a variable of the code around it.
func (w *work) writes(e ast.Node) (found bool) {
	ast.Walk(e, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindAssign, ast.KindPostfix, ast.KindInclude, ast.KindEval, ast.KindClosure, ast.KindYield, ast.KindYieldFrom:
			found = true
		case ast.KindUnary:
			op := ast.Narrow[ast.Unary](n).Op()
			found = found || op == token.Increment || op == token.Decrement
		case ast.KindArrayItem:
			found = found || ast.Narrow[ast.ArrayItem](n).ByRef()
		}
		for i, arg := range ast.ArgsOf(n).Args().All() {
			found = found || refers(arg.Value()) && w.lent(n, i, arg)
		}
		return !found
	})
	return found
}

// refers tells of the expressions that a reference can be made of.
func refers(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindVariable, ast.KindVariableVariable, ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindArrayDimFetch:
		return true
	}
	return false
}

// inert tells of an expression that does nothing and is the same after another was evaluated.
func inert(e ast.Expr, writes bool) bool {
	switch e.Kind() {
	case ast.KindLiteral, ast.KindMagicConst, ast.KindIdentifierExpr:
		return true
	case ast.KindVariable:
		return !writes
	}
	return e.IsNil()
}

// first tells whether an expression is the first thing that a statement does, and does it always
// and once. The chain is from the statement to the expression.
func (w *work) first(chain []ast.Node) bool {
	last := chain[len(chain)-1]
	writes := w.writes(last)
	still := func(before ...ast.Expr) bool {
		return !slices.ContainsFunc(before, func(e ast.Expr) bool { return !inert(e, writes) })
	}
	for i := range len(chain) - 1 {
		if !w.starts(chain[max(i-1, 0)], chain[i], chain[i+1].ID(), still) {
			return false
		}
	}
	return true
}

var decides = map[token.Kind]bool{token.BooleanAnd: true, token.BooleanOr: true, token.And: true, token.Or: true}

// starts tells whether a node begins with the next one in it.
func (w *work) starts(parent, n ast.Node, next ast.NodeID, still func(...ast.Expr) bool) bool {
	is := func(e ast.Expr) bool { return !e.IsNil() && e.ID() == next }
	switch n.Kind() {
	case ast.KindExprStmt, ast.KindReturn, ast.KindPrint, ast.KindThrow, ast.KindCast, ast.KindClone:
		return true
	case ast.KindEcho:
		return is(ast.Narrow[ast.Echo](n).Exprs().At(0))
	case ast.KindIf:
		return is(ast.Narrow[ast.If](n).Cond())
	case ast.KindSwitch:
		return is(ast.Narrow[ast.Switch](n).Subject())
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](n)
		return is(f.Subject()) && !f.ByRef()
	case ast.KindAssign:
		a := ast.Narrow[ast.Assign](n)
		return is(a.Value()) && !a.ByRef() && a.Target().Kind() == ast.KindVariable && a.Op() != token.CoalesceEqual
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](n)
		if b.Op() == token.Coalesce || b.Op() == token.Pipe {
			return false
		}
		return is(b.Left()) || !decides[b.Op()] && still(b.Left())
	case ast.KindUnary:
		op := ast.Narrow[ast.Unary](n).Op()
		return op == token.Plus || op == token.Minus || op == token.Bang || op == token.Tilde
	case ast.KindTernary:
		return is(ast.Narrow[ast.Ternary](n).Cond())
	case ast.KindMatch:
		return is(ast.Narrow[ast.Match](n).Subject())
	case ast.KindInstanceOf:
		return is(ast.Narrow[ast.InstanceOf](n).Operand())
	case ast.KindPropertyFetch:
		return is(ast.Narrow[ast.PropertyFetch](n).Object())
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](n)
		return is(d.Array()) || still(d.Array())
	case ast.KindArray, ast.KindArg:
		return true
	case ast.KindArrayItem:
		item := ast.Narrow[ast.ArrayItem](n)
		if item.ByRef() || !is(item.Key()) && !still(item.Key()) {
			return false
		}
		return beforeAll(ast.Narrow[ast.Array](parent).Items(), n, func(i ast.ArrayItem) bool { return !i.ByRef() && !i.Unpack() && still(i.Key(), i.Value()) })
	case ast.KindCall:
		callee := ast.Narrow[ast.Call](n).Callee()
		return callee.Kind() == ast.KindConstFetch && !is(callee)
	case ast.KindNew:
		made := ast.Narrow[ast.New](n)
		return made.Anonymous().IsNil() && made.Class().Kind() == ast.KindConstFetch && !is(made.Class())
	case ast.KindMethodCall:
		c := ast.Narrow[ast.MethodCall](n)
		return is(c.Object()) || !c.Nullsafe() && still(c.Object(), c.Name())
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](n)
		return c.Class().Kind() == ast.KindConstFetch && !is(c.Class()) && c.Name().Kind() == ast.KindIdentifierExpr
	case ast.KindArgList:
		at := -1
		args := ast.Narrow[ast.ArgList](n).Args()
		for i, arg := range args.All() {
			if arg.ID() == next {
				at = i
			}
		}
		if at < 0 || w.lent(parent, at, args.At(at)) {
			return false
		}
		return beforeAll(args, args.At(at).Node(), func(a ast.Arg) bool { return !a.Unpack() && !a.Placeholder() && still(a.Value()) })
	}
	return false
}

func beforeAll[T ast.View[T]](nodes ast.Nodes[T], n ast.Node, holds func(T) bool) bool {
	for _, other := range nodes.All() {
		if other.ID() == n.ID() {
			return true
		}
		if !holds(other) {
			return false
		}
	}
	return false
}

// delimited tells whether an expression stands where any other can without parentheses.
func delimited(parent ast.Node, e ast.Expr) bool {
	if e.Parenthesized() {
		return true
	}
	switch parent.Kind() {
	case ast.KindArg, ast.KindEcho, ast.KindReturn, ast.KindExprStmt, ast.KindArrayItem, ast.KindIf, ast.KindSwitch, ast.KindMatch, ast.KindMatchArm, ast.KindForeach, ast.KindWhile:
		return true
	case ast.KindAssign:
		return ast.Narrow[ast.Assign](parent).Value().ID() == e.ID()
	case ast.KindArrayDimFetch:
		return ast.Narrow[ast.ArrayDimFetch](parent).Dim().ID() == e.ID()
	}
	return false
}

// loose tells of an operation that binds less than an assignment, as $a xor $b does.
func loose(e ast.Expr) bool {
	of, ok := ast.As[ast.Binary](e)
	if !ok || e.Parenthesized() {
		return false
	}
	switch of.Op() {
	case token.And, token.Or, token.Xor:
		return true
	}
	return false
}

func parenthesized(text string) string { return token.TextLeftParen + text + token.TextRightParen }

// commented tells whether there is a comment in a place.
func (w *work) commented(at ast.Span) bool {
	return strings.Contains(strings.Trim(w.text(at), phpedit.Spaces), commentStart) || strings.Contains(w.text(at), hashComment)
}

const (
	commentStart = "/"
	hashComment  = "#"
)

// destroyed tells whether objects of a type do something when they are let go of.
func (w *work) destroyed(e ast.Expr) (found bool) {
	t := w.seen.TypeOf(e.ID())
	if t.IsNil() {
		return false
	}
	for atom := range t.Atoms() {
		if class := atom.Class(); class != token.TextNone {
			if k, ok := w.in.Class(class); ok {
				_, has := k.Method(token.TextDestructor)
				found = found || has
			}
		}
	}
	return found
}

// className writes that of a class where the refactoring is, and in full if it is not imported.
func (w *work) className(name string) string {
	return fixes.NewImporter(w.seen, w.at.Start).Reads(w.in, names.Class, name)
}
