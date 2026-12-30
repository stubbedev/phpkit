package laravel

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// impliedCall finds what a call runs by the names it is given.
type impliedCall func(app *App, in calling.Reading, c calling.Called, found *calling.Found)

// impliedCalls are those by the name of the method or function in lower case.
var impliedCalls = func() map[string][]impliedCall {
	calls := map[string][]impliedCall{}
	add := func(names string, call impliedCall) {
		for _, name := range list(names) {
			name = token.ToLowerASCII(name)
			calls[name] = append(calls[name], call)
		}
	}
	add(relationCalls, func(_ *App, in calling.Reading, c calling.Called, found *calling.Found) { relationsNamed(in, c, found) })
	add(requestDefines, func(_ *App, in calling.Reading, c calling.Called, found *calling.Found) { requests(in, c, found) })
	add(fills, (*App).attributesFilled)
	add(serializes+space+serializers, (*App).serialized)
	add(serializers+space+responses, func(_ *App, in calling.Reading, c calling.Called, found *calling.Found) {
		if x, ok := in.Argument(c, 0); ok {
			answers(in, x, found)
		}
	})
	add(factoryStarts, (*App).definitionFilled)
	add(aborts, func(_ *App, _ calling.Reading, c calling.Called, found *calling.Found) {
		found.Trigger(calling.Trigger{Kind: calling.Error, On: calling.Subject{Class: throwable}, At: c.At})
	})
	add(ruleTakers, func(_ *App, in calling.Reading, c calling.Called, found *calling.Found) {
		for _, arg := range c.Args.Args().All() {
			rulesNamed(in, arg.Node(), found)
		}
	})
	return calls
}()

// implied finds what the calls of a file and the answers of its controllers run.
func (app *App) implied(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
			c, ok := in.Written(n)
			if !ok {
				return true
			}
			name := token.ToLowerASCII(c.Name)
			finders := impliedCalls[name]
			related, of := factoryRelation(c.Name)
			if len(finders) == 0 && !of {
				return true
			}
			c, _ = in.Call(n)
			for _, find := range finders {
				find(app, in, c, found)
			}
			if of {
				factoryRelates(in, c, related, found)
			}
		case ast.KindReturn:
			if class, _ := in.Scan.Around(n.Span().Start); class != (codex.ClassLike{}) && strings.Contains(class.Name(), controllersPart) {
				answers(in, ast.Narrow[ast.Return](n).Value(), found)
			}
		case ast.KindMethod:
			if m := ast.Narrow[ast.Method](n); token.EqualFoldASCII(m.Name().Span().Text(in.Src), rulesMethod) {
				rulesNamed(in, m.Body().Node(), found)
			}
		}
		return true
	})
}

// answers runs what makes a response of a value.
func answers(in calling.Reading, x ast.Expr, found *calling.Found) {
	if x.IsNil() {
		return
	}
	for atom := range in.TypeOf(x.ID()).Atoms() {
		if atom.Kind() != types.KindNamed {
			continue
		}
		k, ok := in.Class(atom.Class())
		if !ok {
			continue
		}
		for _, method := range first(answersWith).Of(k) {
			found.Run(calling.Call{Kind: calling.Response, Runs: calling.Target{Class: k.Name(), Method: method}, At: x.Span(), Certainty: calling.Possible})
		}
	}
}

// ruleName gives the one name of a rule that may be written as dependent_rule and as dependentRule.
func ruleName(name string) string {
	return strings.ReplaceAll(token.ToLowerASCII(name), ruleWordMark, token.TextNone)
}

// rulesNamed asks for each rule in the strings of code, as 'required|uppercase_name:3'.
func rulesNamed(in calling.Reading, n ast.Node, found *calling.Found) {
	if n.IsNil() {
		return
	}
	ast.Walk(n, func(n ast.Node) bool {
		literal, ok := ast.As[ast.Literal](n)
		if !ok {
			return true
		}
		if text, ok := in.File.Text(literal.Expr()); ok {
			for rule := range strings.SplitSeq(text, ruleMark) {
				if name := ruleName(beforeColon(rule)); name != token.TextNone {
					found.Trigger(calling.Trigger{Kind: calling.Validation, On: calling.Subject{Name: name}, At: n.Span()})
				}
			}
		}
		return true
	})
}

// models gives the models among some classes.
func modelsOf(in calling.Reading, classes []string) (models []codex.Class) {
	for _, class := range classes {
		if k, ok := in.Class(class); ok && k.Extends(classModel) {
			models = append(models, k)
		}
	}
	return models
}

