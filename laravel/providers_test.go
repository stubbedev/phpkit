package laravel_test

import (
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/token"
)

const (
	providerCases          = "providers.txt"
	defaultProviderCases   = "default_providers.txt"
	configuredAliasCases   = "configured_aliases.txt"
	packagesCachePathCases = "packages_cache_path.txt"
	errProviders           = "%s:\n got %v\nwant %v"
	errPackagesCachePath   = "%s: PackagesCachePath = %s, want %s"
	errNoDefaults          = "no default providers in the corpus"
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

func packagesCacheEnv(value string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		return value, key == laravel.PackagesCacheVariable && value != token.TextNone
	}
}

func TestProviders(t *testing.T) {
	for _, c := range casefile.Read(t, providerCases) {
		name, cache, wantErr, want := c[0], c[3], wantErrors[c[4]], c[5:]
		env := packagesCacheEnv(cache)
		fsys := fixture(t, c[1], c[2])
		a, err := load(t, fsys)
		var got []string
		if err == nil {
			got, err = laravel.Providers(fsys, a, env)
		}
		checkResult(t, name, got, err, wantErr, want, slices.Equal)
	}
}

func TestPackagesCachePath(t *testing.T) {
	for _, c := range casefile.Fixed(t, packagesCachePathCases, 3) {
		name, raw, want := c[0], c[1], c[2]
		if got := filepath.ToSlash(laravel.PackagesCachePath(projectName, packagesCacheEnv(raw))); got != filepath.ToSlash(want) {
			t.Errorf(errPackagesCachePath, name, got, want)
		}
	}
}

func TestDefaultProviders(t *testing.T) {
	for _, c := range casefile.Read(t, defaultProviderCases) {
		name, wantErr, want := c[0], wantErrors[c[3]], c[4:]
		fsys := fixture(t, c[1], c[2])
		a, err := load(t, fsys)
		var got []string
		if err == nil {
			got, err = laravel.DefaultProviders(fsys, a)
		}
		checkResult(t, name, got, err, wantErr, want, slices.Equal)
	}
}

func TestConfiguredAliases(t *testing.T) {
	for _, c := range casefile.Read(t, configuredAliasCases) {
		name, wantErr, want := c[0], wantErrors[c[3]], pairs(c[4:])
		fsys := fixture(t, c[1], c[2])
		a, err := load(t, fsys)
		var got laravel.Aliases
		if err == nil {
			got, err = laravel.ConfiguredAliases(fsys, a)
		}
		checkResult(t, name, got, err, wantErr, want, maps.Equal)
	}
}

func TestCorpusDefaultProviders(t *testing.T) {
	phpref.Corpus(t)
	fsys := hostfs.OS()
	a, err := composer.Load(composertest.Host(t, fsys), phpref.CorpusDir())
	if err != nil {
		t.Fatal(err)
	}
	providers, err := laravel.DefaultProviders(fsys, a)
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) == 0 {
		t.Error(errNoDefaults)
	}
}
