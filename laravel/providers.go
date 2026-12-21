package laravel

import (
	"errors"
	"io/fs"
	"iter"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	providersKey          = "providers"
	ClassDefaultProviders = `Illuminate\Support\DefaultProviders`
	providersProperty     = "providers"
)

type installedPackages func() ([]composer.Package, error)

func knownPackages(packages []composer.Package) installedPackages {
	return func() ([]composer.Package, error) { return packages, nil }
}

func Providers(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool)) ([]string, error) {
	return providers(fsys, autoload, env, func() ([]composer.Package, error) { return composer.Installed(fsys, autoload.VendorDir()) })
}

func ProvidersWith(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), packages []composer.Package) ([]string, error) {
	return providers(fsys, autoload, env, knownPackages(packages))
}

func providers(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), installed installedPackages) ([]string, error) {
	manifest, err := packageManifest(fsys, autoload, env, installed)
	if err != nil {
		return nil, err
	}
	var providers []string
	for _, p := range manifest {
		providers = append(providers, p.Providers...)
	}
	return providers, nil
}

func packageManifest(fsys fs.FS, autoload *composer.Autoload, env func(string) (string, bool), installed installedPackages) ([]laravelExtra, error) {
	f, err := phpfile.Open(fsys, PackagesCachePath(autoload.Dir(), env))
	if errors.Is(err, fs.ErrNotExist) {
		packages, err := installed()
		if err != nil {
			return nil, err
		}
		return discoveredPackages(autoload.Extra(), packages)
	}
	if err != nil {
		return nil, err
	}
	manifest, err := cachedManifest(f)
	return manifest, errors.Join(err, f.Close())
}

func cachedManifest(f *phpfile.File) ([]laravelExtra, error) {
	returned, err := f.Returned()
	if err != nil {
		return nil, err
	}
	v, ok := f.Eval(returned.Expr())
	if !ok {
		return nil, f.NotStatic(returned.Node())
	}
	manifest := make([]laravelExtra, 0, v.Items().Len())
	for _, item := range v.Items().All() {
		p, ok := manifestPackage(item.Value)
		if !ok {
			return nil, f.NotStatic(returned.Node())
		}
		manifest = append(manifest, p)
	}
	return manifest, nil
}

func manifestPackage(v consteval.Value) (laravelExtra, bool) {
	var p laravelExtra
	if v.Kind() != consteval.Array {
		return p, false
	}
	if providers, ok := v.Lookup(providersKey); ok {
		for provider := range castItems(providers) {
			class, ok := provider.Value.Text()
			if !ok {
				return p, false
			}
			p.Providers = append(p.Providers, class)
		}
	}
	if aliases, ok := v.Lookup(aliasesKey); ok {
		p.Aliases = castAliases{}
		for item := range castItems(aliases) {
			if item.Key.Kind() == consteval.Int {
				continue
			}
			alias, isText := item.Key.Text()
			class, isClass := item.Value.Text()
			if !isText || !isClass {
				return p, false
			}
			p.Aliases[alias] = class
		}
	}
	return p, true
}

func castItems(v consteval.Value) iter.Seq[consteval.Item] {
	switch v.Kind() {
	case consteval.Array:
		return func(yield func(consteval.Item) bool) {
			for _, item := range v.Items().All() {
				if !yield(item) {
					return
				}
			}
		}
	case consteval.Null:
		return func(func(consteval.Item) bool) {}
	}
	return func(yield func(consteval.Item) bool) { yield(consteval.Item{Key: consteval.IntValue(0), Value: v}) }
}

func DefaultProviders(fsys fs.FS, autoload *composer.Autoload) ([]string, error) {
	f, err := phpfile.OpenClass(fsys, autoload, ClassDefaultProviders)
	if err != nil {
		return nil, err
	}
	providers, err := defaultProvidersIn(f)
	return providers, errors.Join(err, f.Close())
}

func defaultProvidersIn(f *phpfile.File) ([]string, error) {
	ctor, ok := f.Method(token.TextConstructor)
	if !ok || ctor.Body().IsNil() {
		return nil, phpfile.MissingMethod(f.Name, ClassDefaultProviders, token.TextConstructor)
	}
	var list ast.Expr
	ast.Walk(ctor.Body().Node(), func(n ast.Node) bool {
		if assign, ok := ast.As[ast.Assign](n); ok && assignsProviders(f, assign) {
			list = assign.Value()
		}
		return list.IsNil()
	})
	if t, ok := ast.As[ast.Ternary](list); ok && t.Then().IsNil() {
		list = t.Else()
	}
	if list.IsNil() {
		return nil, f.NotStatic(ctor.Body().Node())
	}
	v, ok := f.Eval(list)
	if !ok || v.Kind() != consteval.Array {
		return nil, f.NotStatic(list.Node())
	}
	providers := make([]string, 0, v.Items().Len())
	for _, item := range v.Items().All() {
		class, ok := item.Value.Text()
		if !ok {
			return nil, f.NotStatic(list.Node())
		}
		providers = append(providers, class)
	}
	return providers, nil
}

func assignsProviders(f *phpfile.File, assign ast.Assign) bool {
	fetch, ok := ast.As[ast.PropertyFetch](assign.Target())
	return ok && f.IsThis(fetch.Object()) && f.Is(fetch.Name(), providersProperty)
}
