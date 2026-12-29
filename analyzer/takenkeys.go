package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

// keyTested tells what a test made of a string that was a key and may have been an integer. Where
// an integer that was taken from it meets the string again, the string tells of it as before.
func keyTested(before, left types.Type) overflow {
	switch {
	case holdsInt(left) && !holdsInt(before):
		return takenFromKey
	case holdsKeyText(left) && !holdsInt(left):
		return leftOfKey
	}
	return inRange
}

// beforeTest gives the one of two values from which a test took the other. The test opens a
// condition, and tells nothing of the value behind it.
func (v valued) beforeTest(other valued) (valued, bool) {
	taken := v.overflows&takenFromDoubt != 0
	if !v.doubted || !other.doubted || taken == (other.overflows&takenFromDoubt != 0) {
		return valued{}, false
	}
	if taken {
		return other, true
	}
	return v, true
}

// gathered gives what a value may be beside its type, to be put together with that of others.
func (v valued) gathered() overflow {
	o := v.overflows &^ (takenFromDoubt | keyedByTaken)
	if o&takenFromKey == 0 && holdsInt(v.typ) {
		o |= integerOfItsOwn
	}
	return o
}

// met gives what is left of the notes of values that were put together, and whether the integers
// among them are all told of by a string.
func (o overflow) met() (left overflow, told bool) {
	if o&integerOfItsOwn != 0 {
		return o &^ (integerOfItsOwn | takenFromKey), false
	}
	if o&takenFromKey != 0 && o&(readAsKey|leftOfKey) != 0 {
		return o&^testedKey | readAsKey, true
	}
	return o, false
}

// gatheredFrom notes on a value what was gathered from those that it is put together from.
func (a *Analyzer) gatheredFrom(v valued, notes overflow) valued {
	left, told := notes.met()
	if told {
		text := a.onlyText(v.typ)
		if v.certain() {
			v.native = text
		}
		v.typ = text
	}
	return v.overflowing(left)
}

func (a *Analyzer) onlyText(t types.Type) types.Type {
	if !holdsInt(t) || !holdsKeyText(t) {
		return t
	}
	return a.filter(t, func(atom types.Type) bool { return !isInt(atom) })
}

// joinedKeys combines two values of which one has an integer that a test took from a key.
func (v valued) joinedKeys(other valued, combine func(x, y types.Type) types.Type) (joined valued, notes overflow) {
	notes, told := (v.gathered() | other.gathered()).met()
	if !told {
		return normalized(combine(v.typ, other.typ), combinedKnown(v.native, other.native, combine)), notes
	}
	toldBy := func(x, y types.Type) types.Type { return combinedTold(x, y, combine) }
	return normalized(toldBy(v.typ, other.typ), combinedKnown(v.native, other.native, toldBy)), notes
}

// combinedKnown combines two native types, unless one is not known.
func combinedKnown(x, y types.Type, combine func(x, y types.Type) types.Type) types.Type {
	if x.IsNil() || y.IsNil() {
		return types.Type{}
	}
	return combine(x, y)
}

func combinedTold(x, y types.Type, combine func(x, y types.Type) types.Type) types.Type {
	switch {
	case holdsKeyText(x) && !holdsInt(x):
		return combinedText(x, y, func(text, atom types.Type) types.Type { return combine(text, atom) })
	case holdsKeyText(y) && !holdsInt(y):
		return combinedText(y, x, func(text, atom types.Type) types.Type { return combine(atom, text) })
	}
	return combine(x, y)
}

func combinedText(text, other types.Type, combine func(text, atom types.Type) types.Type) types.Type {
	for atom := range other.Atoms() {
		if !isInt(atom) {
			text = combine(text, atom)
		}
	}
	return text
}

// keyAmong gives a key as the text that it is one of, where a test took it as an integer from such
// a key and the array is told to have no others.
func (a *Analyzer) keyAmong(key valued, array types.Type) valued {
	if key.overflows&takenFromKey == 0 || array.IsNil() || !a.allOf(array, isArray) {
		return key
	}
	among, _ := a.iterate(array)
	if !onlyKeyText(among) {
		return key
	}
	return normalized(among, key.native).overflowing(readAsKey)
}

