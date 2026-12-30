package drupal

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/servicecalls"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
)

const (
	ownNamespaces    = `Drupal\Core\ Drupal\Component\ Symfony\ Twig\ Psr\`
	classHook        = `Drupal\Core\Hook\Attribute\Hook`
	classHandler     = `Drupal\Core\Extension\ModuleHandlerInterface`
	classDispatcher  = `Symfony\Contracts\EventDispatcher\EventDispatcherInterface`
	classPsrEvents   = `Psr\EventDispatcher\EventDispatcherInterface`
	classSubscriber  = `Symfony\Component\EventDispatcher\EventSubscriberInterface`
	classForms       = `Drupal\Core\Form\FormBuilderInterface`
	classFormBase    = `Drupal\Core\Form\FormInterface`
	classCommands    = `Drush\Commands\DrushCommands`
	classCommandMark = `Drush\Attributes\Command`
	paramHook        = "hook"
	paramMethod      = "method"
	paramName        = "name"
	subscribedEvents = "getSubscribedEvents"
	invokesAll       = "invokeAll invokeAllWith hasImplementations invokeAllDeprecated"
	invokesOf        = "invoke"
	alters           = "alter"
	alterEnd         = "_alter"
	dispatches       = "dispatch"
	getsForm         = "getForm"
	formMethods      = "getFormId buildForm validateForm submitForm create getEditableConfigNames getQuestion getCancelUrl"
	routingSuffix    = ".routing.yml"
	permissionSuffix = ".permissions.yml"
	linksPart        = ".links."
	keyPath          = "path"
	keyDefaults      = "defaults"
	keyRequirements  = "requirements"
	keyMethods       = "methods"
	callbackKeys     = "_controller _title_callback _custom_access"
	formKeys         = "_form _entity_form"
	keyCallbacks     = "permission_callbacks"
	routeCallbacks   = "route_callbacks"
	classKeys        = "class deriver"
	verbMark         = "|"
	ownMethod        = "::"
	hookMark         = "_"
	nameEnd          = "."
	createMethod     = "create"
)

// Calls tells what Drupal runs of a site: hooks by their names, plugins, services, routes and forms.
func (s *App) Calls(p plugins.Project) calling.Rules {
	const none = calling.None
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	return calling.Rules{
		Own: strings.Fields(ownNamespaces),
		Marking: []calling.Marking{
			{Kind: calling.Event, Attribute: classHook, On: calling.Parameter{Name: paramHook}, Method: calling.Parameter{At: 1, Name: paramMethod}, Methods: calling.Methods{First: []string{token.TextInvoke}}},
			{Kind: calling.Command, Attribute: classCommandMark, On: calling.Parameter{Name: paramName}},
		},
		Conventions: []calling.Convention{
			{Kind: calling.Route, Base: classFormBase, Methods: each(formMethods)},
			{Kind: calling.Command, Base: classCommands, Methods: each(calling.Any), Certainty: calling.Possible},
		},
		Holding: []calling.Holding{{Kind: calling.Event, Base: classSubscriber, Members: []string{subscribedEvents}, On: calling.IsSubject, Own: true}},
		Registering: []calling.Registering{
			{Kind: calling.Route, Classes: []string{classForms}, Functions: []string{getsForm}, On: none, Methods: each(formMethods)},
		},
		Triggering: []calling.Triggering{
			{Kind: calling.Event, Classes: []string{classHandler}, Functions: strings.Fields(invokesAll), Of: none},
			{Kind: calling.Event, Classes: []string{classHandler}, Functions: []string{invokesOf}, On: 1, Of: none},
			{Kind: calling.Event, Classes: []string{classHandler}, Functions: []string{alters}, Of: none, Named: func(name string) string { return name + alterEnd }},
			{Kind: calling.Event, Classes: []string{classDispatcher, classPsrEvents}, Functions: []string{dispatches}, Of: none},
			{Kind: calling.Event, Classes: []string{classDispatcher, classPsrEvents}, Functions: []string{dispatches}, On: 1, Of: none},
		},
		Code: []calling.Code{
			{In: func(path, _ string) bool { return procedural(filepath.Base(path)) }, Read: namedHooks},
			{In: func(_, src string) bool { return strings.Contains(src, ownMethod) }, Read: ownCallbacks},
		},
		Files: []calling.Files{{List: func() ([]string, error) { return s.configured(p.Host.FS) }, Read: s.runsOf}},
	}
}

// configured gives the files beside those of a module that name what runs.
func (s *App) configured(fsys fs.FS) (paths []string, err error) {
	for _, e := range s.extensions {
		entries, err := fs.ReadDir(fsys, hostfs.Name(e.Dir))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, hostfs.ReadError(e.Dir, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, servicesSuffix) || strings.HasSuffix(name, routingSuffix) || strings.HasSuffix(name, permissionSuffix) || strings.Contains(name, linksPart) {
				paths = append(paths, filepath.Join(e.Dir, name))
			}
		}
	}
	return paths, nil
}

func (s *App) runsOf(path, src string, found *calling.Found) error {
	yaml.Read(src, func(doc yaml.Node) {
		if strings.HasSuffix(path, servicesSuffix) {
			servicecalls.Read(doc, s.classOf, found)
			return
		}
		callbacks(routeCallbacks, doc, calling.Route, found)
		callbacks(keyCallbacks, doc, calling.Policy, found)
		for _, it := range doc.Items {
			at := servicecalls.KeySpan(it)
			for key := range strings.FieldsSeq(classKeys) {
				if class, ok := it.Value.Get(key); ok {
					servicecalls.Makes(class.Text, token.TextConstructor, at, found)
				}
			}
			s.route(it, at, found)
		}
	})
	return nil
}

func callbacks(key string, doc yaml.Node, kind calling.Kind, found *calling.Found) {
	for _, it := range doc.Items {
		if it.Key != key {
			continue
		}
		at := servicecalls.KeySpan(it)
		for _, callback := range it.Value.Items {
			if target, ok := calling.Method(callback.Value.Text, token.TextInvoke); ok {
				found.Run(calling.Call{Kind: kind, Runs: target, At: servicecalls.SpanOf(callback, at)})
			}
		}
	}
}

// route reads a route with its controller or form, and the checks of its requirements.
func (s *App) route(it yaml.Item, at ast.Span, found *calling.Found) {
	path, ok := it.Value.Get(keyPath)
	if !ok {
		return
	}
	verbs := []string{calling.Any}
	if methods, ok := it.Value.Get(keyMethods); ok {
		if verbs = strings.Split(methods.Text, verbMark); len(methods.Items) > 0 {
			verbs = verbs[:0]
			for _, verb := range methods.Items {
				verbs = append(verbs, verb.Value.Text)
			}
		}
	}
	run := func(target calling.Target) {
		found.Run(calling.Call{Kind: calling.Route, On: calling.Subject{Name: it.Key}, Runs: target, At: at})
		for _, verb := range verbs {
			found.Run(calling.Call{Kind: calling.Route, On: calling.Request(strings.ToUpper(verb), path.Text), Runs: target, At: at})
		}
	}
	for _, part := range [...]string{keyDefaults, keyRequirements} {
		options, _ := it.Value.Get(part)
		for key := range strings.FieldsSeq(callbackKeys) {
			callback, ok := options.Get(key)
			if !ok {
				continue
			}
			text := callback.Text
			if service, method, ok := strings.Cut(text, serviceCall); ok && !strings.Contains(text, token.TextDoubleColon) {
				text = service + token.TextDoubleColon + method
			}
			if target, ok := calling.Method(text, token.TextInvoke); ok {
				target.Class = s.classOf(target.Class)
				run(target)
				for _, made := range [...]string{token.TextConstructor, createMethod} {
					run(calling.Target{Class: target.Class, Method: made, IfAny: true})
				}
			}
		}
		for key := range strings.FieldsSeq(formKeys) {
			if form, ok := options.Get(key); ok {
				for _, method := range append(strings.Fields(formMethods), token.TextConstructor) {
					run(calling.Target{Class: strings.TrimPrefix(form.Text, token.TextNamespaceSeparator), Method: method, IfAny: true})
				}
			}
		}
	}
}

func (s *App) classOf(id string) string {
	if of, ok := s.services[strings.TrimPrefix(id, extension.ServiceReference)]; ok && of.class != token.TextNone {
		return of.class
	}
	return id
}

// namedHooks registers each function that is named as the hook of a module.
func namedHooks(in calling.Reading, found *calling.Found) {
	module, _, _ := strings.Cut(filepath.Base(in.Name), nameEnd)
	for fn := range in.Scan.Functions() {
		hook, ok := strings.CutPrefix(fn.Name(), module+hookMark)
		if !ok {
			continue
		}
		found.Run(calling.Call{Kind: calling.Event, On: calling.Subject{Name: hook}, Runs: calling.Target{Function: fn.Name()}, At: fn.NameSpan(), Itself: true})
	}
}

// ownCallbacks finds the methods of a form that it names as '::submit'.
func ownCallbacks(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		lit, ok := ast.As[ast.Literal](n)
		if !ok {
			return true
		}
		text, ok := ast.StringValue(lit.Expr(), in.Src)
		if !ok {
			return true
		}
		method, ok := strings.CutPrefix(text, ownMethod)
		class, _ := in.Scan.Around(n.Span().Start)
		if k, has := in.Class(class.Name()); ok && has {
			if look, has := k.Method(method); has {
				found.Run(calling.Call{Kind: calling.Event, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: n.Span(), Certainty: calling.Possible})
			}
		}
		return true
	})
}
