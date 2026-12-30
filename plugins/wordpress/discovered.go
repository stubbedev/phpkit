package wordpress

import (
	"iter"

	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

// Hook is an action or a filter whose call has a docblock. Argument is the type of the first argument there.
type Hook struct {
	Name     string
	Argument types.Type
}

func (s *App) Hooks() iter.Seq[Hook] {
	return extension.InOrder(s.hooks, func(name string, t types.Type) Hook { return Hook{Name: name, Argument: t} })
}
