package nette

import (
	"iter"

	"github.com/stubbedev/phpkit/plugins/extension"
)

// Service is what the configuration registers. With a Method, that of the Class makes it.
type Service struct{ Name, Class, Method string }

func (app *App) Services() iter.Seq[Service] {
	return extension.InOrder(app.services, func(name string, s service) Service { return Service{Name: name, Class: s.class, Method: s.method} })
}
