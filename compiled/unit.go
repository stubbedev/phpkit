package compiled

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const wordBits = 64

// window is how much code is read at first to find the next token.
const window = 64

const hookGet = "get"

// compiler walks the code in the order in which PHP compiles it. The line that it is at is that
// which PHP gives to the next instruction.
type compiler struct {
	Source
	known Declarations
	at    ast.Lines
	line  uint32
	// live tells whether control may get to the next instruction.
	live  bool
	lines []uint64
	jumps []Jump
	// byNode are the branches in the order of the nodes that they are of.
	byNode []uint32
	// folded are the constant expressions that PHP replaced before it compiled them, which then
	// have the line that it was at.
	folded    []foldedAt
	evaluator consteval.Evaluator
	tokens    []lexer.Token
	bodies    []uint32
	// thrown are the branches of the finally blocks that have no instruction yet.
	thrown []uint32
	// functions and classes are what the file has declared so far.
	functions map[string]ast.Nodes[ast.Param]
	classes   map[string]ast.Node
	constants map[classConstant]ast.Expr
	class     classScope
	unit      unitScope
	// folding is the line of the array around an expression that PHP folds as a whole.
	folding uint32
	// writing tells that ??= compiles its target a second time, without what was computed.
	writing bool
	// repeated tells that arguments are compiled a second time.
	repeated bool
}

type foldedAt struct {
	node ast.NodeID
	line uint32
}

type classScope struct {
	node  ast.Node
	name  string
	at    uint32
	trait bool
}

type unitScope struct {
	index     uint32
	around    []around
	kind      branches.UnitKind
	byRef     bool
	static    bool
	generator bool
	never     bool
	frameless bool
}

// around is what break, continue and return leave.
type around struct {
	// finally is the branch of a try whose finally block runs as it is left, and None for a loop
	// and a switch.
	finally   uint32
	broken    bool
	continued bool
}

func newCompiler(source Source, known Declarations) *compiler {
	c := &compiler{Source: source, known: known, at: ast.NewLines(source.Text), live: true, line: 1, evaluator: consteval.New(source.Text, source.Names, consteval.Options{})}
	c.lines = make([]uint64, len(c.at)/wordBits+2)
	c.jumps = make([]Jump, 0, len(source.Branches.Branches))
	c.byNode = make([]uint32, len(source.Branches.Branches))
	for i := range c.byNode {
		c.byNode[i] = uint32(i)
	}
	slices.SortStableFunc(c.byNode, func(x, y uint32) int {
		return cmp.Compare(source.Branches.Branches[x].Node, source.Branches.Branches[y].Node)
	})
	return c
}

func (c *compiler) lineAt(offset uint32) uint32 {
	line, _ := c.at.Position(offset)
	return uint32(line) + 1
}

// emit is an instruction that PCOV counts, at the line that the compiler is at.
func (c *compiler) emit() { c.emitAt(c.line) }

func (c *compiler) emitAt(line uint32) {
	if c.live {
		c.arrive()
		c.lines[line/wordBits] |= 1 << (line % wordBits)
	}
}

func (c *compiler) branch(node ast.NodeID, is func(branches.Kind) bool) uint32 {
	all := c.Branches.Branches
	i, _ := slices.BinarySearchFunc(c.byNode, node, func(b uint32, node ast.NodeID) int { return cmp.Compare(all[b].Node, node) })
	for ; i < len(c.byNode) && all[c.byNode[i]].Node == node; i++ {
		if is(all[c.byNode[i]].Kind) {
			return c.byNode[i]
		}
	}
	return None
}

func (c *compiler) branchOf(node ast.NodeID, kinds ...branches.Kind) uint32 {
	return c.branch(node, func(k branches.Kind) bool { return slices.Contains(kinds, k) })
}

func (c *compiler) outcome(branch uint32, kind branches.OutcomeKind) uint32 {
	from, to := c.Branches.Range(int(branch))
	for i := to - 1; i >= from; i-- {
		if c.Branches.Outcomes[i].Kind == kind {
			return uint32(i)
		}
	}
	return None
}

// armed gives the outcome of an arm, a case or a caught class, which are the first of a branch.
func (c *compiler) armed(branch uint32, arm int) uint32 {
	from, _ := c.Branches.Range(int(branch))
	return uint32(from + arm)
}

func (c *compiler) jump(kind JumpKind, branch, whenTrue, whenFalse uint32) {
	if branch == None || !c.live || c.repeated && c.Branches.Branches[branch].Unit != c.unit.index {
		return
	}
	c.jumps = append(c.jumps, Jump{Outcomes: [numWays]uint32{whenTrue, whenFalse}, Branch: branch, Unit: c.unit.index, Line: c.line, Kind: kind})
}