// together combines two values of one place as with does, and the keys of the arrays that they
// are too: the integers that a test took from the keys of an array are the text of those keys
// again where they meet it.
func (a *Analyzer) together(x, y valued, combine func(x, y types.Type) types.Type) valued {
	if !x.keyedAlikeBy(y) {
		return x.with(y, combine)
	}
	x, y = a.toldKeysBy(x, y), a.toldKeysBy(y, x)
	keyed := (x.overflows | y.overflows) & keyedByTaken
	if x.hasKeysOfItsOwn() || y.hasKeysOfItsOwn() {
		keyed = inRange
	}
	joined := x.with(y, combine)
	return joined.overflowing(joined.overflows | keyed)
}

// keyedAlikeBy tells whether the keys of two arrays may differ for PHP in no more than what a test
// told of them, so that neither array tells what else holds.
func (v valued) keyedAlikeBy(other valued) bool {
	return (v.overflows|other.overflows)&keyedByTaken != 0
}

// toldKeysBy gives an array that has integers from tested keys with the keys of another, where those
// are all text.
func (a *Analyzer) toldKeysBy(v, other valued) valued {
	if v.overflows&keyedByTaken == 0 {
		return v
	}
	key, _ := a.iterate(other.typ)
	return a.withTextKeys(v, key)
}

func (a *Analyzer) withTextKeys(v valued, text types.Type) valued {
	if !onlyKeyText(text) {
		return v
	}
	keyed := a.arena.Map(v.typ, func(atom types.Type) (types.Type, bool) {
		if !atomKeyedByInteger(atom) {
			return atom, true
		}
		key := a.arena.Union(a.filter(atom.Key(), func(key types.Type) bool { return !isInt(key) }), text)
		if atom.Kind() == types.KindArray {
			return a.arena.Array(key, atom.Value(), sizeOf(atom.NonEmpty())), true
		}
		spec := atom.Spec()
		spec.RestKey = key
		return a.arena.Shape(spec), true
	})
	if v.certain() {
		v.native = keyed
	}
	v.typ = keyed
	return v.overflowing(v.overflows &^ keyedByTaken)
}

// keyedInLiteral tells whether all integers among the keys that an array is written with are taken
// from others.
func (a *Analyzer) keyedInLiteral(array ast.Array, mark int) overflow {
	for _, item := range array.Items().All() {
		if item.IsNil() || item.Key().IsNil() || item.Key().Kind() == ast.KindLiteral {
			return inRange
		}
	}
	keys, evaluated := inRange, a.evaluationsInTurn(mark)
	for _, item := range array.Items().All() {
		key, _ := evaluated(item.Key())
		keys |= key.gathered()
	}
	if keys&(takenFromKey|integerOfItsOwn) != takenFromKey {
		return inRange
	}
	return keyedByTaken
}

// keyedFor gives an array as a key is to be written to it, and whether all integers among its keys
// are then taken from others.
func (a *Analyzer) keyedFor(array, key valued) (valued, overflow) {
	if (array.overflows&keyedByTaken|key.overflows&takenFromKey) == 0 || key.typ.IsNil() {
		return array, inRange
	}
	if array.overflows&keyedByTaken != 0 {
		array = a.withTextKeys(array, key.typ)
	}
	if array.hasKeysOfItsOwn() || holdsInt(key.typ) && key.overflows&takenFromKey == 0 {
		return array, inRange
	}
	return array, keyedByTaken
}

// hasKeysOfItsOwn tells of an array whose keys may be integers that no test took from others.
func (v valued) hasKeysOfItsOwn() bool {
	if v.overflows&keyedByTaken != 0 {
		return false
	}
	for atom := range v.typ.Atoms() {
		if atom.Kind() == types.KindList || atomKeyedByInteger(atom) || hasIntegerItem(atom) {
			return true
		}
	}
	return false
}

func hasIntegerItem(atom types.Type) bool {
	if atom.Kind() != types.KindShape {
		return false
	}
	for item := range atom.Elems() {
		if isInt(item.Key()) {
			return true
		}
	}
	return false
}

func keyedByInteger(t types.Type) bool {
	for atom := range t.Atoms() {
		if atomKeyedByInteger(atom) {
			return true
		}
	}
	return false
}

// atomKeyedByInteger tells of an array with any number of items under integers.
func atomKeyedByInteger(atom types.Type) bool {
	return (atom.Kind() == types.KindArray || atom.Kind() == types.KindShape) && holdsInt(atom.Key())
}
