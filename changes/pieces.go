package changes

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// piece is a member with what it says, in a form that is the same however it is formatted.
type piece struct {
	Member
	signature, body string
	paired          bool
}

func (p *piece) lastName() string { return token.ToLowerASCII(lexer.LastSegment(p.Symbol.Name)) }

// does tells whether there is a body with something in it, by which it can be told from others.
func (p *piece) does() bool { return p.body != token.TextNone && p.body != emptyBody }

// isBlank tells of a file without code of its own.
func (p *piece) isBlank() bool { return p.Symbol == session.Symbol{} && p.body == token.TextNone }

// outline is where a piece is written, before that is read.
type outline struct {
	piece
	doc         ast.Span
	signs, does []ast.Span
	left        []leftOut
	natives     map[string]ast.Type
	// name is the token with the name of the piece, and enclosed the class that it is or is in.
	name     ast.Span
	enclosed string
}

// leftOut is a part that another piece has. Mark stands for it where it runs under a condition.
type leftOut struct {
	ast.Span
	mark string
}

type reading struct {
	*phpfile.File
	template *plugins.Template
	version  token.Version
	tokens   []lexer.Token
	written  map[uint32]writtenName
	// implied are the empty parentheses of new, which PHP does without.
	implied  []ast.Span
	outlines []*outline
}

type writtenName struct {
	end  uint32
	text string
}

// piecesOf reads a file, whose own code comes first.
func piecesOf(of plugins.Source, in plugins.Templates, version token.Version) ([]piece, error) {
	tree, err := in.Parse(of.Path, of.Src, version)
	if err != nil {
		return nil, parser.FileError(of.Path, err)
	}
	table := names.Resolve(tree, of.Src)
	r := reading{File: phpfile.New(of.Path, of.Src, tree, table), template: in.Of(of.Path), version: version, tokens: tree.Tokens(nil, of.Src), written: map[uint32]writtenName{}}
	for id, name := range table.All() {
		at := tree.Node(id).Span()
		r.written[at.Start] = writtenName{at.End, nameText(name)}
	}
	whole := ast.Span{End: uint32(len(of.Src))}
	file := r.outline(session.Symbol{}, whole)
	file.does = []ast.Span{whole}
	r.visitAll(tree.Program().Node(), within{owner: file, unconditional: true})
	slices.SortFunc(r.implied, func(x, y ast.Span) int { return cmp.Compare(x.Start, y.Start) })
	pieces := r.pieces()
	return pieces, tree.Close()
}

// nameText gives what a name stands for. The \ tells one that is sure from one that PHP may take for
// that of the namespace.
func nameText(r names.Resolved) string {
	switch {
	case r.Symbol == names.Constant && token.IsSpecialConstant(r.Global()):
		return token.ToLowerASCII(r.Global())
	case r.Fallback:
		return names.Key(r.Symbol, r.Global())
	}
	return token.TextNamespaceSeparator + names.Key(r.Symbol, r.Name)
}

func (r *reading) outline(of session.Symbol, at ast.Span) *outline {
	o := &outline{Symbol: of, Path: r.Name, Span: at, enclosed: of.Class}
	if of.Kind == session.SymbolClass {
		o.enclosed = of.Name
	}
	r.outlines = append(r.outlines, o)
	return o
}

// within is where a node is: in the code of owner, and in a class unless class is empty.
type within struct {
	owner         *outline
	class         string
	unconditional bool
}

func (r *reading) visitAll(n ast.Node, in within) {
	ast.Children(n, func(child ast.Node) { r.visit(child, in) })
}

// declares begins the piece of a declaration, which leaves its owner.
func (r *reading) declares(of session.Symbol, doc, at ast.Span, in within) *outline {
	mark := token.TextNone
	if !in.unconditional && in.class == token.TextNone {
		mark = of.Name
	}
	in.owner.left = append(in.owner.left, leftOut{Span: withDoc(doc, at), mark: mark})
	return r.documented(of, doc, at)
}

func (r *reading) documented(of session.Symbol, doc, at ast.Span) *outline {
	o := r.outline(of, at)
	if o.doc = doc; doc != (ast.Span{}) {
		o.signs = append(o.signs, doc)
	}
	return o
}

func withDoc(doc, at ast.Span) ast.Span {
	if doc != (ast.Span{}) {
		at.Start = min(at.Start, doc.Start)
	}
	return at
}