// decide is an instruction that jumps with one of two outcomes.
func (c *compiler) decide(kind JumpKind, branch uint32, whenTrue, whenFalse branches.OutcomeKind) {
	c.emit()
	if branch != None {
		c.jump(kind, branch, c.outcome(branch, whenTrue), c.outcome(branch, whenFalse))
	}
}

func (c *compiler) file() {
	program := c.Tree.Program()
	c.stmts(program.Stmts())
	c.line = uint32(token.NumLines(c.Text))
	if c.live {
		c.emit()
	}
}

// function compiles code that runs by a call of its own, and leaves the compiler at its last line.
func (c *compiler) function(of unitScope, node ast.Node, params ast.Nodes[ast.Param], end uint32, body func()) {
	live, folding, writing, folded := c.live, c.folding, c.writing, len(c.folded)
	outer := c.unit
	c.live, c.folding, c.writing = true, 0, false
	c.unit = of
	c.unit.index = uint32(c.unitOf(node))
	for _, p := range params.All() {
		c.line = c.typedLine(p.Type(), p.Var().Span())
	}
	for _, p := range params.All() {
		if p.Modifiers().Len() > 0 || p.Hooks().Len() > 0 {
			c.line = c.typedLine(p.Type(), p.Var().Span())
			c.emit()
		}
	}
	if of.generator {
		c.emit()
	}
	body()
	c.line = end
	if c.live && !of.arrowReturn() {
		c.emit()
	}
	c.unit = outer
	c.live, c.folding, c.writing, c.folded = live, folding, writing, c.folded[:folded]
}

func (u unitScope) arrowReturn() bool { return u.kind == branches.UnitArrowFunction && !u.never }

func (c *compiler) unitOf(node ast.Node) int {
	return slices.IndexFunc(c.Branches.Units, func(u branches.Unit) bool { return u.Node == node.ID() })
}

func (c *compiler) typedLine(t ast.Type, otherwise ast.Span) uint32 {
	if t.IsNil() {
		return c.lineAt(otherwise.Start)
	}
	if n, ok := ast.As[ast.NullableType](t); ok {
		t = n.Inner()
	}
	return c.lineAt(t.Span().Start)
}

func (c *compiler) isNever(t ast.Type) bool { return c.typed(t, token.TextNever) }

func (c *compiler) typed(t ast.Type, name string) bool {
	return !t.IsNil() && token.EqualFoldASCII(t.Span().Text(c.Text), name)
}

func hasModifier(modifiers ast.Nodes[ast.Modifier], kind token.Kind) bool {
	for _, m := range modifiers.All() {
		if m.Token() == kind {
			return true
		}
	}
	return false
}

func (c *compiler) functionDecl(n ast.FunctionDecl) {
	c.line = c.keyword(n.Attrs(), n.Span())
	name := token.ToLowerASCII(c.declared(n.Name().Span()))
	class := c.class
	c.class = classScope{}
	c.function(unitScope{kind: branches.UnitFunction, byRef: n.ByRef(), static: true, generator: ast.HasYield(n), never: c.isNever(n.ReturnType())},
		n.Node(), n.Params(), c.lineAt(n.Span().End-1), func() { c.block(n.Body()) })
	c.class = class
	if c.functions == nil {
		c.functions = make(map[string]ast.Nodes[ast.Param])
	}
	c.functions[name] = n.Params()
}

func (c *compiler) declared(name ast.Span) string {
	if ns := c.Names.Namespace(name.Start); ns != token.TextNone {
		return ns + token.TextNamespaceSeparator + name.Text(c.Text)
	}
	return name.Text(c.Text)
}

// keyword gives the line on which a declaration starts after its attributes.
func (c *compiler) keyword(attrs ast.Nodes[ast.AttributeGroup], span ast.Span) uint32 {
	if attrs.Len() == 0 {
		return c.lineAt(span.Start)
	}
	return c.lineAfter(attrs.At(attrs.Len() - 1).Span().End)
}

// lineAfter gives the line of the token that follows an offset.
func (c *compiler) lineAfter(offset uint32) uint32 { return c.lineAt(c.next(offset).Start) }

// next gives the token that follows an offset.
func (c *compiler) next(offset uint32) ast.Span {
	rest := c.Text[offset:]
	for size := window; ; size *= 2 {
		cut := min(size, len(rest))
		c.tokens = lexer.AppendLexCode(c.tokens[:0], rest[:cut], c.Tree.Version)
		for i, t := range c.tokens {
			if t.Kind != token.Whitespace && t.Kind != token.Comment && t.Kind != token.DocComment && (i < len(c.tokens)-1 || cut == len(rest)) {
				return ast.Span{Start: offset + t.Start, End: offset + t.End}
			}
		}
		if cut == len(rest) {
			return ast.Span{Start: offset, End: offset}
		}
	}
}

