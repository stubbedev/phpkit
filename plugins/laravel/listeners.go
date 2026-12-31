package laravel

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
)

const (
	bootstrapFile      = "bootstrap/app.php"
	eventProviderFile  = "app/Providers/EventServiceProvider.php"
	cachedEvents       = "bootstrap/cache/events.php"
	providerClassName  = "ServiceProvider"
	providerWhen       = "when"
	providerLoads      = "register boot"
	discoversWith      = "withEvents"
	discoverParameter  = "discover"
	discoversWithin    = "discoverEventsWithin"
	listenerMethodMark = "@"
)

// listenerDirs gives the directories in which Laravel is told to look for listeners: what bootstrap/app.php
// passes to withEvents() and what the provider of events returns.
func (app *App) listenerDirs(fsys fs.FS) (dirs []string) {
	root := app.installed.Autoload.Dir()
	environment := discovery.Environment{Root: root, Env: func(string) (string, bool) { return token.TextNone, false }}
	for _, name := range [...]string{bootstrapFile, eventProviderFile} {
		f, err := phpfile.Open(fsys, filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		in := consteval.New(f.Src, f.Names, environment.Options(f.Name))
		add := func(x ast.Expr) {
			for _, item := range in.Eval(x).Items().All() {
				if dir, ok := item.Value.Text(); ok {
					before, _, _ := strings.Cut(dir, calling.Any)
					dirs = append(dirs, filepath.Clean(before))
				}
			}
		}
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindMethodCall:
				call := ast.Narrow[ast.MethodCall](n)
				if token.EqualFoldASCII(call.Name().Span().Text(f.Src), discoversWith) {
					if x, ok := call.Args().Find(0, discoverParameter, f.Src); ok {
						add(x)
					}
				}
			case ast.KindMethod:
				m := ast.Narrow[ast.Method](n)
				if token.EqualFoldASCII(m.Name().Span().Text(f.Src), discoversWithin) {
					for x := range calling.Returned(m.Body().Node()) {
						add(x)
					}
				}
			}
			return true
		})
		_ = f.Close()
	}
	return dirs
}

func mayWait(_, src string) bool {
	return strings.Contains(src, providerClassName) && strings.Contains(src, providerWhen)
}

// providersAwaiting registers the deferred providers that an event has the application load.
func providersAwaiting(in calling.Reading, found *calling.Found) {
	for class, m := range in.Methods() {
		if !in.Below(class, providerClass) || !token.EqualFoldASCII(m.Name().Span().Text(in.Src), providerWhen) {
			continue
		}
		for x := range calling.Returned(m.Body().Node()) {
			events, ok := ast.As[ast.Array](x)
			if !ok {
				continue
			}
			for _, item := range events.Items().All() {
				if item.IsNil() || item.Value().IsNil() {
					continue
				}
				for _, on := range in.Subjects(item.Value()) {
					for _, method := range list(providerLoads) {
						found.Run(calling.Call{Kind: calling.Event, On: on, Runs: calling.Target{Class: class, Method: method, IfAny: true}, At: item.Span(), Itself: true})
					}
				}
			}
		}
	}
}

// listening gives the methods that an event runs of a listener that is named without one, as those of a
// listener that is registered by a call.
func listening(in calling.Reading, listener calling.Target) (targets []calling.Target) {
	if listener.Method != token.TextNone {
		return []calling.Target{listener}
	}
	k, ok := in.Class(listener.Class)
	if !ok {
		return nil
	}
	for _, method := range firstWithEach(listHandle, jobHooks).Of(k) {
		targets = append(targets, calling.Target{Class: listener.Class, Method: method})
	}
	return targets
}

func isEventCache(path, _ string) bool {
	return strings.HasSuffix(filepath.ToSlash(path), slash+cachedEvents)
}

// cachedListeners registers the listeners that artisan event:cache wrote for each provider.
func cachedListeners(in calling.Reading, found *calling.Found) {
	root, err := in.Returned()
	if err != nil {
		return
	}
	for _, provider := range root.Items().All() {
		events, ok := ast.As[ast.Array](provider.Value())
		if !ok {
			continue
		}
		for _, item := range events.Items().All() {
			listeners, ok := ast.As[ast.Array](item.Value())
			if !ok || item.Key().IsNil() {
				continue
			}
			for _, on := range in.Subjects(item.Key()) {
				for _, listener := range listeners.Items().All() {
					if text, ok := in.File.Text(listener.Value()); ok {
						class, method, _ := strings.Cut(text, listenerMethodMark)
						for _, target := range listening(in, calling.Target{Class: class, Method: method}) {
							found.Run(calling.Call{Kind: calling.Event, On: on, Runs: target, At: listener.Span(), Itself: true})
						}
					}
				}
			}
		}
	}
}

func assignsEvents(_, src string) bool {
	return strings.Contains(src, eventProviderName) && strings.Contains(src, token.TextObjectOperator+propertyListen)
}

// listensAssigned registers the listeners that a provider of events writes to its property as it is
// registered. What it writes is only known where it is an array: all others may be for any that it names.
func listensAssigned(in calling.Reading, found *calling.Found) {
	handlers := func(x ast.Expr, on []calling.Subject, certainty calling.Certainty) bool {
		array, ok := ast.As[ast.Array](x)
		if !ok {
			return false
		}
		for _, h := range in.Handlers(array.Expr()) {
			if h.Form != calling.IsClass && h.Form != calling.IsMethod {
				continue
			}
			for _, target := range listening(in, h.Target) {
				for _, on := range on {
					found.Run(calling.Call{Kind: calling.Event, On: on, Runs: target, At: h.At, Certainty: max(certainty, h.Certainty)})
				}
			}
		}
		return true
	}
	var named []ast.Expr
	var open [][]calling.Subject
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		assign, ok := ast.As[ast.Assign](n)
		if !ok {
			return true
		}
		target, of := assign.Target(), ast.Expr{}
		if index, ok := ast.As[ast.ArrayDimFetch](target); ok {
			target, of = index.Array(), index.Dim()
		}
		fetch, ok := ast.As[ast.PropertyFetch](target)
		if !ok || fetch.Name().Span().Text(in.Src) != propertyListen {
			return true
		}
		if !of.IsNil() {
			if on := in.Subjects(of); handlers(assign.Value(), on, calling.Certain) {
				named = append(named, assign.Value())
			} else {
				open = append(open, on)
			}
			return true
		}
		all, ok := ast.As[ast.Array](assign.Value())
		if !ok {
			return true
		}
		for _, item := range all.Items().All() {
			if !item.IsNil() && !item.Key().IsNil() && handlers(item.Value(), in.Subjects(item.Key()), calling.Certain) {
				named = append(named, item.Value())
			}
		}
		return true
	})
	for _, on := range open {
		for _, x := range named {
			handlers(x, on, calling.Possible)
		}
	}
}
