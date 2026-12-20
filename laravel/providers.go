package laravel

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	PackagesCache         = "bootstrap/cache/packages.php"
	PackagesCacheVariable = "APP_PACKAGES_CACHE"
	absolutePathPrefixes  = token.TextPathSeparator + token.TextNamespaceSeparator
	providersKey          = "providers"
	ClassDefaultProviders = `Illuminate\Support\DefaultProviders`
	providersProperty     = "providers"
)

func Providers(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool)) ([]string, error) {
	packages, err := composer.Installed(fsys, autoload.VendorDir())
	if err != nil {
		return nil, err
	}
	manifest, err := packageManifest(fsys, autoload, env, packages)
	if err != nil {
		return nil, err
	}
	var providers []string
	for _, p := range manifest {
		providers = append(providers, p.Providers...)
	}
	return providers, nil
}

func packageManifest(fsys fs.FS, autoload *composer.Autoload, env func(string) (string, bool), packages []composer.Package) ([]laravelExtra, error) {
	f, err := phpfile.Open(fsys, PackagesCachePath(autoload.Dir(), env))
	if errors.Is(err, fs.ErrNotExist) {
		return discoveredPackages(autoload.Extra(), packages)
	}
	if err != nil {
		return nil, err
	}
	manifest, err := cachedManifest(f)
	return manifest, errors.Join(err, f.Close())
}

func PackagesCachePath(root string, env func(name string) (string, bool)) string {
	raw, set := env(PackagesCacheVariable)
	if !set {
		return filepath.Join(root, PackagesCache)
	}
	v := EnvValue(raw)
	path, _ := v.StringCast()
	switch {
	case v.Kind() == consteval.Null:
		return filepath.Join(root, PackagesCache)
	case path != token.TextNone && strings.ContainsRune(absolutePathPrefixes, rune(path[0])):
		return path
	}
	return filepath.Join(root, path)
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
	manifest := make([]laravelExtra, 0, len(v.Items()))
	for _, item := range v.Items() {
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
	if list, ok := v.Lookup(providersKey); ok {
		for _, item := range list.Items() {
			class, ok := item.Value.Text()
			if !ok {
				return p, false
			}
			p.Providers = append(p.Providers, class)
		}
	}
	if aliases, ok := v.Lookup(aliasesKey); ok {
		p.Aliases = make(map[string]string, len(aliases.Items()))
		for _, item := range aliases.Items() {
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
	providers := make([]string, 0, len(v.Items()))
	for _, item := range v.Items() {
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
