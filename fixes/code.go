package fixes

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	titleRemove   = "Remove %s"
	titleWrite    = "Write %s"
	whitespace    = "the white space around the code"
	blanks        = " \t"
	spaces        = " \t\r\n"
	signs         = "+-"
	space         = " "
	nullable      = "?"
	listSeparator = ","
	overrideMark  = "#[\\Override]"
)

func removal(at ast.Span) ast.TextEdit { return ast.TextEdit{Span: at} }

// withSpace widens a place by the white space of a set after it.
func (f *fixer) withSpace(at ast.Span, set string) ast.Span {
	rest := f.seen.Src[at.End:]
	at.End += uint32(len(rest) - len(strings.TrimLeft(rest, set)))
	return at
}

// withLine widens a place to the whole of its lines where they hold nothing else.
func (f *fixer) withLine(at ast.Span) ast.Span {
	before := strings.TrimRight(f.seen.Src[:at.Start], blanks)
	after := strings.TrimLeft(f.seen.Src[at.End:], blanks)
	after, ends := strings.CutPrefix(strings.TrimPrefix(after, string(rune(token.CharCarriageReturn))), token.TextNewline)
	if !ends || !strings.HasSuffix(before, token.TextNewline) {
		return f.withSpace(at, blanks)
	}
	return ast.Span{Start: uint32(len(before)), End: uint32(len(f.seen.Src) - len(after))}
}

// indented gives the white space that the line of an offset starts with.
func (f *fixer) indented(at uint32) string {
	line := f.seen.Src[:at]
	line = line[strings.LastIndex(line, token.TextNewline)+1:]
	return line[:len(line)-len(strings.TrimLeft(line, blanks))]
}

func (f *fixer) whitespace() { f.offer(fmt.Sprintf(titleRemove, whitespace), removal(f.issue.Span)) }

func (f *fixer) label() {
	f.offer(fmt.Sprintf(titleRemove, f.text(f.issue.Span)), removal(f.withLine(f.issue.Span)))
}

func (f *fixer) staticClosure() {
	if at := (ast.Span{Start: f.issue.Span.Start, End: f.issue.Span.Start + uint32(len(token.TextStatic))}); at.End <= f.issue.Span.End && strings.EqualFold(f.text(at), token.TextStatic) {
		f.offer(fmt.Sprintf(titleRemove, token.TextStatic), removal(f.withSpace(at, spaces)))
	}
}

func (f *fixer) finalMethod() {
	method, _ := around(f, f.issue.Span, func(ast.Method) bool { return true })
	for _, m := range method.Modifiers().All() {
		if m.Token() == token.Final {
			f.offer(fmt.Sprintf(titleRemove, token.TextFinal), removal(f.withSpace(m.Span(), spaces)))
		}
	}
}

func (f *fixer) nullableParameter() {
	p, ok := around(f, f.issue.Span, func(p ast.Param) bool { return p.Span() == f.issue.Span })
	if !ok {
		return
	}
	at := p.Type().Span()
	written := nullable + f.text(at)
	switch p.Type().Kind() {
	case ast.KindUnionType:
		written = f.text(at) + phpdoc.TextUnion + token.TextNull
	case ast.KindIntersectionType:
		written = token.TextLeftParen + f.text(at) + token.TextRightParen + phpdoc.TextUnion + token.TextNull
	}
	edits := ast.TextEdits{{Span: at, Text: written}}
	if f.precedesRequired(p) {
		edits = append(edits, removal(ast.Span{Start: p.Var().Span().End, End: p.Default().Span().End}))
	}
	f.offer(fmt.Sprintf(titleWrite, written), edits...)
}

