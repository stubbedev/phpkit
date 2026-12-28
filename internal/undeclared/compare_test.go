package undeclared

import (
	"cmp"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type difference string

const (
	// apart are two types that share no value.
	apart difference = "apart"
	// itemsApart are two types of arrays that share only the empty one.
	itemsApart difference = "items-apart"
	// lost is an inferred type without a value that the source itself gives there and
	// that the declared type has.
	lost difference = "lost"
	// unreached is an expression that inference takes for code that never runs.
	unreached difference = "unreached"
)

// fault is a difference between what is declared and what is inferred. A file shows it
// once for a subject: the callee of a call, or else the text of an expression.
type fault struct {
	path               string
	difference         difference
	subject            string
	declared, inferred string
}

func compareFaults(x, y fault) int {
	return cmp.Or(cmp.Compare(x.path, y.path), cmp.Compare(x.subject, y.subject), cmp.Compare(x.difference, y.difference), cmp.Compare(x.declared, y.declared), cmp.Compare(x.inferred, y.inferred))
}

type sighting struct{ line, times int }

type faults map[fault]sighting

func (f faults) add(from faults) {
	for found, at := range from {
		if held, ok := f[found]; ok {
			at = sighting{min(at.line, held.line), at.times + held.times}
		}
		f[found] = at
	}
}

// known counts expressions with a type other than mixed, and those among them that are
// arrays or objects of which nothing else is known.
type known struct{ types, hollow int }

func (k *known) count(t types.Type) {
	if !isKnown(t) {
		return
	}
	k.types++
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindObject || arrayOf(atom) && atom.Value().Kind() == types.KindMixed {
			k.hollow++
			return
		}
	}
}

type tally struct {
	expressions, compared, sought int
	declared, inferred            known
}

func (n *tally) add(m tally) {
	n.expressions += m.expressions
	n.compared += m.compared
	n.sought += m.sought
	n.declared = known{n.declared.types + m.declared.types, n.declared.hollow + m.declared.hollow}
	n.inferred = known{n.inferred.types + m.inferred.types, n.inferred.hollow + m.inferred.hollow}
}

func (n *tally) log(t *testing.T) {
	t.Helper()
	if n.compared == 0 || n.sought == 0 {
		t.Fatal(errNothing)
	}
	for _, side := range [...]struct {
		name string
		known
	}{{logDeclared, n.declared}, {logInferred, n.inferred}} {
		t.Logf(logKnown, side.name, side.types, n.expressions, percent*float64(side.types)/float64(n.expressions), side.hollow)
	}
	t.Logf(logCompared, n.compared, n.sought)
}

func isKnown(t types.Type) bool { return !t.IsNil() && t.Kind() != types.KindMixed }

func arrayOf(atom types.Type) bool {
	return atom.Kind() == types.KindArray || atom.Kind() == types.KindList
}

type spanned struct {
	span ast.Span
	kind ast.Kind
}

// inspected is a file without its types, with what is inferred for it and what is known
// of it as it is written.
type inspected struct {
	file              codextest.File
	inferred, written analyzer.Result
	writtenAt         map[spanned]ast.NodeID
}

func inspect(undeclared, written codextest.File, infer, declare *analyzer.Analyzer) inspected {
	at := make(map[spanned]ast.NodeID, written.Tree.NumNodes())
	for id := range written.Tree.NumNodes() {
		n := written.Tree.Node(ast.NodeID(id))
		at[spanned{n.Span(), n.Kind()}] = n.ID()
	}
	return inspected{
		file:      undeclared,
		inferred:  infer.Inspect(undeclared.Input(), types.NewArena()),
		written:   declare.Inspect(written.Input(), types.NewArena()),
		writtenAt: at,
	}
}

func (i inspected) declaredType(n ast.Node) types.Type {
	id, ok := i.writtenAt[spanned{n.Span(), n.Kind()}]
	if !ok {
		return types.Type{}
	}
	return i.written.TypeOf(id)
}

// comparer finds the faults of one file after another.
type comparer struct {
	source
	given given
	arena *types.Arena
	check *types.Checker
	file  inspected
	path  string
	lines ast.Lines
	found faults
	tally tally
}

// compare inspects every file twice, and then compares them once it is known what the
// code of all files gives.
func (s source) compare(t *testing.T) (faults, tally) {
	t.Helper()
	written, undeclared := s.written.config(0), s.undeclared.config(analyzer.FeatureInferUndeclared)
	files, gives := make([]inspected, len(s.undeclared.files)), make([]given, len(s.undeclared.files))
	parallel.For(len(files), 1, func(int) func(int) {
		declare, infer := analyzer.New(s.written.cb, written), analyzer.New(s.undeclared.cb, undeclared)
		return func(i int) {
			files[i], gives[i] = inspect(s.undeclared.files[i], s.written.files[i], infer, declare), given{}
			p := placed{inspected: files[i], cb: s.undeclared.cb, given: gives[i], read: func(ast.Node, place) {}}
			p.walk(p.file.Tree.Program().Node(), enclosing{})
		}
	})
	all := given{}
	for _, g := range gives {
		all.add(g)
	}
	compared := make([]comparer, len(files))
	parallel.For(len(files), 1, func(int) func(int) {
		return func(i int) {
			compared[i] = comparer{source: s, given: all, arena: types.NewArena(), check: types.NewChecker(s.written.cb), file: files[i], path: codextest.Rel(t, s.root, files[i].file.Path), lines: ast.NewLines(files[i].file.Src), found: faults{}}
			compared[i].compare()
		}
	})
	found, total := faults{}, tally{}
	for i := range compared {
		found.add(compared[i].found)
		total.add(compared[i].tally)
	}
	return found, total
}

