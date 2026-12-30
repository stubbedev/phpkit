package nette

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/neon"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	ownNamespaces    = `Nette\ Latte\ Tracy\`
	classPresenter   = `Nette\Application\UI\Component`
	classControl     = `Nette\Application\UI\Control`
	classRouter      = `Nette\Routing\RouteList`
	classInject      = `Nette\DI\Attributes\Inject`
	presenterMethods = "action* render* handle* startup beforeRender afterRender shutdown formatTemplateFiles formatLayoutTemplateFiles"
	injectMethods    = "inject*"
	controlMethods   = "render*"
	componentMethods = "createComponent*"
	propertyGetters  = "get is"
	propertySetter   = "set"
	setupKey         = "setup"
	handlersStart    = "->" + handlersName
	handlersName     = "on"
)

// Calls tells what Nette runs of an application: presenters and components by the names of their
// methods, and the services of its configuration.
func (app *App) Calls(p plugins.Project) calling.Rules {
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	return calling.Rules{
		Own: strings.Fields(ownNamespaces),
		Conventions: []calling.Convention{
			{Kind: calling.Route, Base: classPresenter, Methods: each(presenterMethods)},
			{Kind: calling.Service, Base: classPresenter, Methods: each(injectMethods)},
			{Kind: calling.Template, Base: classControl, Methods: each(controlMethods)},
			{Kind: calling.Template, Base: classComponents, Methods: each(componentMethods)},
		},
		Hidden: []calling.Hidden{{
			Kind: calling.Extension, Base: classSmartObject,
			Reads: func(name string) (methods []string) {
				for start := range strings.FieldsSeq(propertyGetters) {
					methods = append(methods, start+name)
				}
				return methods
			},
			Writes: func(name string) []string { return []string{propertySetter + name} },
		}},
		Code: []calling.Code{{In: func(_, src string) bool { return strings.Contains(src, handlersStart) }, Read: handlers}},
		Files: []calling.Files{{List: func() ([]string, error) {
			var all []string
			for _, dir := range [...]string{configDir, filepath.Join(appDir, configDir)} {
				found, err := naming.Listing(p.Host.FS, filepath.Join(p.Autoload.Dir(), dir), neonExtension)()
				if err != nil {
					return nil, err
				}
				all = append(all, found...)
			}
			slices.Sort(all)
			return all, nil
		}, Read: app.configured}},
	}
}

// handlers finds what runs as an event of an object, as in $form->onSuccess[] = $this->save(...).
func handlers(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		as, ok := ast.As[ast.Assign](n)
		if !ok {
			return true
		}
		target := as.Target()
		if target.Kind() == ast.KindArrayDimFetch {
			target = ast.Narrow[ast.ArrayDimFetch](target).Array()
		}
		fetch, ok := ast.As[ast.PropertyFetch](target)
		if !ok {
			return true
		}
		event, ok := strings.CutPrefix(in.Identifier(fetch.Name()), handlersName)
		if !ok || event == token.TextNone || !token.IsUpperASCII(event[0]) {
			return true
		}
		for _, h := range in.Handlers(as.Value()) {
			if h.Form == calling.IsMethod || h.Form == calling.InPlace {
				found.Run(calling.Call{Kind: calling.Event, Runs: h.Target, At: as.Value().Span()})
			}
		}
		return true
	})
}

// configured reads what the container runs to make the services of a file.
func (app *App) configured(_, src string, found *calling.Found) error {
	entries := neon.Parse(src)
	for i, e := range entries {
		if e.Parent != neon.NoParent || e.Key != extension.ServicesKey {
			continue
		}
		for _, at := range neon.Children(entries, i) {
			s, ok := definition(entries, at)
			if !ok {
				continue
			}
			run := func(class, method string, span ast.Span) {
				found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: class, Method: method}, At: span})
			}
			if s.method == token.TextNone {
				run(s.class, token.TextConstructor, entries[at].At)
			} else {
				run(app.classOf(s.class), s.method, entries[at].At)
			}
			for _, part := range neon.Children(entries, at) {
				if entries[part].Key != setupKey {
					continue
				}
				for _, call := range neon.Children(entries, part) {
					name, _, _ := strings.Cut(entries[call].Value, argumentsOpen)
					run(s.class, name, entries[call].At)
				}
			}
		}
	}
	return nil
}

func (app *App) classOf(id string) string {
	if of, ok := app.services[id]; ok && of.method == token.TextNone {
		return of.class
	}
	return id
}
