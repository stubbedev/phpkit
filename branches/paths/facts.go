package paths

import (
	"encoding/binary"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	maxStates = 1 << 16
	// maxWays is in how many ways a condition may come to its result before it is given up.
	maxWays  = 16
	slotSize = 8
	// maxHeld is how deep a condition may be that a variable holds the result of.
	maxHeld = 8
)

// facts asks about the types of a file.
type facts struct {
	*Source
	check  *types.Checker
	arena  *types.Arena
	cases  types.Cases
	truthy types.Type
	falsy  types.Type
}

func newFacts(source *Source) *facts {
	arena := types.NewArena()
	return &facts{
		Source: source, check: types.NewChecker(source.Known), arena: arena, cases: analyzer.NewCases(source.Known),
		truthy: arena.Mixed(types.MixedTruthy), falsy: arena.Mixed(types.MixedFalsy),
	}
}

// native gives the type that a value has whatever docblocks say.
func (f *facts) native(of ast.NodeID) types.Type {
	if t := f.Result.NativeTypeOf(of); !t.IsNil() && !f.Result.Beside(of) {
		return f.arena.Import(t)
	}
	return f.arena.ExplicitMixed()
}

func (f *facts) subtract(from, what types.Type) types.Type {
	return f.check.Subtract(f.arena, from, what, f.cases)
}

func (f *facts) intersect(x, y types.Type) types.Type { return f.check.Intersect(f.arena, x, y) }

// slot is what is known of a variable: its type, the values that it does not have though they are
// of the type, and the expression that it has the value of while that would still give the same.
type slot struct {
	typ, not types.Type
	held     ast.NodeID
	presence presence
}

// presence is whether a variable is there. One that is not reads as null.
type presence uint8

const (
	perhaps presence = iota
	there
	absent
)

// state has a slot for each variable.
type state []slot

// states keeps each state once.
type states struct {
	*facts
	*variables
	all []state
	ids map[string]uint32
	key []byte
	// full is when there are too many to keep any more.
	full  bool
	depth int
}

// unknown is the state in which nothing is known.
const unknown = 0

func newStates(f *facts, of *variables) *states {
	s := &states{facts: f, variables: of, ids: map[string]uint32{}}
	s.keep(make(state, len(of.names)), 0)
	return s
}

// begin gives the state that the unit is called in.
func (s *states) begin(tested uint64) uint32 {
	at := make(state, len(s.names))
	for v := range at {
		if s.given&(1<<v) == 0 && !s.outer {
			at[v].presence = absent
		}
	}
	return s.keep(at, tested)
}

// keep gives the number of a state with what is asked later of it.
func (s *states) keep(of state, tested uint64) uint32 {
	tested &^= s.loose
	for before := uint64(0); before != tested; {
		before = tested
		each(tested, func(v int) {
			if of[v].held != 0 {
				tested |= s.in(s.Tree.Node(of[v].held)) &^ s.loose
			}
		})
	}
	s.key = s.key[:0]
	for v, one := range of {
		if tested&(1<<v) == 0 {
			one = slot{}
		}
		s.key = appendType(appendType(s.key, one.typ), one.not)
		s.key = binary.LittleEndian.AppendUint32(s.key, uint32(one.held))
		s.key = append(s.key, byte(one.presence))
	}
	if id, known := s.ids[string(s.key)]; known {
		return id
	}
	if s.full = s.full || len(s.all) >= maxStates; s.full {
		return unknown
	}
	id := uint32(len(s.all))
	s.ids[string(s.key)] = id
	kept := make(state, len(of))
	each(tested, func(v int) { kept[v] = of[v] })
	s.all = append(s.all, kept)
	return id
}

func appendType(dst []byte, t types.Type) []byte {
	if t.IsNil() {
		return binary.LittleEndian.AppendUint32(dst, 0)
	}
	return binary.LittleEndian.AppendUint32(dst, uint32(t.ID()))
}

// take gives the states after an edge, none when it cannot be taken.
func (s *states) take(dst []uint32, from uint32, by fact, tested uint64) []uint32 {
	at := s.all[from]
	switch by.kind {
	case nothing:
		return append(dst, s.keep(at, tested))
	case writes, sets, unsets, mayWrite:
		return append(dst, s.keep(s.write(at, by), tested))
	}
	s.depth = 0
	for _, after := range s.assume(nil, at, by) {
		if id := s.keep(after, tested); !slices.Contains(dst, id) {
			dst = append(dst, id)
		}
	}
	return dst
}

