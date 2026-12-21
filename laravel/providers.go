package laravel

import (
	"errors"
	"io/fs"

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

func Providers(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool)) ([]string, error) {
	return providers(fsys, autoload, env, func() ([]composer.Package, error) { return composer.Installed(fsys, autoload.VendorDir()) })
}

func ProvidersWith(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), packages []composer.Package) ([]string, error) {
	return providers(fsys, autoload, env, knownPackages(packages))
}

func providers(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), installed installedPackages) ([]string, error) {
	manifest, err := readManifest(fsys, autoload, env, installed)
	if err != nil {
		return nil, err
	}
	return manifest.providers()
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
