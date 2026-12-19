package doctrine

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

func (r *resolver) PropertyType(dst *types.Arena, x analyzer.MemberAccess, declared types.Type) (types.Type, bool) {
	m, ok := r.entity(x.Class.Name())
	if !ok {
		return types.Type{}, false
	}
	col, ok := m.column(x.Name)
	if !ok || col.link != toMany || col.target == token.TextNone {
		return types.Type{}, false
	}
	if declared.IsNil() || declared.Kind() == types.KindMixed {
		return collectionOf(dst, classCollection, col.target), true
	}
	refined := false
	t := dst.Map(declared, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindNamed || atom.Len() > 0 || !r.cb.Extends(atom.Class(), classCollection) {
			return atom, false
		}
		refined = true
		return collectionOf(dst, atom.Class(), col.target), true
	})
	return t, refined
}

func collectionOf(dst *types.Arena, class, target string) types.Type {
	return dst.Named(class, types.Exact, dst.Int(), dst.Named(target, types.Exact))
}
