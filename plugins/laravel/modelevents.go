package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	dispatchesEvents = "dispatchesEvents"
	touchesProperty  = "touches"
	modelEventStart  = "eloquent."
	modelEventOf     = ": "
	firesModelEvent  = "fireModelEvent"
	eventsThatTouch  = "saved deleted"
	eventsOfTouched  = "saving saved updating updated"
)

func mayNameModelEvents(_, src string) bool {
	return strings.Contains(src, dispatchesEvents) || strings.Contains(src, touchesProperty) || strings.Contains(src, modelEventStart) || strings.Contains(src, firesModelEvent)
}

// modelEventsNamed registers what the events of a model lead to by its properties and by their names, as
// 'eloquent.deleted: App\Models\Post', and runs those that a model fires itself.
func modelEventsNamed(in calling.Reading, found *calling.Found) {
	for _, call := range slices.Clone(found.Calls) {
		name, ok := strings.CutPrefix(call.On.Name, modelEventStart)
		if call.Kind != calling.Event || !ok {
			continue
		}
		event, model, _ := strings.Cut(name, modelEventOf)
		if strings.Contains(model, calling.Any) || model == token.TextNone {
			model = classModel
		}
		call.Kind, call.On = calling.Model, calling.Subject{Class: model, Name: event}
		found.Run(call)
	}
	for class := range in.Scan.Classes() {
		if k, ok := in.Class(class.Name()); ok && k.Extends(classModel) {
			dispatched(k, class.NameSpan(), found)
			touched(in, k, class.NameSpan(), found)
		}
	}
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		if c, ok := in.Written(n); ok && c.Name == firesModelEvent && c.Kind() != ast.KindCall {
			c, _ = in.Call(n)
			fired(in, c, found)
		}
		return true
	})
}

// dispatched leads from the events of a model to those that it dispatches in their place.
func dispatched(k codex.Class, at ast.Span, found *calling.Found) {
	look, ok := k.Property(dispatchesEvents)
	if !ok {
		return
	}
	for item := range look.Member().Value().Elems() {
		event, isName := item.Key().StringValue()
		class, isClass := item.Value().StringValue()
		if !isName || !isClass {
			continue
		}
		on := calling.Subject{Class: k.Name(), Name: event}
		found.Run(calling.Call{Kind: calling.Model, On: on, Runs: calling.Target{Class: class, Method: token.TextConstructor, IfAny: true}, At: at, Itself: true})
		found.Run(calling.Call{Kind: calling.Model, On: on, At: at, Itself: true, Leads: &calling.Trigger{Kind: calling.Event, On: calling.Subject{Class: class}}})
	}
}

// touched leads from a model that is saved or deleted to those that it touches, by their relations.
func touched(in calling.Reading, k codex.Class, at ast.Span, found *calling.Found) {
	look, ok := k.Property(touchesProperty)
	if !ok {
		return
	}
	for item := range look.Member().Value().Elems() {
		name, _ := item.Value().StringValue()
		relation, ok := k.Method(name)
		if !ok {
			continue
		}
		for _, event := range list(eventsThatTouch) {
			on := calling.Subject{Class: k.Name(), Name: event}
			found.Run(calling.Call{Kind: calling.Model, On: on, Runs: calling.Target{Class: k.Name(), Method: relation.Name()}, At: at, Itself: true})
			for _, related := range modelsOf(in, relatedBy(relation)) {
				for _, touches := range list(eventsOfTouched) {
					found.Run(calling.Call{Kind: calling.Model, On: on, At: at, Itself: true, Leads: &calling.Trigger{Kind: calling.Model, On: calling.Subject{Class: related.Name(), Name: touches}}})
				}
			}
		}
	}
}

// relatedBy gives the classes that a relation is of: the first type that it takes, as the next is the model
// that has it.
func relatedBy(relation codex.Lookup) (classes []string) {
	for atom := range relation.Member().Type().Atoms() {
		for related := range atom.Elems() {
			if related.Kind() == types.KindNamed {
				classes = append(classes, related.Class())
			}
			break
		}
	}
	return classes
}

// fired runs what observes an event that a model fires, which may be one of its own.
func fired(in calling.Reading, c calling.Called, found *calling.Found) {
	x, ok := in.Argument(c, 0)
	if !ok {
		return
	}
	name, ok := in.File.Text(x)
	for _, class := range c.Classes {
		found.Trigger(calling.Trigger{Kind: calling.Model, On: calling.Subject{Class: class, Name: name, Open: !ok}, At: c.At})
	}
	if !ok || slices.Contains(list(modelEvents), name) {
		return
	}
	classes, _ := in.Declared.Having(name)
	for _, k := range classes {
		if look, ok := k.Method(name); ok && look.Member().Kind() == symbols.Method && !k.Extends(classModel) {
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: name}, At: c.At, Certainty: calling.ByName})
		}
	}
}