// serialized runs the accessors and casts of the models that a call turns into plain values. Which
// of them that has depends on what was read and hidden.
func (app *App) serialized(in calling.Reading, c calling.Called, found *calling.Found) {
	classes := c.Held
	if c.Kind() == ast.KindCall {
		classes = nil
		if x, ok := in.Argument(c, 0); ok {
			for _, h := range in.Handlers(x) {
				if h.Form == calling.IsClass {
					classes = append(classes, h.Target.Class)
				}
			}
		}
	}
	for _, k := range modelsOf(in, classes) {
		app.allAttributes(in, k, each(serializeCasts), c.At, found, func(name string) bool {
			return strings.HasPrefix(name, accessorStart) && strings.HasSuffix(name, attributeEnd)
		})
	}
}

// allAttributes runs what may stand behind any attribute of a model: the methods of the old form
// that are of the kind, those that give an Attribute and the casts.
func (app *App) allAttributes(in calling.Reading, k codex.Class, casts calling.Methods, at ast.Span, found *calling.Found, is func(name string) bool) {
	run := func(class, method string) {
		found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: class, Method: method}, At: at, Certainty: calling.Possible})
	}
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || m.Origin() != codex.Declared || look.Declaring().Name() == classModel {
			continue
		}
		if t := m.Type(); is(look.Name()) || t.Kind() == types.KindNamed && in.Below(t.Class(), classAttribute) {
			run(k.Name(), look.Name())
		}
	}
	for _, cast := range app.castsOf(k) {
		if by, ok := in.Class(beforeColon(cast)); ok {
			for _, method := range casts.Of(by) {
				run(by.Name(), method)
			}
		}
	}
}

// castsOf gives the casts of all attributes of a model.
func (app *App) castsOf(k codex.Class) (all []string) {
	for _, name := range append([]string{k.Name()}, ancestors(k)...) {
		m := app.models[strings.ToLower(name)]
		for _, casts := range [...]map[string]string{m.MethodCasts.Casts, m.FirstReturnedCasts.Casts, m.Casts} {
			for _, cast := range casts {
				all = append(all, cast)
			}
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// attributesFilled finds the mutators and casts of the attributes that a call gives a model by name.
func (app *App) attributesFilled(in calling.Reading, c calling.Called, found *calling.Found) {
	hidden := app.hidden()
	for _, k := range modelsOf(in, c.Held) {
		for _, arg := range c.Args.Args().All() {
			x := arg.Value()
			if app.fills(in, k, hidden, x, found) || isKnownText(in, x) {
				continue
			}
			app.allAttributes(in, k, each(castWrites), c.At, found, func(name string) bool {
				return strings.HasPrefix(name, mutatorStart) && strings.HasSuffix(name, attributeEnd)
			})
		}
	}
}

func isKnownText(in calling.Reading, x ast.Expr) bool {
	for atom := range in.TypeOf(x.ID()).Atoms() {
		switch atom.Kind() {
		case types.KindMixed, types.KindArray, types.KindString:
			return false
		}
	}
	return true
}

// fills runs what the attributes that an argument names have behind them, and tells whether it
// names them all.
func (app *App) fills(in calling.Reading, k codex.Class, hidden calling.Hidden, x ast.Expr, found *calling.Found) bool {
	if _, ok := ast.As[ast.Array](x); !ok {
		if _, ok := in.File.Text(x); !ok {
			return false
		}
	}
	for name, at := range attributesOf(in, x) {
		in.Writes(k, hidden, name, at, found)
	}
	return true
}

// attributesOf gives the attributes that an argument names: the keys of an array, or a string.
func attributesOf(in calling.Reading, x ast.Expr) iter.Seq2[string, ast.Span] {
	return func(yield func(string, ast.Span) bool) {
		array, ok := ast.As[ast.Array](x)
		if !ok {
			if text, ok := in.File.Text(x); ok {
				yield(text, x.Span())
			}
			return
		}
		for _, item := range array.Items().All() {
			if item.IsNil() || item.Key().IsNil() {
				continue
			}
			if text, ok := in.File.Text(item.Key()); ok && !yield(text, item.Span()) {
				return
			}
		}
	}
}

// definitionFilled runs the mutators of the model that a factory makes, and what a model runs since
// it is made.
func (app *App) definitionFilled(in calling.Reading, c calling.Called, found *calling.Found) {
	if _, ok := in.IsOf(c, []string{classFactory}); !ok || c.Open {
		return
	}
	for _, k := range modelsOf(in, c.Held) {
		app.allAttributes(in, k, each(castWrites), c.At, found, func(name string) bool {
			return strings.HasPrefix(name, mutatorStart) && strings.HasSuffix(name, attributeEnd)
		})
		for _, method := range each(modelBoots).Of(k) {
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: method}, At: c.At})
		}
	}
}