// precedesRequired tells whether every call has to pass a parameter for the sake of a later one.
func (f *fixer) precedesRequired(p ast.Param) (required bool) {
	ast.Covering(f.seen.Tree, p.Span(), func(n ast.Node) bool {
		if params := ast.ParamsOf(n); params.Len() > 0 {
			required = false
			for _, other := range params.All() {
				required = required || other.Span().Start > p.Span().Start && other.Default().IsNil() && !other.Variadic()
			}
		}
		return true
	})
	return required
}

func (f *fixer) nullsafe() {
	if _, writes := around(f, f.issue.Span, func(n ast.Assign) bool { return n.Target().Span().Covers(f.issue.Span) }); writes {
		return
	}
	access := func(object, name ast.Expr) {
		at := ast.Span{Start: object.OuterSpan().End, End: name.Span().Start}
		if between := f.text(at); strings.TrimSpace(between) == token.TextNullsafeObjectOperator {
			at.Start += uint32(strings.Index(between, token.TextNullsafeObjectOperator))
			at.End = at.Start + uint32(len(token.TextNullsafeObjectOperator))
			f.offer(fmt.Sprintf(titleWrite, token.TextObjectOperator), ast.TextEdit{Span: at, Text: token.TextObjectOperator})
		}
	}
	if fetch, ok := around(f, f.issue.Span, func(n ast.PropertyFetch) bool { return n.Span() == f.issue.Span }); ok {
		access(fetch.Object(), fetch.Name())
	}
	if call, ok := around(f, f.issue.Span, func(n ast.MethodCall) bool { return n.Span() == f.issue.Span }); ok {
		access(call.Object(), call.Name())
	}
}

// unwrap leaves of an expression only one that is in it.
func (f *fixer) unwrap(title string, outer, inner ast.Span) {
	before, after := f.seen.Src[:outer.Start], f.seen.Src[inner.Start:]
	between := token.TextNone
	switch {
	case before == token.TextNone || after == token.TextNone:
	case lexer.IsLabelChar(before[len(before)-1]) && lexer.IsLabelChar(after[0]), strings.IndexByte(signs, after[0]) >= 0 && before[len(before)-1] == after[0]:
		between = space
	}
	edits := ast.TextEdits{{Span: ast.Span{Start: outer.Start, End: inner.Start}, Text: between}}
	if inner.End < outer.End {
		edits = append(edits, removal(ast.Span{Start: inner.End, End: outer.End}))
	}
	f.offer(title, edits...)
}

func (f *fixer) cast() {
	cast, ok := around(f, f.issue.Span, func(c ast.Cast) bool {
		return c.Span() == f.issue.Span || c.Operand().Span() == f.issue.Span
	})
	if ok {
		inner := cast.Operand().OuterSpan()
		f.unwrap(fmt.Sprintf(titleRemove, strings.TrimSpace(f.text(ast.Span{Start: cast.Span().Start, End: inner.Start}))), cast.Span(), inner)
	}
}

func (f *fixer) coalesce() {
	c, ok := around(f, f.issue.Span, func(c ast.Binary) bool { return c.Span() == f.issue.Span })
	if ok {
		left := c.Left().OuterSpan()
		f.offer(fmt.Sprintf(titleRemove, strings.TrimSpace(f.text(ast.Span{Start: left.End, End: c.Span().End}))), removal(ast.Span{Start: left.End, End: c.Span().End}))
	}
}

// alone tells of the expressions that bind as tightly as the call they stand in for.
func alone(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindVariable, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindArrayDimFetch, ast.KindArray:
		return true
	}
	return e.Parenthesized()
}

func (f *fixer) arrayValues() {
	var only ast.Arg
	call, ok := around(f, f.issue.Span, func(c ast.Call) bool {
		for i, arg := range c.Args().Args().All() {
			if i > 0 || arg.Unpack() || arg.Placeholder() || arg.Value().Span() != f.issue.Span {
				return false
			}
			only = arg
		}
		return c.Args().Args().Len() == 1
	})
	if ok && alone(only.Value()) {
		f.unwrap(fmt.Sprintf(titleRemove, f.text(call.Callee().Span())), call.Span(), only.Value().OuterSpan())
	}
}

