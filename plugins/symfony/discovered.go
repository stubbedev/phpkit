package symfony

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

// Service is what the container gives for an id. An alias has the class of what it stands for.
// Private is told by a compiled container only: without one it is false for all.
type Service struct {
	ID, Class string
	Private   bool
}

type Parameter struct {
	Name string
	Type types.Type
}

type InputKind uint8

const (
	InputArgument InputKind = iota
	InputOption
)

// Input is an argument or an option of a command. Default is nil when it has none that is known.
type Input struct {
	Name    string
	Kind    InputKind
	Default types.Type
}

// Command is a class that defines the input of a console command. Complete tells whether Inputs
// are all that it defines.
type Command struct {
	Class    string
	Inputs   []Input
	Complete bool
}

// Form is a form type with the class of its data.
type Form struct{ Class, Data string }

// Handler is a method that handles messages. Without a Method it is __invoke, and without a Message the type of
// the parameter tells which.
type Handler struct{ Class, Method, Message string }

func (app *App) Services() iter.Seq[Service] {
	return extension.InOrder(app.services, func(id, class string) Service {
		_, private := app.private[id]
		return Service{ID: id, Class: class, Private: private}
	})
}

func (app *App) Parameters() iter.Seq[Parameter] {
	return extension.InOrder(app.parameters, func(name string, value types.Type) Parameter { return Parameter{Name: name, Type: value} })
}

func (app *App) Commands() iter.Seq[Command] {
	commands := map[string]Command{}
	for _, c := range app.commands {
		of, seen := commands[c.class]
		of.Class, of.Complete = c.class, c.definition.complete && (of.Complete || !seen)
		for _, in := range c.definition.inputs {
			of.Inputs = append(of.Inputs, Input{Name: in.name, Kind: in.kind, Default: in.value})
		}
		commands[c.class] = of
	}
	return extension.InOrder(commands, func(_ string, c Command) Command { return c })
}

func (app *App) Forms() iter.Seq[Form] {
	return extension.InOrder(app.forms, func(_ string, form Form) Form { return form })
}

func (app *App) Handlers() iter.Seq[Handler] {
	return slices.Values(slices.SortedFunc(slices.Values(app.handlers), func(a, b Handler) int {
		return cmp.Or(strings.Compare(a.Class, b.Class), strings.Compare(a.Method, b.Method), strings.Compare(a.Message, b.Message))
	}))
}