func (s *states) write(at state, by fact) state {
	to := slot{presence: there}
	switch by.kind {
	case writes:
		to = s.value(at, by)
	case unsets:
		to.presence = absent
	case mayWrite:
		to.presence = perhaps
	}
	at = slices.Clone(at)
	for v := range at {
		if at[v].held != 0 && s.in(s.Tree.Node(at[v].held))&by.variables != 0 {
			at[v].held = 0
		}
	}
	each(by.variables, func(v int) { at[v] = to })
	return at
}

// value gives what is known of what an expression came to. One of a condition may be decided by
// what was known before it is written over that.
func (s *states) value(at state, by fact) slot {
	from := s.Tree.Node(by.of)
	of := slot{typ: s.native(by.of), presence: there}
	if s.in(from) == 0 || !s.writesOnly(from) {
		return of
	}
	if s.in(from)&(by.variables|s.loose) == 0 {
		of.held = by.of
	}
	if of.typ.Kind() == types.KindBool {
		s.depth = 0
		switch x := s.expr(by.of); {
		case len(s.holds(nil, at, x, true)) == 0:
			of.typ = s.arena.False()
		case len(s.holds(nil, at, x, false)) == 0:
			of.typ = s.arena.True()
		}
	}
	return of
}

func (s *states) assume(dst []state, at state, by fact) []state {
	switch x := s.expr(by.of); by.kind {
	case holds:
		return s.holds(dst, at, x, true)
	case holdsNot:
		return s.holds(dst, at, x, false)
	case isSet:
		return s.set(dst, at, x, true)
	case isUnset:
		return s.set(dst, at, x, false)
	case hasItems:
		return s.items(dst, at, x, true)
	case hasNone:
		return s.items(dst, at, x, false)
	case equals:
		return s.equal(dst, at, x, s.expr(by.with), true, true)
	case differs:
		return s.equal(dst, at, x, s.expr(by.with), true, false)
	case matches:
		return s.equal(dst, at, x, s.expr(by.with), false, true)
	case mismatches:
		return s.equal(dst, at, x, s.expr(by.with), false, false)
	}
	return append(dst, at)
}

func (s *states) expr(n ast.NodeID) ast.Expr { return ast.Narrow[ast.Expr](s.Tree.Node(n)) }

// variable gives the variable that an expression reads or was just assigned to.
func (s *states) variable(x ast.Expr) (int, bool) {
	if as, ok := ast.As[ast.Assign](x); ok && as.Op() == token.Equals {
		for v, name := range s.names {
			if as.Target().Kind() == ast.KindVariable && ast.VariableName(s.Text, ast.Narrow[ast.Variable](as.Target())) == name {
				return v, s.loose&(1<<v) == 0
			}
		}
		return 0, false
	}
	v, ok := s.read[x.ID()]
	return int(v), ok && s.loose&(1<<v) == 0
}

// typed gives the type of an expression in a state. The native type of a variable is that which it
// has if it is there.
func (s *states) typed(at state, x ast.Expr) types.Type {
	native := s.native(x.ID())
	v, ok := s.variable(x)
	if !ok {
		return native
	}
	switch at[v].presence {
	case absent:
		return s.arena.Null()
	case perhaps:
		if s.given&^s.gone&(1<<v) == 0 {
			native = s.arena.Union(native, s.arena.Null())
		}
	case there:
	}
	if at[v].typ.IsNil() {
		return native
	}
	return s.intersect(at[v].typ, native)
}

// becomes gives what is known of an expression a type, unless that has no value.
func (s *states) becomes(dst []state, at state, x ast.Expr, typ types.Type) []state {
	v, ok := s.variable(x)
	if ok && !at[v].not.IsNil() {
		typ = s.subtract(typ, at[v].not)
	}
	if typ.Kind() == types.KindNever {
		return dst
	}
	if ok {
		at = slices.Clone(at)
		at[v].typ = typ
	}
	return append(dst, at)
}