func (c *compiler) members(node ast.Node, name string, members ast.Nodes[ast.Member], trait bool) {
	outer := c.class
	live := c.live
	c.class = classScope{node: node, name: name, trait: trait}
	for _, m := range members.All() {
		c.class.at = m.Span().Start
		switch m.Kind() {
		case ast.KindMethod:
			c.method(ast.Narrow[ast.Method](m))
		case ast.KindProperty:
			p := ast.Narrow[ast.Property](m)
			for _, h := range p.Hooks().All() {
				c.hook(h)
			}
		}
	}
	c.class, c.live = outer, live
}

func (c *compiler) method(m ast.Method) {
	if !m.Body().IsNil() {
		c.line = c.methodLine(m)
		c.function(unitScope{kind: branches.UnitMethod, byRef: m.ByRef(), static: hasModifier(m.Modifiers(), token.Static), generator: ast.HasYield(m), never: c.isNever(m.ReturnType())},
			m.Node(), m.Params(), c.lineAt(m.Span().End-1), func() { c.block(m.Body()) })
	}
	for _, p := range m.Params().All() {
		for _, h := range p.Hooks().All() {
			c.hook(h)
		}
	}
}

func (c *compiler) methodLine(m ast.Method) uint32 {
	at := m.Span().Start
	if attrs := m.Attrs(); attrs.Len() > 0 {
		at = attrs.At(attrs.Len() - 1).Span().End
	}
	if modifiers := m.Modifiers(); modifiers.Len() > 0 {
		at = modifiers.At(modifiers.Len() - 1).Span().End
	}
	return c.lineAfter(at)
}

func (c *compiler) hook(h ast.PropertyHook) {
	if h.Body().IsNil() {
		return
	}
	c.line = c.keyword(h.Attrs(), h.Span())
	started := c.line
	c.function(unitScope{kind: branches.UnitHook, byRef: h.ByRef(), generator: ast.HasYield(h)}, h.Node(), h.Params(), c.lineAt(h.Span().End-1), func() {
		body, short := ast.As[ast.Expr](h.Body())
		switch {
		case !short:
			c.stmt(ast.Narrow[ast.Stmt](h.Body()))
		case token.EqualFoldASCII(h.Name().Span().Text(c.Text), hookGet):
			c.returns(body)
		default:
			c.line = started
			c.emit()
			c.expr(body)
		}
	})
}

func (c *compiler) classDecl(n ast.ClassDecl) {
	name := c.declared(n.Name().Span())
	c.members(n.Node(), name, n.Members(), false)
	if n.Extends().IsNil() && n.Implements().Len() == 0 {
		c.declares(name, n.Node())
	}
}

func (c *compiler) declares(name string, node ast.Node) {
	if c.classes == nil {
		c.classes = make(map[string]ast.Node)
	}
	c.classes[token.ToLowerASCII(name)] = node
}

// callee is a function or method that PHP knows as it compiles a call.
type callee struct {
	params   []mode
	variadic bool
	known    bool
}

// mode is how an argument is passed.
type mode uint8

const (
	byValue mode = iota
	byReference
	// eitherWay is by reference when it can be.
	eitherWay
)

func (f callee) mode(i int) mode {
	switch {
	case i < len(f.params):
		return f.params[i]
	case f.variadic && len(f.params) > 0:
		return f.params[len(f.params)-1]
	}
	return byValue
}

func written(params ast.Nodes[ast.Param]) callee {
	f := callee{known: true}
	for _, p := range params.All() {
		by := byValue
		if p.ByRef() {
			by = byReference
		}
		f.params, f.variadic = append(f.params, by), p.Variadic()
	}
	return f
}

func (c *compiler) functionNamed(name names.Resolved) (f callee, ofItself bool) {
	if params, ok := c.functions[token.ToLowerASCII(name.Name)]; ok {
		return written(params), false
	}
	return c.builtin(name.Name)
}

func (c *compiler) builtin(name string) (f callee, ok bool) {
	m, found := c.known.Function(name)
	if !found || !ofPHP(m.File()) {
		return callee{}, false
	}
	f = callee{known: true}
	for p := range m.Params() {
		by := byValue
		switch {
		case p.Flags()&symbols.ByRef == 0:
		case token.EqualFoldASCII(name, functionArrayMultisort):
			by = eitherWay
		default:
			by = byReference
		}
		f.params, f.variadic = append(f.params, by), p.Flags()&symbols.Variadic != 0
	}
	return f, true
}
