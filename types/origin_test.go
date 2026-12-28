package types_test

import (
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	originCases = "origins.txt"

	errOrigin      = "%s: step %d gives origin %v, %v; want %v"
	errOriginEqual = "%s: with origin %v is not equal to the callable without it"
	errOriginUnion = "%s: union with and without origin %v is %s"
	errOriginPlain = "%s: without origin gives %v"
)

func withOrigin(a *types.Arena, callable types.Type, origin types.CallableOrigin) types.Type {
	return a.Callable(types.CallableSpec{
		Form: callable.Form(), Signature: true, Templates: slices.Collect(callable.Templates()),
		Params: slices.Collect(callable.Elems()), Return: callable.Return(), Origin: origin,
	})
}

func TestCallableOrigin(t *testing.T) {
	a, other := types.NewArena(), types.NewArena()
	for _, c := range casefile.Fixed(t, originCases, 3) {
		plain := mustConvert(t, a, c[0])
		want := types.CallableOrigin{Class: c[1], Function: c[2]}
		made := withOrigin(a, plain, want)
		if !types.Equal(made, plain) || types.Compare(made, plain) != 0 {
			t.Errorf(errOriginEqual, c[0], want)
		}
		for _, u := range [...]types.Type{a.Union(made, plain), a.Union(plain, made)} {
			if _, named := u.Origin(); named || u.NumAtoms() != 1 {
				t.Errorf(errOriginUnion, c[0], want, u)
			}
		}
		bind := func(atom types.Type) (types.Type, bool) {
			return a.Int(), atom.Kind() == types.KindTemplate && atom.Name() == boundTemplate
		}
		same := func(t types.Type) types.Type { return t }
		for step, got := range [...]types.Type{made, other.Import(made), a.Map(made, bind), other.Map(made, bind), a.MapSignature(made, same, same)} {
			if origin, ok := got.Origin(); !ok || origin != want {
				t.Errorf(errOrigin, c[0], step, origin, ok, want)
			}
		}
		if origin, ok := plain.Origin(); ok {
			t.Errorf(errOriginPlain, c[0], origin)
		}
	}
}