// factoryRelation gives the relation in the name of hasComments() and forAuthor(). It is none for
// has() and for(), which are told the relation.
func factoryRelation(name string) (relation string, ok bool) {
	for _, start := range [...]string{factoryHas, factoryFor} {
		if rest, ok := strings.CutPrefix(name, start); ok && (rest == token.TextNone || token.IsUpperASCII(rest[0])) {
			return recased(rest, token.LowerASCII), true
		}
	}
	return token.TextNone, false
}

// factoryRelates runs the relation of a model that a call of its factory fills.
func factoryRelates(in calling.Reading, c calling.Called, relation string, found *calling.Found) {
	if _, ok := in.IsOf(c, []string{classFactory}); !ok || c.Open {
		return
	}
	if relation != token.TextNone {
		relationPath(in, c.Held, relation, c.At, found)
		return
	}
	if x, ok := in.Argument(c, c.Args.Args().Len()-1); ok {
		if text, ok := in.File.Text(x); ok {
			relationPath(in, c.Held, text, c.At, found)
			return
		}
	}
	anyRelation(in, c.Held, c.At, found)
}

// anyRelation runs each relation of some models, where nothing tells which one a call names.
func anyRelation(in calling.Reading, classes []string, at ast.Span, found *calling.Found) {
	for _, k := range modelsOf(in, classes) {
		for look := range k.Members() {
			if m := look.Member(); m.Kind() == symbols.Method && m.Type().Kind() == types.KindNamed && in.Below(m.Type().Class(), classRelation) && look.Declaring().Name() != classModel {
				found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: at, Certainty: calling.Possible})
			}
		}
	}
}

// relationsNamed finds the relations of a model that a query names in strings, as 'author.posts'.
func relationsNamed(in calling.Reading, c calling.Called, found *calling.Found) {
	if _, ok := in.IsOf(c, relationOwners); !ok {
		return
	}
	for _, arg := range c.Args.Args().All() {
		relationPaths(in, c.Held, arg.Value(), found)
	}
}

var relationOwners = []string{classModel, classEloquentBuilder, classRelation, classEloquentCollect}

func relationPaths(in calling.Reading, models []string, x ast.Expr, found *calling.Found) {
	if array, ok := ast.As[ast.Array](x); ok {
		for _, item := range array.Items().All() {
			if item.IsNil() {
				continue
			}
			of := models
			if !item.Key().IsNil() {
				if on := in.Subjects(item.Key()); len(on) == 1 && on[0].Class != token.TextNone {
					of = []string{on[0].Class}
				} else {
					relationPaths(in, models, item.Key(), found)
				}
			}
			if !item.Value().IsNil() {
				relationPaths(in, of, item.Value(), found)
			}
		}
		return
	}
	for atom := range in.TypeOf(x.ID()).Atoms() {
		if path, ok := atom.StringValue(); ok {
			relationPath(in, models, path, x.Span(), found)
		} else if atom.Kind() == types.KindString || atom.Kind() == types.KindMixed {
			anyRelation(in, models, x.Span(), found)
		}
	}
}

// relationPath runs each relation that a path goes through, from some models on.
func relationPath(in calling.Reading, models []string, path string, at ast.Span, found *calling.Found) {
	for part := range strings.SplitSeq(path, keySeparator) {
		part = commandWord(beforeColon(part))
		certainty, next := calling.Certain, []string(nil)
		run := func(k codex.Class) {
			look, ok := k.Method(part)
			if !ok || !k.Extends(classModel) || look.Member().Origin() != codex.Declared {
				return
			}
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: at, Certainty: certainty})
			for atom := range look.Member().Type().Atoms() {
				for related := range atom.Elems() {
					if related.Kind() == types.KindNamed {
						next = append(next, related.Class())
					}
				}
			}
		}
		known := modelsOf(in, models)
		for _, k := range known {
			run(k)
		}
		if len(known) == 0 {
			certainty = calling.ByName
			classes, _ := in.Declared.Having(part)
			for _, k := range classes {
				run(k)
			}
		}
		models = next
	}
}
