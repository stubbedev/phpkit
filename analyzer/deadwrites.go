package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

var deadWriteCodes = codes(UnusedAssignment, OverwrittenAssignment)

type noteList[T comparable] struct {
	all  []T
	from int
}

func (l *noteList[T]) add(note T) { l.all = append(l.all, note) }

func (l *noteList[T]) current() []T { return l.all[l.from:] }

func (l *noteList[T]) remember(note T, holds bool) {
	i := slices.Index(l.current(), note)
	switch {
	case holds && i < 0:
		l.add(note)
	case !holds && i >= 0:
		l.all = slices.Delete(l.all, l.from+i, l.from+i+1)
	}
}

func (l *noteList[T]) nest() (outer int) {
	outer, l.from = l.from, len(l.all)
	return outer
}

func (l *noteList[T]) leave(outer int) { l.all, l.from = l.all[:l.from], outer }

type writeNotes struct {
	escaped noteList[string]
	ended   noteList[ast.NodeID]
	arrays  noteList[ast.NodeID]
	skipped noteList[ast.NodeID]
}

type noteMarks struct{ escaped, ended, arrays, skipped int }

func (n *writeNotes) nest() noteMarks {
	return noteMarks{escaped: n.escaped.nest(), ended: n.ended.nest(), arrays: n.arrays.nest(), skipped: n.skipped.nest()}
}

func (n *writeNotes) leave(outer noteMarks) {
	n.escaped.leave(outer.escaped)
	n.ended.leave(outer.ended)
	n.arrays.leave(outer.arrays)
	n.skipped.leave(outer.skipped)
}

type bodyHead struct {
	params     ast.Nodes[ast.Param]
	uses       ast.Nodes[ast.ClosureUse]
	returnsRef bool
}

func (a *Analyzer) tracksWrites() bool {
	return a.features&FeatureReportDeadWrites != 0 && a.enabled.intersects(deadWriteCodes)
}

func (a *Analyzer) noteSkipped(st ast.Stmt, skipped bool) {
	if a.tracksWrites() {
		a.flow.notes.skipped.remember(st.ID(), skipped)
	}
}

func (a *Analyzer) noteEnd(st ast.Stmt, exited bool) {
	if a.tracksWrites() {
		a.flow.notes.ended.remember(st.ID(), exited)
	}
}

func (a *Analyzer) noteArgument(d declared, i int, arg ast.Arg) {
	if !a.tracksWrites() {
		return
	}
	known := d.ok || d.callable.Kind() == types.KindCallable && d.callable.HasSignature()
	if known && !d.byRef(i, argumentName(arg, a.src.Text)) {
		return
	}
	if v, ok := dimRoot(arg.Value()); ok {
		a.flow.notes.escaped.add(ast.VariableName(a.src.Text, v))
	}
}

func argumentName(arg ast.Arg, src string) string {
	if arg.Name().IsNil() {
		return token.TextNone
	}
	return arg.Name().Span().Text(src)
}

func dimRoot(e ast.Expr) (ast.Variable, bool) {
	for e.Kind() == ast.KindArrayDimFetch {
		e = ast.Narrow[ast.ArrayDimFetch](e).Array()
	}
	return ast.As[ast.Variable](e)
}

func (a *Analyzer) assign(target ast.Expr, value valued, s *scope) {
	if !a.tracksWrites() {
		a.assignTarget(target, value, s)
		return
	}
	v, ok := dimRoot(target)
	if !ok {
		a.assignTarget(target, value, s)
		return
	}
	name := ast.VariableName(a.src.Text, v)
	d, isOffset := ast.As[ast.ArrayDimFetch](target)
	if !isOffset {
		a.assignTarget(target, value, s)
		if held, _ := s.get(name); a.anyOf(held.typ, a.destructible) {
			a.flow.notes.escaped.add(name)
		}
		return
	}
	before, found := s.get(name)
	replaced := !found || a.anyOf(before.typ, takesOffsets) && !(a.allOf(value.typ, literal) && a.mayHold(before.typ, d, value.typ))
	a.assignTarget(target, value, s)
	after, _ := s.get(name)
	a.flow.notes.arrays.remember(target.ID(), replaced && (a.allOf(after.typ, isArray) || a.allOf(after.typ, isString)))
}

func takesOffsets(t types.Type) bool { return isArray(t) || isString(t) || isNull(t) }

func (a *Analyzer) mayHold(array types.Type, d ast.ArrayDimFetch, value types.Type) bool {
	if d.Dim().IsNil() {
		return false
	}
	key, ok := a.literalOffset(d.Dim())
	if !ok || d.Array().Kind() != ast.KindVariable {
		return true
	}
	if a.offsetPresence(array, key) == absent {
		return false
	}
	return !a.allOf(array, sealedShape) || !a.disjoint(a.shapeValues(array, key), value)
}

func (a *Analyzer) literalOffset(dim ast.Expr) (types.Type, bool) {
	lit, ok := ast.As[ast.Literal](dim)
	if !ok {
		return types.Type{}, false
	}
	key := a.arena.CastKey(codex.LiteralType(a.arena, lit, a.src.Text))
	return key, literalKey(key)
}

func (a *Analyzer) destructible(t types.Type) bool {
	switch t.Kind() {
	case types.KindTemplate:
		return a.anyOf(t.Bound(), a.destructible)
	case types.KindNamed:
		k, ok := a.classNamed(t.Class())
		if !ok {
			return false
		}
		_, declared := k.Method(token.TextDestructor)
		return declared
	case types.KindIntersection:
		for part := range t.Elems() {
			if a.destructible(part) {
				return true
			}
		}
	}
	return false
}

func (a *Analyzer) deadWrites(body ast.Block) {
	if !a.reports(deadWriteCodes) || !a.tracksWrites() || len(a.flow.notes.skipped.current()) > 0 {
		return
	}
	w := &a.writeFlow
	w.reset(a)
	w.head(a.fn.head)
	w.block(body)
	if w.opaque || len(w.writes) == 0 {
		return
	}
	w.resolve()
	for _, name := range a.flow.notes.escaped.current() {
		if i, ok := w.index[name]; ok {
			w.names[i].escaped = true
		}
	}
	for _, write := range w.writes {
		name := w.names[write.name]
		if !write.assigns || write.observed || !name.read || name.escaped || name.ignored() {
			continue
		}
		switch {
		case write.overwritten:
			a.report(named(OverwrittenAssignment, write.at, write.at.Text(a.src.Text)))
		case !write.doubtful:
			a.report(named(UnusedAssignment, write.at, write.at.Text(a.src.Text)))
		}
	}
}
