package laravel

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	configDataCasts = "data.casts"
	configDataShown = "data.transformers"
	dataUsingMethod = "dataCastUsing"
	dataCast        = `Spatie\LaravelData\Casts\Cast`
	dataCastable    = `Spatie\LaravelData\Casts\Castable`
	dataTransformer = `Spatie\LaravelData\Transformers\Transformer`
)

// dataMethods are what laravel-data calls of a data class: all of some, one of others by what it is
// given, and those of the casts and transformers of its properties.
type dataMethods struct{ all, one, around, configured string }

var (
	dataMakes = dataMethods{all: dataHooks, one: dataPicks, around: dataCasts, configured: configDataCasts}
	dataShows = dataMethods{all: dataGiven, around: dataTransforms, configured: configDataShown}
)

// dataRuns runs the methods that laravel-data calls of the data classes of a call, and of those that
// their properties hold, which are only made and given where there is a value for them.
func (app *App) dataRuns(in calling.Reading, at ast.Span, classes []string, runs dataMethods, found *calling.Found) {
	seen := map[string]struct{}{}
	one := func(k codex.Class) {
		for _, method := range each(runs.around).Of(k) {
			found.Run(calling.Call{Kind: calling.Validation, Runs: calling.Target{Class: k.Name(), Method: method}, At: at, Certainty: calling.Possible})
		}
	}
	beside := func(k codex.Class) {
		one(k)
		for _, class := range usedBy(k, dataUsingMethod) {
			if by, ok := in.Class(class); ok {
				one(by)
			}
			heirs, _ := in.Declared.Subtypes(class)
			for _, by := range heirs {
				one(by)
			}
		}
	}
	var run func(classes []string, certainty calling.Certainty)
	run = func(classes []string, certainty calling.Certainty) {
		for _, class := range classes {
			k, ok := in.Class(class)
			if !ok {
				continue
			}
			if !k.Extends(dataClass) {
				beside(k)
				continue
			}
			if _, again := seen[k.Name()]; again {
				continue
			}
			seen[k.Name()] = struct{}{}
			for _, method := range each(runs.all).Of(k) {
				found.Run(calling.Call{Kind: calling.Validation, Runs: calling.Target{Class: k.Name(), Method: method}, At: at, Certainty: certainty})
			}
			for _, method := range each(runs.one).Of(k) {
				if look, _ := k.Method(method); look.Visibility() != symbols.Public {
					continue
				}
				found.Run(calling.Call{Kind: calling.Validation, Runs: calling.Target{Class: k.Name(), Method: method}, At: at, Certainty: calling.Possible})
			}
			for look := range k.Members() {
				m := look.Member()
				if m.Kind() != symbols.Property {
					continue
				}
				held := classesWithin(m.DocType(), classesWithin(m.Type(), nil))
				run(held, calling.Possible)
				for _, class := range app.dataConfigured(in, runs.configured, held) {
					run([]string{class}, calling.Possible)
				}
				for a := range m.Attributes() {
					for arg := range a.Args().Elems() {
						class, _ := arg.Value().StringValue()
						run([]string{class}, calling.Possible)
					}
				}
			}
		}
	}
	run(classes, calling.Certain)
}

// dataConfigured gives the casts or transformers that the configuration has for some classes, and those
// that it has for all.
func (app *App) dataConfigured(in calling.Reading, key string, classes []string) (by []string) {
	for _, item := range app.config(key).Items().All() {
		class, ok := item.Value.Text()
		if !ok {
			continue
		}
		of, keyed := item.Key.Text()
		if !keyed || slices.ContainsFunc(classes, func(class string) bool { return in.Below(class, of) }) {
			by = append(by, class)
		}
	}
	return by
}

// dataMade runs what makes the data classes of a call. That of a class that is not known may be any.
func (app *App) dataMade(in calling.Reading, c calling.Called, found *calling.Found) {
	makes := dataMakes
	if c.Name == dataCollects {
		makes.one += space + dataCollects + calling.Any
	}
	app.dataRuns(in, c.At, c.Held, makes, found)
	if c.Kind() == ast.KindStaticCall {
		openData(c, found)
	}
}

// dataGiven runs what makes the data class of a parameter that a container fills.
func (app *App) dataGiven(in calling.Reading, p ast.Param, found *calling.Found) {
	t := p.Type()
	if nullable, ok := ast.As[ast.NullableType](t); ok {
		t = nullable.Inner()
	}
	if class, ok := in.TypeName(t); ok {
		app.dataOf(in, class, p.Span(), found)
	}
}

func (app *App) dataOf(in calling.Reading, class string, at ast.Span, found *calling.Found) {
	if class != token.TextNone && in.Below(class, dataClass) {
		app.dataRuns(in, at, []string{class}, dataMakes, found)
	}
}

func openData(c calling.Called, found *calling.Found) {
	if c.Open {
		for _, class := range [...]string{dataClass, dataCast, dataCastable, dataTransformer} {
			found.Miss(calling.Gap{Kind: calling.Validation, At: c.At, Why: analyzer.UnknownName, Class: class})
		}
	}
}

// usedBy gives the classes that a castable has as its casts: the class that the method returns or names.
func usedBy(k codex.Class, method string) (classes []string) {
	look, ok := k.Method(method)
	if !ok || look.Declaring().Name() == token.TextNone {
		return nil
	}
	for atom := range look.Member().Type().Atoms() {
		switch atom.Kind() {
		case types.KindNamed:
			classes = append(classes, atom.Class())
		case types.KindClassString:
			classes = append(classes, classesWithin(atom.Value(), nil)...)
		}
	}
	return classes
}