func (r *reading) visit(n ast.Node, in within) {
	member := in.class != token.TextNone
	switch n.Kind() {
	case ast.KindUse:
		in.owner.left = append(in.owner.left, leftOut{Span: n.Span()})
		return
	case ast.KindNamespace:
		r.namespace(ast.Narrow[ast.Namespace](n), in)
		return
	case ast.KindFunctionDecl:
		f := ast.Narrow[ast.FunctionDecl](n)
		o := r.declares(session.Symbol{Kind: session.SymbolFunction, Name: r.nameOf(f.Name())}, f.Doc(), f.Span(), in)
		r.function(o, n, f.Name(), f.Body(), f.ReturnType(), within{owner: o})
		return
	case ast.KindMethod:
		if member {
			m := ast.Narrow[ast.Method](n)
			o := r.declares(session.Symbol{Kind: session.SymbolMethod, Class: in.class, Name: m.Name().Span().Text(r.Src)}, m.Doc(), m.Span(), in)
			if token.EqualFoldASCII(o.Symbol.Name, token.TextConstructor) {
				r.promoted(m, in.class)
			}
			r.function(o, n, m.Name(), m.Body(), m.ReturnType(), within{owner: o})
			return
		}
	case ast.KindProperty:
		if member {
			r.properties(ast.Narrow[ast.Property](n), in)
			return
		}
	case ast.KindConst:
		c := ast.Narrow[ast.Const](n)
		r.constants(c.Doc(), c.Span(), c.Items(), in)
		return
	case ast.KindClassConst:
		if member {
			c := ast.Narrow[ast.ClassConst](n)
			r.constants(c.Doc(), c.Span(), c.Items(), in)
			return
		}
	case ast.KindNew:
		if args := ast.Narrow[ast.New](n).Args(); !args.IsNil() && args.Args().Len() == 0 && !args.CreatesClosure() {
			r.implied = append(r.implied, args.Span())
		}
	case ast.KindEnumCase:
		if member {
			c := ast.Narrow[ast.EnumCase](n)
			o := r.declares(session.Symbol{Kind: session.SymbolClassConstant, Class: in.class, Name: c.Name().Span().Text(r.Src)}, c.Doc(), c.Span(), in)
			// The order of the cases is that of cases().
			in.owner.left[len(in.owner.left)-1].mark = o.Symbol.Name
			o.name = c.Name().Span()
			o.signs = append(o.signs, c.Span())
			return
		}
	case ast.KindExprStmt:
		if name, ok := r.defined(ast.Narrow[ast.ExprStmt](n)); ok {
			o := r.declares(session.Symbol{Kind: session.SymbolConstant, Name: name}, ast.Span{}, n.Span(), in)
			o.signs = append(o.signs, n.Span())
			return
		}
	}
	decl, class := symbols.ClassDeclOf(n)
	if !class {
		in.unconditional = in.unconditional && n.Kind() == ast.KindDeclare
		r.visitAll(n, in)
		return
	}
	name, named := r.Declared(decl)
	if !named {
		in.class, in.unconditional = token.TextNone, false
		r.visitAll(n, in)
		return
	}
	in.class = token.TextNone
	o := r.declares(session.Symbol{Kind: session.SymbolClass, Name: name}, decl.Doc, decl.Span, in)
	o.name = decl.Name.Span()
	o.signs = append(o.signs, decl.Span)
	r.visitAll(n, within{owner: o, class: name, unconditional: true})
}

func (r *reading) nameOf(name ast.Identifier) string {
	if resolved, ok := r.Names.Lookup(name.ID()); ok {
		return resolved.Name
	}
	return name.Span().Text(r.Src)
}

// namespace leaves out the statement, as every name is a full one.
func (r *reading) namespace(n ast.Namespace, in within) {
	head := ast.Span{Start: n.Span().Start, End: n.Span().Start + uint32(len(token.TextNamespace))}
	if !n.Name().IsNil() {
		head.End = n.Name().Span().End
	}
	at, _ := slices.BinarySearchFunc(r.tokens, head.End, func(t lexer.Token, end uint32) int { return cmp.Compare(t.Start, end) })
	for ; at < len(r.tokens); at++ {
		if !r.tokens[at].Kind.IsTrivia() {
			head.End = r.tokens[at].End
			break
		}
	}
	in.owner.left = append(in.owner.left, leftOut{Span: head})
	for _, stmt := range n.Stmts().All() {
		r.visit(stmt.Node(), in)
	}
	if n.Braced() {
		in.owner.left = append(in.owner.left, leftOut{Start: n.Span().End - 1, End: n.Span().End})
	}
}

