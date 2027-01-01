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
	paramConfig         = "config"
	bundleConfigs       = "config/packages/twig.php config/packages/twig.xml config/packages/twig.yml"
	codeUnknownTemplate = "twig-unknown-template"
	msgUnknownTemplate  = `template "%s" does not exist`
	codeUnknownMacro    = "twig-unknown-macro"
	msgUnknownMacro     = `macro "%s" is not defined`
	codeUnknownBlock    = "twig-unknown-block"
	msgUnknownBlock     = `block "%s" does not exist`
)

var (
	unknownTemplate = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownTemplate, Format: msgUnknownTemplate})
	unknownMacro    = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownMacro, Format: msgUnknownMacro})
	unknownBlock    = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownBlock, Format: msgUnknownBlock})
)

// lacking follows MacroNamespace::call(), which knows no case, and Template::yieldBlock(), which gives a
// template the blocks of those that extend it.
var lacking = [...]naming.Lacking{
	{Kind: naming.Macro, Code: unknownMacro, Folds: true},
	{Kind: naming.Block, Code: unknownBlock, Lent: true},
}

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
			r.found.elsewhere = true
		}
	}
	if !decl.Parent.IsNil() {
		if of, ok := r.f.Names.Lookup(decl.Parent.ID()); ok && (strings.EqualFold(of.Name, classFilesystemLoader) || strings.EqualFold(of.Name, classArrayLoader)) {
			r.found.elsewhere = true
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
		r.found.elsewhere = true
		return
	}
	paths, given := r.f.Item(config, keyPaths)
	if !given {
		return
	}
	dirs, written := ast.As[ast.Array](paths)
	if !written {
		r.found.elsewhere = true
		return
	}
	for _, item := range dirs.Items().All() {
		if namespace, known := r.f.Literal(item.Value()); known && !item.Key().IsNil() {
			r.found.unsure = append(r.found.unsure, strings.Clone(namespace))
		} else {
			r.found.unsure = append(r.found.unsure, token.TextNone)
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

// located gives the namespace of a template and the rest of its name, if all directories are known that
// may have it.
func (app *App) located(name string) (namespace, rest string, known bool) {
	rest = name
	if spaced, ok := strings.CutPrefix(name, namespaceMark); ok {
		if namespace, rest, ok = strings.Cut(spaced, token.TextPathSeparator); !ok {
			return namespace, rest, false
		}
	}
	return namespace, rest, rest != token.TextNone && !app.elsewhere && !app.unsure[strings.TrimPrefix(namespace, bundleMark)]
}

// parts reads a template for its macros and blocks. It is not known what a template has that may be another
// one than the file of its name.
func (app *App) parts(path, src string) []naming.Part {
	if !app.isTemplate(path) {
		return nil
	}
	parts := syntax.Parts(src, app.additions)
	known := func(template string) bool {
		_, _, known := app.located(template)
		return known
	}
	for i := range parts {
		part := &parts[i]
		part.Open = part.Open || slices.ContainsFunc(part.Inherits, func(from naming.Inherited) bool { return !known(from.Template) })
		for j := range part.Used {
			used := &part.Used[j]
			if used.Template != token.TextNone {
				used.Needed = used.Needed && known(used.Template)
			} else if used.Kind == naming.Block && i == 0 {
				used.Needed = used.Needed && !app.elsewhere && len(app.unsure) == 0
			}
		}
	}
	return parts
}

// missing tells that no file has the name of a template. A namespace that is not known says nothing.
func (app *App) missing(name string) bool {
	namespace, rest, located := app.located(name)
	if !located {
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
