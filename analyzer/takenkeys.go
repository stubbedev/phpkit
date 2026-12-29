package analyzer

import "github.com/stubbedev/phpkit/types"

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
	o := v.overflows &^ takenFromDoubt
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