func (r *reading) function(o *outline, n ast.Node, name ast.Identifier, body ast.Block, returns ast.Type, inside within) {
	o.name = name.Span()
	o.natives = map[string]ast.Type{token.TextReturn: returns}
	for _, p := range ast.ParamsOf(n).All() {
		o.natives[r.Variable(p.Var())] = p.Type()
	}
	o.halves(o.Span, body.IsNil(), body.Span())
	r.visitAll(n, inside)
}

// halves parts what a piece says from what it does.
func (o *outline) halves(whole ast.Span, bodiless bool, body ast.Span) {
	if bodiless {
		o.signs = append(o.signs, whole)
		return
	}
	o.signs = append(o.signs, ast.Span{Start: whole.Start, End: body.Start})
	o.does = append(o.does, body)
}

// promoted begins the pieces of the properties that the parameters of a constructor are.
func (r *reading) promoted(m ast.Method, class string) {
	for _, p := range m.Params().All() {
		if p.Modifiers().Len() == 0 && p.Hooks().Len() == 0 {
			continue
		}
		o := r.documented(session.Symbol{Kind: session.SymbolProperty, Class: class, Name: r.Variable(p.Var())}, p.Doc(), p.Span())
		o.property(p.Var(), p.Type(), p.Span(), p.Hooks())
	}
}

func (o *outline) property(name ast.Variable, typ ast.Type, at ast.Span, hooks ast.Nodes[ast.PropertyHook]) {
	o.name, o.natives = name.Span(), map[string]ast.Type{token.TextVar: typ}
	if hooks.Len() == 0 {
		o.signs = append(o.signs, at)
		return
	}
	first := hooks.At(0)
	o.halves(at, false, ast.Span{Start: withDoc(first.Doc(), first.Span()).Start, End: at.End})
}

// properties begins a piece for each that a declaration has, with what it says of all.
func (r *reading) properties(p ast.Property, in within) {
	head := ast.Span{Start: p.Span().Start, End: p.Items().At(0).Span().Start}
	for i, item := range p.Items().All() {
		of := session.Symbol{Kind: session.SymbolProperty, Class: in.class, Name: r.Variable(item.Var())}
		var o *outline
		if i == 0 {
			o = r.declares(of, p.Doc(), p.Span(), in)
		} else {
			o = r.documented(of, p.Doc(), item.Span())
		}
		o.signs = append(o.signs, head)
		at := item.Span()
		if p.Hooks().Len() > 0 {
			at.End = p.Span().End
		}
		o.property(item.Var(), p.Type(), at, p.Hooks())
		if p.Items().Len() > 1 {
			o.Span = item.Span()
		}
		r.visitAll(p.Node(), within{owner: o})
	}
}

func (r *reading) constants(doc, at ast.Span, items ast.Nodes[ast.ConstItem], in within) {
	head := ast.Span{Start: at.Start, End: items.At(0).Span().Start}
	for i, item := range items.All() {
		of := session.Symbol{Kind: session.SymbolConstant, Name: r.nameOf(item.Name())}
		if in.class != token.TextNone {
			of = session.Symbol{Kind: session.SymbolClassConstant, Class: in.class, Name: item.Name().Span().Text(r.Src)}
		}
		var o *outline
		if i == 0 {
			o = r.declares(of, doc, at, in)
		} else {
			o = r.documented(of, doc, item.Span())
		}
		o.name = item.Name().Span()
		o.signs = append(o.signs, head, item.Span())
		if items.Len() > 1 {
			o.Span = item.Span()
		}
	}
}

// defined gives the constant that a statement defines by a call.
func (r *reading) defined(s ast.ExprStmt) (string, bool) {
	call, ok := ast.As[ast.Call](s.Expr())
	if !ok || !callsNamed(r.File, call, token.TextDefine) || call.Args().Args().Len() == 0 {
		return token.TextNone, false
	}
	name, ok := r.Literal(call.Args().Args().At(0).Value())
	return lexer.TrimLeadingSeparator(name), ok
}

func callsNamed(f *phpfile.File, call ast.Call, function string) bool {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	return ok && f.Function(fetch) == function
}

// pieces reads what the outlines have. Of a member that is declared several times, as under a
// condition, there is one with all of it.
func (r *reading) pieces() []piece {
	pieces := make([]piece, 0, len(r.outlines))
	at := make(map[session.Symbol]int, len(r.outlines))
	for _, o := range r.outlines {
		o.signature, o.body = r.text(o, o.signs), r.text(o, o.does)
		key := keyOf(o.Symbol)
		if held, twice := at[key]; twice {
			pieces[held].signature += o.signature
			pieces[held].body += o.body
			continue
		}
		at[key] = len(pieces)
		pieces = append(pieces, o.piece)
	}
	return pieces
}