// differs tells of an expression that it is not one value.
func (s *states) differs(dst []state, at state, x ast.Expr, typ, value types.Type) []state {
	if v, ok := s.variable(x); ok {
		at = slices.Clone(at)
		if at[v].not.IsNil() {
			at[v].not = value
		} else {
			at[v].not = s.arena.Union(at[v].not, value)
		}
	}
	return s.becomes(dst, at, x, s.subtract(typ, value))
}

func (s *states) holds(dst []state, at state, x ast.Expr, truth bool) []state {
	if s.depth++; s.depth > maxWays*maxHeld {
		return append(dst, at)
	}
	switch x.Kind() {
	case ast.KindUnary:
		if n := ast.Narrow[ast.Unary](x); n.Op() == token.Bang {
			return s.holds(dst, at, n.Operand(), !truth)
		}
	case ast.KindBinary:
		n := ast.Narrow[ast.Binary](x)
		switch op := n.Op(); op {
		case token.IsIdentical, token.IsNotIdentical:
			return s.equal(dst, at, n.Left(), n.Right(), true, truth == (op == token.IsIdentical))
		case token.IsEqual, token.IsNotEqual:
			return s.equal(dst, at, n.Left(), n.Right(), false, truth == (op == token.IsEqual))
		}
		switch n.Op().Connective() {
		case token.BooleanAnd:
			return s.connected(dst, at, n, truth, true)
		case token.BooleanOr:
			return s.connected(dst, at, n, truth, false)
		}
	case ast.KindIsset:
		return s.isset(dst, at, ast.Narrow[ast.Isset](x).Vars(), truth)
	case ast.KindEmpty:
		if operand := ast.Narrow[ast.Empty](x).Operand(); s.plain(operand) {
			return s.holds(dst, at, operand, !truth)
		}
		return append(dst, at)
	case ast.KindInstanceOf:
		n := ast.Narrow[ast.InstanceOf](x)
		if class := s.class(n.Class()); !class.IsNil() {
			return s.is(dst, at, n.Operand(), class, truth)
		}
	case ast.KindCall:
		if of, is, ok := s.checks(ast.Narrow[ast.Call](x)); ok {
			return s.is(dst, at, of, is, truth)
		}
	}
	part := s.falsy
	if truth {
		part = s.truthy
	}
	from := len(dst)
	dst = s.becomes(dst, at, x, s.intersect(s.typed(at, x), part))
	if v, ok := s.variable(x); ok && len(dst) > from && at[v].held != 0 {
		return s.holds(dst[:from], dst[from], s.expr(at[v].held), truth)
	}
	return dst
}

func (s *states) plain(x ast.Expr) bool { return x.Kind() == ast.KindVariable }

// connected is for && when both is set, and for || otherwise.
func (s *states) connected(dst []state, at state, n ast.Binary, truth, both bool) []state {
	if truth != both {
		dst = s.holds(dst, at, n.Left(), truth)
	}
	for _, after := range s.holds(nil, at, n.Left(), both) {
		if len(dst) >= maxWays {
			return append(dst[:0], at)
		}
		dst = s.holds(dst, after, n.Right(), truth)
	}
	return dst
}

func (s *states) isset(dst []state, at state, vars ast.Nodes[ast.Expr], truth bool) []state {
	reached := []state{at}
	for _, x := range vars.All() {
		var further []state
		for _, one := range reached {
			if !truth {
				dst = s.set(dst, one, x, false)
			}
			further = s.set(further, one, x, true)
		}
		reached = further
	}
	if truth {
		return append(dst, reached...)
	}
	return dst
}

func (s *states) set(dst []state, at state, x ast.Expr, truth bool) []state {
	if _, ok := s.variable(x); !ok {
		return append(dst, at)
	}
	return s.is(dst, at, x, s.arena.Null(), !truth)
}

func (s *states) is(dst []state, at state, x ast.Expr, what types.Type, truth bool) []state {
	typ := s.typed(at, x)
	if truth {
		return s.becomes(dst, at, x, s.intersect(typ, what))
	}
	return s.becomes(dst, at, x, s.subtract(typ, what))
}

// items tells of what a foreach goes through, which only of an array says whether it has any.
func (s *states) items(dst []state, at state, x ast.Expr, some bool) []state {
	typ := s.typed(at, x)
	for atom := range typ.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindShape:
		default:
			return append(dst, at)
		}
	}
	part := s.falsy
	if some {
		part = s.truthy
	}
	return s.becomes(dst, at, x, s.intersect(typ, part))
}

