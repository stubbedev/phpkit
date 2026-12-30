package twig

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	classLoader         = `Twig\Loader\LoaderInterface`
	classArrayLoader    = `Twig\Loader\ArrayLoader`
	methodPrependConfig = "prependExtensionConfig"
	paramIgnoreMissing  = "ignore_missing"
	bundleOnly          = "@!"
	paramConfig         = "config"
	bundleConfigs       = "config/packages/twig.php config/packages/twig.xml config/packages/twig.yml"
	codeUnknownTemplate = "twig-unknown-template"
	msgUnknownTemplate  = `template "%s" does not exist`
)

var unknownTemplate = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownTemplate, Format: msgUnknownTemplate})

// unread notes that a namespace may have templates in other directories than those that are known.
func (app *App) unread(namespace string) {
	if app.unsure == nil {
		app.unsure = map[string]bool{}
	}
	app.unsure[strings.Clone(namespace)] = true
}

// anywhere notes that something else finds templates too, so that any name may have one.
func (app *App) anywhere() { app.elsewhere = true }

// loads notes a class that finds templates in a way of its own.
func (r scanner) loads(decl symbols.ClassDecl) {
	for _, name := range decl.Implements.All() {
		if of, ok := r.f.Names.Lookup(name.ID()); ok && strings.EqualFold(of.Name, classLoader) {
			r.app.anywhere()
		}
	}
	if !decl.Parent.IsNil() {
		if of, ok := r.f.Names.Lookup(decl.Parent.ID()); ok && (strings.EqualFold(of.Name, classFilesystemLoader) || strings.EqualFold(of.Name, classArrayLoader)) {
			r.app.anywhere()
		}
	}
}

// configures notes what a bundle tells the one of Twig of further directories.
func (r scanner) configures(call ast.MethodCall) {
	if !r.f.Is(call.Name(), methodPrependConfig) {
		return
	}
	if bundle, given := call.Args().Find(0, paramName, r.f.Src); given {
		if of, known := r.f.Literal(bundle); known && of != keyTwig {
			return
		}
	}
	x, _ := call.Args().Find(1, paramConfig, r.f.Src)
	config, written := ast.As[ast.Array](x)
	if !written {
		r.app.anywhere()
		return
	}
	paths, given := r.f.Item(config, keyPaths)
	if !given {
		return
	}
	dirs, written := ast.As[ast.Array](paths)
	if !written {
		r.app.anywhere()
		return
	}
	for _, item := range dirs.Items().All() {
		if namespace, known := r.f.Literal(item.Value()); known && !item.Key().IsNil() {
			r.app.unread(namespace)
		} else {
			r.app.unread(token.TextNone)
		}
	}
}

// configuredElsewhere tells whether one of the other files that may configure the bundle does, which are
// not read.
func (app *App) configuredElsewhere(fsys fs.FS) bool {
	return slices.ContainsFunc(strings.Fields(bundleConfigs), func(name string) bool {
		_, err := fs.Stat(fsys, hostfs.Name(filepath.Join(app.autoload.Dir(), filepath.FromSlash(name))))
		return !errors.Is(err, fs.ErrNotExist)
	})
}

// missing tells that no file has the name of a template. A namespace that is not known says nothing.
func (app *App) missing(name string) bool {
	namespace, rest := token.TextNone, name
	if spaced, ok := strings.CutPrefix(name, bundleOnly); ok {
		name = namespaceMark + spaced
	}
	if spaced, ok := strings.CutPrefix(name, namespaceMark); ok {
		if namespace, rest, ok = strings.Cut(spaced, token.TextPathSeparator); !ok {
			return false
		}
	}
	if rest == token.TextNone || app.elsewhere || app.unsure[namespace] {
		return false
	}
	known := false
	for _, root := range app.roots {
		if root.namespace != namespace {
			continue
		}
		known = true
		if _, err := fs.Stat(app.fsys, hostfs.Name(filepath.Join(root.dir, filepath.FromSlash(rest)))); !errors.Is(err, fs.ErrNotExist) {
			return false
		}
	}
	return known
}

// checks reports the names of templates that nothing in the project has.
func (app *App) checks() (all []extension.Check) {
	for _, t := range takings {
		if t.Kind != naming.View {
			continue
		}
		var on []analyzer.Callee
		for _, class := range t.Classes {
			for _, function := range t.Functions {
				on = append(on, analyzer.Callee{Class: class, Name: function})
			}
		}
		all = append(all, extension.Check{On: on, Run: func(c analyzer.Call) {
			if len(c.Args) <= t.Parameter || c.Names[t.Parameter] != token.TextNone || c.Args[t.Parameter].Kind() != types.KindStringLit || mayLack(c, t.Parameter) {
				return
			}
			if name := c.Args[t.Parameter].Literal(); app.missing(name) {
				c.Report(unknownTemplate, t.Parameter, name)
			}
		}})
	}
	return all
}

// mayLack tells whether a tag or a function goes on without a template that there is not.
func mayLack(c analyzer.Call, at int) bool {
	position, isFunction := ignoresMissingAt[c.Callee.Name]
	for i, arg := range c.Args {
		switch {
		case i == at:
		case isFunction && (i == position && c.Names[i] == token.TextNone || c.Names[i] == paramIgnoreMissing):
			return arg.Kind() != types.KindFalse
		case !isFunction && arg.Kind() == types.KindStringLit && arg.Literal() == syntax.WordMissing:
			return true
		}
	}
	return false
}

// ignoresMissingAt is the parameter of each function that tells so.
var ignoresMissingAt = map[string]int{
	namespaceFunction + wordInclude:     includeIgnoresAt,
	namespaceFunction + wordIncludeOnly: includeOnlyIgnoresAt,
	namespaceFunction + functionSource:  sourceIgnoresAt,
}
