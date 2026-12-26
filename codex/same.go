package codex

import (
	"reflect"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/types"
)

// DeclaresAs tells whether two scans found the same: the same declarations and the
// same facts of their bodies, wherever in the file they are.
func (f *File) DeclaresAs(other *File) bool {
	x, y := f.records(), other.records()
	return packed.Same(reflect.ValueOf(&x).Elem(), reflect.ValueOf(&y).Elem(), func(x, y reflect.Value) (same, known bool) {
		switch x.Type() {
		case reflect.TypeFor[text]():
			return f.str(*(*text)(x.Addr().UnsafePointer())) == other.str(*(*text)(y.Addr().UnsafePointer())), true
		case reflect.TypeFor[types.ID]():
			s, t := f.typ(types.ID(x.Uint())), other.typ(types.ID(y.Uint()))
			return s.IsNil() == t.IsNil() && (s.IsNil() || types.Equal(s, t)), true
		case reflect.TypeFor[ast.Span]():
			return true, true
		}
		return false, false
	})
}