func (s *states) equal(dst []state, at state, x, y ast.Expr, strict, truth bool) []state {
	typX, typY := s.typed(at, x), s.typed(at, y)
	if isBool(typX) && !isBool(typY) || isSingle(typX) && !isSingle(typY) {
		x, y, typX, typY = y, x, typY, typX
	}
	if isBool(typY) {
		same := truth == (typY.Kind() == types.KindTrue)
		switch {
		case !strict || onlyBool(typX):
			return s.holds(dst, at, x, same)
		case truth:
			for _, after := range s.holds(nil, at, x, same) {
				dst = s.is(dst, after, x, typY, true)
			}
			return dst
		}
	}
	if hasFloat(typX) && hasFloat(typY) {
		return append(dst, at)
	}
	switch {
	case !strict:
		return s.loosely(dst, at, x, typX, typY, truth)
	case truth:
		for _, after := range s.becomes(nil, at, x, s.intersect(typX, typY)) {
			dst = s.becomes(dst, after, y, s.intersect(typX, typY))
		}
		return dst
	case isSingle(typY):
		return s.differs(dst, at, x, typX, typY)
	}
	return append(dst, at)
}

// loosely is of ==, which finds a single value equal to others too.
func (s *states) loosely(dst []state, at state, x ast.Expr, typ, value types.Type, truth bool) []state {
	if !isSingle(value) {
		return append(dst, at)
	}
	if value.Kind() == types.KindNull {
		if truth {
			return s.becomes(dst, at, x, s.intersect(typ, s.falsy))
		}
		return s.differs(dst, at, x, typ, value)
	}
	with, scalar := value.ScalarValue()
	for atom := range typ.Atoms() {
		if one, ok := atom.ScalarValue(); ok && scalar {
			if same, known := consteval.LooselyEqual(one, with); known && same != truth {
				typ = s.subtract(typ, atom)
			}
		}
	}
	if !truth {
		return s.differs(dst, at, x, typ, value)
	}
	return s.becomes(dst, at, x, typ)
}

func isBool(t types.Type) bool { return t.Kind() == types.KindTrue || t.Kind() == types.KindFalse }

func onlyBool(t types.Type) bool { return isBool(t) || t.Kind() == types.KindBool }

func hasFloat(t types.Type) bool {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindFloat, types.KindFloatLit, types.KindMixed, types.KindScalar, types.KindNumeric:
			return true
		}
	}
	return false
}

// isSingle tells whether a type has one value, which === finds the same as itself.
func isSingle(t types.Type) bool {
	switch t.Kind() {
	case types.KindNull, types.KindTrue, types.KindFalse, types.KindIntLit, types.KindEnumCase, types.KindStringLit, types.KindClassStringLit:
		return true
	}
	return false
}

// class gives the type of the class that code names, but for those that depend on the call.
func (f *facts) class(x ast.Expr) types.Type {
	if n, ok := ast.As[ast.ConstFetch](x); ok {
		if named, ok := f.Names.Lookup(n.Name().ID()); ok {
			return f.arena.Named(named.Name, types.Exact)
		}
	}
	return types.Type{}
}

// checks gives what a function of PHP that tells of one type, such as is_int(), asks of which
// argument.
func (f *facts) checks(call ast.Call) (ast.Expr, types.Type, bool) {
	callees, args := f.Result.Callees(call.ID()), call.Args().Args()
	if len(callees) != 1 || callees[0].Class != token.TextNone || args.Len() != 1 || args.At(0).Unpack() {
		return ast.Expr{}, types.Type{}, false
	}
	fn, ok := f.Known.Function(callees[0].Name)
	if !ok || fn.File().Path() != builtins.Path || fn.NumAssertions() != 1 {
		return ast.Expr{}, types.Type{}, false
	}
	param, says := fn.Param(0), fn.Assertion(0)
	if param.Native().Kind() != types.KindMixed || says.Kind() != codex.AssertsIfTrue || says.Equality() || says.Negated() ||
		says.Member() != token.TextNone || says.Target() != param.Name() {
		return ast.Expr{}, types.Type{}, false
	}
	return args.At(0).Value(), f.arena.Import(says.Type()), true
}
