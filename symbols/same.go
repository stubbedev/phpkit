package symbols

import (
	"reflect"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/packed"
)

// DeclaresAs tells whether two versions of a file declare and include the same,
// wherever in the file they do.
func (t *Table) DeclaresAs(other *Table) bool {
	x, y := t.records(), other.records()
	return packed.Same(reflect.ValueOf(&x).Elem(), reflect.ValueOf(&y).Elem(), func(x, y reflect.Value) (same, known bool) {
		switch x.Type() {
		case reflect.TypeFor[text]():
			return t.str(*(*text)(x.Addr().UnsafePointer())) == other.str(*(*text)(y.Addr().UnsafePointer())), true
		case reflect.TypeFor[ast.Span]():
			return true, true
		}
		return false, false
	})
}