const (
	// textEnd stands after each token, so that two do not read as one.
	textEnd = "\x00"
	// markName stands for the name of a piece in its own text, and markClass for that of its class.
	markName  = "\x01"
	markClass = "\x02"
	emptyBody = string(rune(token.CharLeftBrace)) + textEnd + string(rune(token.CharRightBrace)) + textEnd
)

// text gives the tokens at some places of a piece.
func (r *reading) text(o *outline, at []ast.Span) string {
	var b strings.Builder
	left := o.left
	for _, span := range at {
		first, _ := slices.BinarySearchFunc(r.tokens, span.Start, func(t lexer.Token, start uint32) int { return cmp.Compare(t.Start, start) })
		w := writer{b: &b, reading: r, of: o, last: span.Start}
		for i := first; i < len(r.tokens) && r.tokens[i].Start < span.End; i++ {
			t := r.tokens[i]
			for len(left) > 0 && t.Start >= left[0].End {
				left = left[1:]
			}
			if len(left) > 0 && t.Start >= left[0].Start {
				if left[0].mark != token.TextNone {
					w.write(left[0].mark)
					left[0].mark = token.TextNone
				}
				w.last = max(w.last, t.End)
				continue
			}
			w.token(i)
		}
	}
	return b.String()
}

type writer struct {
	*reading
	b  *strings.Builder
	of *outline
	// last is where the token before ended, and named where the name before does.
	last, named uint32
}

func (w *writer) write(text string) {
	w.b.WriteString(text)
	w.b.WriteString(textEnd)
}

func (w *writer) token(i int) {
	t := w.tokens[i]
	if w.template != nil && t.Start > w.last {
		w.between(w.Src[w.last:t.Start])
	}
	w.last = max(w.last, t.End)
	if t.Start < w.named || w.isImplied(t.Start) {
		return
	}
	text := t.Text(w.Src)
	switch t.Kind {
	case token.DocComment:
		w.doc(ast.Span{Start: t.Start, End: t.End})
		return
	case token.Comment, token.Whitespace, token.OpenTag, token.CloseTag:
		return
	case token.InlineHTML:
		if text = strings.Join(strings.Fields(text), textSpace); text != token.TextNone {
			w.write(text)
		}
		return
	case token.Comma:
		if w.trails(i) {
			return
		}
	}
	name, named := w.written[t.Start]
	switch {
	case t.Start == w.of.name.Start && t.End == w.of.name.End:
		w.write(markName)
	case named && name.end > t.Start:
		w.named = name.end
		w.write(w.nameIn(name.text))
	case text == token.TextNone:
		w.write(t.Kind.String())
	default:
		if _, keyword := token.Keyword(text); keyword && t.Kind != token.Identifier || len(text) > 1 && text[0] == token.CharLeftParen {
			text = strings.Join(strings.Fields(token.ToLowerASCII(text)), token.TextNone)
		}
		w.write(text)
	}
}

const textSpace = string(rune(token.CharSpace))

func (w *writer) isImplied(at uint32) bool {
	i, _ := slices.BinarySearchFunc(w.implied, at, func(s ast.Span, at uint32) int { return cmp.Compare(s.End, at+1) })
	return i < len(w.implied) && w.implied[i].Start <= at
}

// nameIn marks the class that the piece is in.
func (w *writer) nameIn(name string) string {
	if w.of.enclosed != token.TextNone && name == token.TextNamespaceSeparator+names.Key(names.Class, w.of.enclosed) {
		return markClass
	}
	return name
}

// trails tells whether a comma has nothing after it.
func (w *writer) trails(i int) bool {
	for i++; i < len(w.tokens); i++ {
		switch k := w.tokens[i].Kind; {
		case k.IsTrivia():
			continue
		case k == token.RightParen, k == token.RightBracket, k == token.RightBrace:
			return true
		}
		return false
	}
	return false
}

// between writes what a template has that none of its tokens covers, without its comments.
func (w *writer) between(text string) {
	mark := w.template.Comment
	for mark.Open != token.TextNone {
		before, after, ok := strings.Cut(text, mark.Open)
		if !ok {
			break
		}
		_, after, _ = strings.Cut(after, mark.Close)
		text = before + textSpace + after
	}
	if text = strings.Join(strings.Fields(text), textSpace); text != token.TextNone {
		w.write(text)
	}
}
