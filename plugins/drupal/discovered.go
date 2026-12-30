package drupal

import (
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/plugins/extension"
)

// Service is what the container gives for an id. Without a Class, a method of the FactoryClass or of the
// FactoryService makes it.
type Service struct {
	ID, Class                                   string
	FactoryClass, FactoryService, FactoryMethod string
}

// EntityType is a class that is a type of content or, with Config, of configuration. A handler is empty when
// there is none.
type EntityType struct {
	ID, Class                                 string
	Config                                    bool
	Storage, Access, ViewBuilder, ListBuilder string
}

// HookMethod is a method with the attribute Hook.
type HookMethod struct{ Class, Method string }

func (s *App) Services() iter.Seq[Service] {
	return extension.InOrder(s.services, func(id string, of service) Service {
		return Service{ID: id, Class: of.class, FactoryClass: of.factory.class, FactoryService: of.factory.service, FactoryMethod: of.factory.method}
	})
}

// EntityTypes gives the types of entities in the order of their ids.
func (s *App) EntityTypes() iter.Seq[EntityType] {
	declared := slices.SortedStableFunc(slices.Values(s.entities), func(a, b entityType) int { return strings.Compare(a.id, b.id) })
	return func(yield func(EntityType) bool) {
		for _, e := range declared {
			if !yield(EntityType{
				ID: e.id, Class: e.class, Config: e.kind == configEntity,
				Storage: e.handlers[storageHandler], Access: e.handlers[accessHandler],
				ViewBuilder: e.handlers[viewBuilderHandler], ListBuilder: e.handlers[listBuilderHandler],
			}) {
				return
			}
		}
	}
}

// Hooks gives the names of the documented hooks that have no variable part.
func (s *App) Hooks() iter.Seq[string] { return slices.Values(slices.Sorted(maps.Keys(s.hooks.exact))) }

// ImplementsHook tells whether Drupal calls a function for a hook, going by its name.
func (s *App) ImplementsHook(function string) bool { return s.hooks.implements(function) }

func (s *App) HookMethods() iter.Seq[HookMethod] {
	return extension.InOrder(s.hooks.methods, func(_ string, m HookMethod) HookMethod { return m })
}