// unsets tells whether code removes the variable of the issue, which has to be there for that.
func (f *fixer) unsets(code ast.Block) (found bool) {
	name := f.text(f.issue.Focus())
	ast.WalkOwnCode(code.Node(), func(n ast.Node) bool {
		if unset, ok := ast.As[ast.Unset](n); ok {
			for _, v := range unset.Vars().All() {
				found = found || f.text(v.Span()) == name
			}
		}
		return !found
	})
	return found
}

func (f *fixer) closureUse() {
	closure, ok := around(f, f.issue.Focus(), func(ast.Closure) bool { return true })
	if !ok || f.unsets(closure.Body()) {
		return
	}
	uses := closure.Uses()
	for i, use := range uses.All() {
		if !use.Span().Covers(f.issue.Focus()) {
			continue
		}
		at := use.Span()
		switch {
		case uses.Len() == 1:
			opens := uint32(len(strings.TrimRight(f.seen.Src[:f.lastWord(token.Use, at.Start)], spaces)))
			closes := strings.Index(f.seen.Src[at.End:], token.TextRightParen)
			at = ast.Span{Start: opens, End: at.End + uint32(closes) + 1}
		case i+1 < uses.Len():
			at.End = uses.At(i + 1).Span().Start
		default:
			at.Start = uses.At(i - 1).Span().End
		}
		f.offer(fmt.Sprintf(titleRemove, f.text(use.Span())), removal(at))
	}
}

// lastWord gives where the last token of a kind before an offset starts.
func (f *fixer) lastWord(kind token.Kind, before uint32) (at uint32) {
	for _, t := range lexer.Lex(f.seen.Src[:before], f.seen.Tree.Version) {
		if t.Kind == kind {
			at = t.Start
		}
	}
	return at
}

// named gives where the name is that an issue is about, which stands at a whole call for some.
func (f *fixer) named() (at ast.Span) {
	at = f.issue.Span
	ast.Covering(f.seen.Tree, at, func(n ast.Node) bool {
		if n.Span() != f.issue.Span {
			return true
		}
		switch n.Kind() {
		case ast.KindMethodCall:
			at = ast.Narrow[ast.MethodCall](n).Name().Span()
		case ast.KindStaticCall:
			at = ast.Narrow[ast.StaticCall](n).Name().Span()
		case ast.KindCall:
			at = ast.Narrow[ast.Call](n).Callee().Span()
		}
		return false
	})
	return at
}

func (f *fixer) nameCase() {
	name := f.named()
	written := lexer.TrimLeadingSeparator(f.text(name))
	name.Start = name.End - uint32(len(written))
	offer := func(declared string) {
		if from := len(declared) - len(written); from >= 0 && strings.EqualFold(declared[from:], written) && declared[from:] != written {
			f.offer(fmt.Sprintf(titleWrite, declared[from:]), ast.TextEdit{Span: name, Text: declared[from:]})
		}
	}
	symbols, err := f.s.SymbolsAt(f.path, name.Start)
	if err != nil {
		return
	}
	for _, of := range symbols {
		if declared, ok := declaredName(f.in, of); ok {
			offer(declared)
		}
	}
}

func declaredName(in session.Declarations, of session.Symbol) (string, bool) {
	var look codex.Lookup
	switch of.Kind {
	case session.SymbolClass:
		k, ok := in.Class(of.Name)
		if !ok {
			return token.TextNone, false
		}
		return k.Name(), true
	case session.SymbolFunction:
		fn, ok := in.Function(of.Name)
		return fn.Name(), ok
	case session.SymbolMethod:
		k, ok := in.Class(of.Class)
		if ok {
			look, ok = k.Method(of.Name)
		}
		if !ok {
			return token.TextNone, false
		}
		return look.Name(), true
	}
	return token.TextNone, false
}
