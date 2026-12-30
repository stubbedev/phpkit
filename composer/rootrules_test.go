package composer_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	rootRuleCases      = "root_rules.txt"
	rootNamespaceCases = "root_namespaces.txt"
	sectionAutoload    = "autoload"
	sectionDev         = "autoload-dev"
	rulePSR0           = "psr-0"
	rootAnyCases       = "root_any_namespaces.txt"
	noNamespace        = "none"

	errLocatedRules = "located rules %+v, %v, Load found %+v"
	errNamespace    = "namespace of %s: %q, want %q"
)

func rootRules(rules composer.Rules, kind string) map[string][]string {
	found := map[string][]string{}
	prefixed := func(of []composer.Rule) {
		for _, r := range of {
			found[r.Prefix] = r.Dirs
		}
	}
	switch kind {
	case rulePSR4:
		prefixed(rules.PSR4)
	case rulePSR0:
		prefixed(rules.PSR0)
	case ruleClassMap:
		found[kind] = rules.ClassMap
	case listFiles:
		found[kind] = rules.Files
	case listRoots:
		found[kind] = rules.Roots()
	}
	return found
}

func TestRootRules(t *testing.T) {
	manifest := fixture(t, manifestFixture)
	for _, fsys := range []fstest.MapFS{
		{composer.ManifestFile: file(manifest)},
		generatedFS(t, composer.VendorDir, fixture(t, generatedPSR4Fixture), manifest),
	} {
		root := load(t, fsys, nil).Root()
		sections := map[string]composer.Rules{sectionAutoload: root.Autoload, sectionDev: root.AutoloadDev}
		for _, c := range casefile.Read(t, rootRuleCases) {
			checkPaths(t, c[2], rootRules(sections[c[0]], c[1])[c[2]], c[3:])
		}
		for _, c := range casefile.Fixed(t, rootNamespaceCases, 2) {
			got, ok := root.Autoload.Namespace(abs(c[0]))
			if !ok {
				got = noNamespace
			}
			if got != c[1] {
				t.Errorf(errNamespace, c[0], got, c[1])
			}
		}
		for _, c := range casefile.Fixed(t, rootAnyCases, 2) {
			got, ok := root.Namespace(abs(c[0]))
			if !ok {
				got = noNamespace
			}
			if got != c[1] {
				t.Errorf(errNamespace, c[0], got, c[1])
			}
		}
		if _, rules, err := composer.LocateRules(host(fsys, nil), projectDir); err != nil || !reflect.DeepEqual(rules, root) {
			t.Errorf(errLocatedRules, rules, err, root)
		}
	}
}
