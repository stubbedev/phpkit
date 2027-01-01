package naming

// Written is a name as far as the code tells it: all of it, or how it begins and ends.
type Written struct {
	Pattern
	Computed bool
	// Class tells that a computed one is the name of a class.
	Class bool
}

// Whole is a name that is known.
func Whole(text string) Written { return Written{Begins: text} }

// Then gives the name with another one behind it.
func (w Written) Then(next Written) Written {
	w.Class, next.Class = false, false
	switch {
	case !w.Computed:
		next.Begins = w.Begins + next.Begins
		return next
	case !next.Computed:
		w.Ends += next.Begins
	default:
		w.Ends = next.Ends
	}
	return w
}
