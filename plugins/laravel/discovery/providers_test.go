package discovery_test

import (
	"errors"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/hostfstest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
)

const (
	providerCases         = "providers.txt"
	defaultProviderCases  = "default_providers.txt"
	configuredAliasCases  = "configured_aliases.txt"
	cachePathCases        = "cache_paths.txt"
	configCacheName       = "config"
	servicesCacheName     = "services"
	packagesCacheName     = "packages"
	routesCacheName       = "routes"
	eventsCacheName       = "events"
	errProviders          = "%s:\n got %v\nwant %v"
	errCachePath          = "%s: %s cache path = %s, want %s"
	errCacheFile          = "%s: unknown bootstrap cache %q"
	cachedManifestFixture = "packages.php"
	errNoDefaults         = "no default providers in the corpus"
	errManifestIgnored    = "with and without the cached manifest the providers are %q"
)

func checkResult[T any](t *testing.T, name string, got T, err, wantErr error, want T, equal func(T, T) bool) {
	t.Helper()
	switch {
	case wantErr != nil:
		if !errors.Is(err, wantErr) {
			t.Errorf(errDiscover, name, err, wantErr)
		}
	case err != nil:
		t.Errorf(errFailed, name, err)
	case !equal(got, want):
		t.Errorf(errProviders, name, got, want)
	}
}

func cacheEnv(variable, value string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		return value, key == variable && value != token.TextNone
	}
}

var cachePaths = map[string]func(root string, env func(string) (string, bool)) string{
	configCacheName:   discovery.ConfigCachePath,
	servicesCacheName: discovery.ServicesCachePath,
	packagesCacheName: discovery.PackagesCachePath,
	routesCacheName:   discovery.RoutesCachePath,
	eventsCacheName:   discovery.EventsCachePath,
}

func TestProviders(t *testing.T) {
	for _, c := range casefile.Read(t, providerCases) {
		name, cache, wantErr, want := c[0], c[3], wantErrors[c[4]], c[5:]
		env := cacheEnv(discovery.PackagesCacheVariable, cache)
		fsys := fixture(t, c[1], c[2])
		project, err := projectIn(t, fsys, hostfstest.Path(projectName), env)
		var got []string
		if err == nil {
			got, err = project.Providers()
		}
		checkResult(t, name, got, err, wantErr, want, slices.Equal)
	}
}

func TestProvidersReadTheManifestBeforeInstalledPackages(t *testing.T) {
	fsys := fixture(t, discovery.PackagesCache, cachedManifestFixture)
	installed, err := locate(t, fsys, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	want, err := installed.Providers()
	if err != nil {
		t.Fatal(err)
	}
	delete(fsys, hostfs.Name(hostfstest.Path(path.Join(projectName, discovery.PackagesCache))))
	got, err := installed.Providers()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(got, want) {
		t.Errorf(errManifestIgnored, got)
	}
}

func TestBootstrapCachePaths(t *testing.T) {
	for _, c := range casefile.Fixed(t, cachePathCases, 5) {
		name, file, variable, raw, want := c[0], c[1], c[2], c[3], c[4]
		resolve, ok := cachePaths[file]
		if !ok {
			t.Fatalf(errCacheFile, name, file)
		}
		if got := filepath.ToSlash(resolve(projectName, cacheEnv(variable, raw))); got != filepath.ToSlash(want) {
			t.Errorf(errCachePath, name, file, got, want)
		}
	}
}

func TestDefaultProviders(t *testing.T) {
	for _, c := range casefile.Read(t, defaultProviderCases) {
		name, wantErr, want := c[0], wantErrors[c[3]], c[4:]
		fsys := fixture(t, c[1], c[2])
		installed, err := locate(t, fsys, noEnv)
		var got []string
		if err == nil {
			got, err = installed.DefaultProviders()
		}
		checkResult(t, name, got, err, wantErr, want, slices.Equal)
	}
}

func TestConfiguredAliases(t *testing.T) {
	for _, c := range casefile.Read(t, configuredAliasCases) {
		name, wantErr, want := c[0], wantErrors[c[3]], pairs(c[4:])
		fsys := fixture(t, c[1], c[2])
		installed, err := locate(t, fsys, noEnv)
		var got discovery.Aliases
		if err == nil {
			got, err = installed.ConfiguredAliases()
		}
		checkResult(t, name, got, err, wantErr, want, maps.Equal)
	}
}

func TestCorpusDefaultProviders(t *testing.T) {
	phpref.Corpus(t)
	fsys := hostfs.OS()
	installed, err := locateIn(t, fsys, phpref.CorpusDir(), noEnv)
	if err != nil {
		t.Fatal(err)
	}
	providers, err := installed.DefaultProviders()
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) == 0 {
		t.Error(errNoDefaults)
	}
}
