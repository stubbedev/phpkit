package csfixer

import "github.com/stubbedev/phpkit/format/internal/docs"

type phpdocNoDuplicateTypes struct{ onKind }

func (phpdocNoDuplicateTypes) fix(f *file) {
	f.changeDocTypes(docs.Type.Unique)
}