func (c *comparer) compare() {
	tree := c.file.file.Tree
	for id := range tree.NumNodes() {
		c.fits(tree.Node(ast.NodeID(id)))
	}
	p := placed{inspected: c.file, cb: c.undeclared.cb, given: given{}, read: c.holdsGiven}
	p.walk(tree.Program().Node(), enclosing{})
}

// assignable tells whether an expression may be one that is only assigned to, which has
// a type only if one is declared.
func assignable(n ast.Node) bool {
	return n.Kind() == ast.KindPropertyFetch || n.Kind() == ast.KindStaticPropertyFetch
}

// both gives the types of an expression where there are two to compare. A value that
// the declared types rule out is none.
func (c *comparer) both(n ast.Node) (declared, inferred types.Type, ok bool) {
	d, i := c.file.declaredType(n), c.file.inferred.TypeOf(n.ID())
	if !isKnown(d) || !isKnown(i) || d.Kind() == types.KindNever {
		return types.Type{}, types.Type{}, false
	}
	return c.valued(d), c.valued(i), true
}

// valued gives the values of a type: void is what a call gives that returns nothing.
func (c *comparer) valued(t types.Type) types.Type {
	if t.Kind() == types.KindVoid {
		return c.arena.Null()
	}
	return c.written.cb.Expand(c.arena, c.arena.Import(t))
}

func (c *comparer) fits(n ast.Node) {
	written, found := c.file.declaredType(n), c.file.inferred.TypeOf(n.ID())
	switch {
	case written.IsNil():
		return
	case found.IsNil():
		if !assignable(n) {
			c.report(n, unreached)
		}
		return
	}
	c.tally.expressions++
	c.tally.declared.count(written)
	c.tally.inferred.count(found)
	declared, inferred, ok := c.both(n)
	if !ok {
		return
	}
	c.tally.compared++
	declared = c.beforeCoercion(declared)
	switch {
	case c.check.Disjoint(declared, inferred):
		c.report(n, apart)
	case c.itemsApart(declared, inferred):
		c.report(n, itemsApart)
	}
}

// beforeCoercion adds what a declaration of float converts, in strict code too: without
// it the value stays an int.
func (c *comparer) beforeCoercion(declared types.Type) types.Type {
	for atom := range declared.Atoms() {
		if atom.Kind() == types.KindFloat || atom.Kind() == types.KindFloatLit {
			return c.arena.Union(declared, c.arena.Int())
		}
	}
	return declared
}

func (c *comparer) itemsApart(declared, inferred types.Type) bool {
	for _, part := range [...]types.Operator{types.KeyOf, types.ValueOf} {
		x, y := c.parts(part, declared), c.parts(part, inferred)
		if x.Kind() != types.KindNever && y.Kind() != types.KindNever && c.check.Disjoint(c.beforeCoercion(x), y) {
			return true
		}
	}
	return false
}

// parts joins the keys or values of the arrays in a type, which gives never if there are
// none or all are empty.
func (c *comparer) parts(part types.Operator, t types.Type) types.Type {
	joined := c.arena.Never()
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindShape:
			joined = c.arena.Union(joined, c.written.cb.Expand(c.arena, c.arena.Operator(part, atom)))
		}
	}
	return joined
}

// holdsGiven compares what is read from a place with what the code puts there.
func (c *comparer) holdsGiven(n ast.Node, at place) {
	declared, inferred, ok := c.both(n)
	if !ok {
		return
	}
	for _, value := range c.given[at] {
		for atom := range c.valued(value).Atoms() {
			if c.check.Disjoint(atom, declared) {
				continue
			}
			c.tally.sought++
			if c.check.Disjoint(atom, inferred) {
				c.report(n, lost)
				return
			}
		}
	}
}

func (c *comparer) report(n ast.Node, d difference) {
	line, _ := c.lines.Position(n.Span().Start)
	c.found.add(faults{fault{c.path, d, c.subject(n), c.file.declaredType(n).String(), c.file.inferred.TypeOf(n.ID()).String()}: {line + 1, 1}})
}

func (c *comparer) subject(n ast.Node) string {
	if callees := c.file.inferred.Callees(n.ID()); len(callees) == 1 {
		if callees[0].Class == token.TextNone {
			return callees[0].Name
		}
		return callees[0].Class + token.TextDoubleColon + callees[0].Name
	}
	return n.Span().Text(c.file.file.Src)
}
