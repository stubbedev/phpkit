package types

// exactly builds a type without generalising any union: a union that holds more
// than its members says too much when it is what another type lacks.
func (a *Arena) exactly(build func() Type) Type {
	exact, copying := a.exact, a.copying
	a.exact, a.copying.depth = true, 0
	t := build()
	a.exact, a.copying = exact, copying
	return t
}

func (a *Arena) lacked(t Type) uint32 {
	if t.IsNil() {
		return 0
	}
	return uint32(a.exactly(func() Type { return a.Type(a.own(t)) }).id)
}
