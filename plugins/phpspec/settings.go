package phpspec

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/stubbedev/phpkit/gherkin"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/yamltree"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	fileYML        = "phpspec.yml"
	fileHiddenYML  = ".phpspec.yml"
	fileYMLDist    = "phpspec.yml.dist"
	fileYAML       = "phpspec.yaml"
	fileHiddenYAML = ".phpspec.yaml"
	fileYAMLDist   = "phpspec.yaml.dist"
	fileJSON       = "phpspec.json"
	filePHP        = "phpspec.php"

	keySuites     = "suites"
	keyPaths      = "paths"
	keySrc        = "src"
	keySpecPath   = "spec_path"
	keySrcPath    = "src_path"
	keySpecSuffix = "spec_suffix"
	keySpecPrefix = "spec_prefix"
	keyPSR4       = "psr4_prefix"
	keyNamespace  = "namespace"
	keyExclude    = "coverage_exclude"
	keyBootstrap  = "bootstrap"

	configPath    = "%paths.config%"
	pathSeparator = "/"
	defaultSuite  = "default"
	defaultSpecs  = "spec"
	defaultSrc    = "src"
	suffixClass   = specSuffix + suffixPHP
	errSettings   = "reading %s: %w"
	errRunning    = "only running it tells what %s says"
)

var settingsFiles = [...]string{fileYML, fileHiddenYML, fileYMLDist, fileYAML, fileHiddenYAML, fileYAMLDist, fileJSON, filePHP}

// Settings reads the phpspec.yml of the project. A suite with paths is one of release 9 and later,
// and one with a namespace of those before. Without suites the specs are below spec, in the
// form of either. Classes and functions that the coverage leaves out by name are not told. A
// phpspec.php is code, and gives an error.
func (r Runner) Settings() (tests.Settings, error) {
	root := r.project.Autoload.Dir()
	for _, name := range settingsFiles {
		path := filepath.Join(root, name)
		src, err := hostfs.ReadString(r.project.Host.FS, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return tests.Settings{}, hostfs.ReadError(path, err)
		}
		if name == filePHP {
			return tests.Settings{}, fmt.Errorf(errRunning, path)
		}
		document, err := yamltree.Parse(strings.ReplaceAll(src, configPath, root))
		if err != nil {
			return tests.Settings{}, fmt.Errorf(errSettings, path, err)
		}
		out := r.settings(document)
		out.File = path
		return out, nil
	}
	return r.settings(&yaml.Node{}), nil
}

func (r Runner) settings(document *yaml.Node) tests.Settings {
	or := func(n *yaml.Node, key, otherwise string) string {
		if text := yamltree.Text(yamltree.Get(n, key)); text != token.TextNone {
			return text
		}
		return otherwise
	}
	var out tests.Settings
	if bootstrap := or(document, keyBootstrap, token.TextNone); bootstrap != token.TextNone {
		out.Bootstrap = r.absolute(bootstrap)
	}
	suffix, specs, src := or(document, keySpecSuffix, specFileDefault), or(document, keySpecPath, defaultSpecs), or(document, keySrcPath, defaultSrc)
	sources := []string{src}
	for name, suite := range yamltree.Entries(yamltree.Get(document, keySuites)) {
		found := tests.Suite{Name: name}
		if paths := yamltree.Get(suite, keyPaths); paths != nil || yamltree.Get(suite, keySrc) != nil {
			given := yamltree.Texts(paths)
			if len(given) == 0 {
				given = []string{specs}
			}
			for _, path := range given {
				found.Include = append(found.Include, tests.Pattern{Path: r.absolute(path), Suffix: suffix}, tests.Pattern{Path: r.absolute(path), Suffix: gherkin.Extension})
			}
			sources = append(sources, or(suite, keySrc, src))
		} else {
			namespace := or(suite, keyNamespace, yamltree.Text(suite))
			below := strings.TrimPrefix(strings.TrimPrefix(namespace, or(suite, keyPSR4, token.TextNone)), token.TextNamespaceSeparator)
			below = strings.ReplaceAll(below, token.TextNamespaceSeparator, string(filepath.Separator))
			at := filepath.Join(r.absolute(or(suite, keySpecPath, token.TextNone)), or(suite, keySpecPrefix, specPrefix), below)
			found.Include = append(found.Include, tests.Pattern{Path: at, Suffix: suffixClass})
			sources = append(sources, filepath.Join(or(suite, keySrcPath, defaultSrc), below))
		}
		out.Suites = append(out.Suites, found)
	}
	if len(out.Suites) == 0 {
		at := r.absolute(specs)
		out.Suites = []tests.Suite{{Name: defaultSuite, Include: []tests.Pattern{{Path: at, Suffix: suffix}, {Path: at, Suffix: suffixClass}}}}
	} else {
		sources = sources[1:]
	}
	for _, path := range sources {
		pattern := tests.Pattern{Path: r.absolute(path), Suffix: suffixPHP}
		if !slices.ContainsFunc(out.Source.Include, func(had tests.Pattern) bool { return had.Path == pattern.Path }) {
			out.Source.Include = append(out.Source.Include, pattern)
		}
	}
	for _, path := range yamltree.Texts(yamltree.Get(document, keyExclude)) {
		if !strings.Contains(path, pathSeparator) && !strings.HasSuffix(path, suffixPHP) {
			continue
		}
		out.Source.Exclude = append(out.Source.Exclude, tests.Pattern{Path: r.absolute(path)})
	}
	return out
}
