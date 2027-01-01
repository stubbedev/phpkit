package codeception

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
	fileSettings     = "codeception.yml"
	fileSettingsDist = "codeception.dist.yml"
	suffixSuite      = ".suite.yml"
	suffixSuiteDist  = ".suite.dist.yml"

	keyPaths     = "paths"
	keyTests     = "tests"
	keySuites    = "suites"
	keyPath      = "path"
	keyExtends   = "extends"
	keyInclude   = "include"
	keyExclude   = "exclude"
	keyCoverage  = "coverage"
	keyWhitelist = "whitelist"
	keyBootstrap = "bootstrap"
	keyNamespace = "namespace"

	wildcard      = "*"
	wildcards     = "*?"
	parameterMark = "%"
	suiteMark     = "."
	textNot       = "false"

	errSettings  = "reading %s: %w"
	errParameter = "reading %s: only running it tells what %q is"
	errCircular  = "the settings in %s include themselves"
)

// formats are the ends of the files that a suite runs.
var formats = [...]string{suffixCept, suffixCest, suffixTest, gherkin.Extension}

// Settings reads codeception.yml over codeception.dist.yml, the suites beside the tests, and the
// projects that it includes, whose suites have their namespace before the name. It fails for a
// path with a parameter, which can come from anywhere.
func (r Runner) Settings() (tests.Settings, error) {
	var out tests.Settings
	err := r.read(&out, r.project.Autoload.Dir(), nil)
	return out, err
}

// layers are documents of which each counts before those that come first.
type layers struct {
	file  string
	nodes []*yaml.Node
}

func (r Runner) load(l *layers, path string, above []string) error {
	if slices.Contains(above, path) {
		return fmt.Errorf(errCircular, path)
	}
	src, err := hostfs.ReadString(r.project.Host.FS, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return hostfs.ReadError(path, err)
	}
	root, err := yamltree.Parse(src)
	if err != nil {
		return fmt.Errorf(errSettings, path, err)
	}
	if preset := yamltree.Text(yamltree.Get(root, keyExtends)); preset != token.TextNone {
		if err := r.load(l, absolute(filepath.Dir(path), preset), append(slices.Clip(above), path)); err != nil {
			return err
		}
	}
	l.file, l.nodes = path, append(l.nodes, root)
	return nil
}

func (l *layers) text(keys ...string) (string, error) {
	for _, node := range slices.Backward(l.nodes) {
		if text := yamltree.Text(yamltree.Get(node, keys...)); text != token.TextNone {
			return text, l.known(text)
		}
	}
	return token.TextNone, nil
}

func (l *layers) known(text string) error {
	if strings.Contains(text, parameterMark) {
		return fmt.Errorf(errParameter, l.file, text)
	}
	return nil
}

func (l *layers) texts(keys ...string) ([]string, error) {
	var out []string
	for _, node := range l.nodes {
		for _, text := range yamltree.Texts(yamltree.Get(node, keys...)) {
			if err := l.known(text); err != nil {
				return nil, err
			}
			if !slices.Contains(out, text) {
				out = append(out, text)
			}
		}
	}
	return out, nil
}

func absolute(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func (r Runner) read(out *tests.Settings, dir string, above []string) error {
	if slices.Contains(above, dir) {
		return fmt.Errorf(errCircular, dir)
	}
	var l layers
	for _, name := range [...]string{fileSettingsDist, fileSettings} {
		if err := r.load(&l, filepath.Join(dir, name), nil); err != nil {
			return err
		}
	}
	if out.File == token.TextNone {
		out.File = l.file
	}
	at, err := l.text(keyPaths, keyTests)
	if err != nil {
		return err
	}
	if at != token.TextNone {
		if err := r.own(out, &l, dir, absolute(dir, at)); err != nil {
			return err
		}
	}
	included, err := l.texts(keyInclude)
	if err != nil {
		return err
	}
	for _, path := range included {
		dirs, err := r.expanded(absolute(dir, path))
		if err != nil {
			return err
		}
		for _, below := range dirs {
			if err := r.read(out, below, append(slices.Clip(above), dir)); err != nil {
				return err
			}
		}
	}
	return nil
}

// own adds what the settings say of the project that they are of.
func (r Runner) own(out *tests.Settings, l *layers, dir, testsDir string) error {
	bootstrap, err := l.text(keyBootstrap)
	if err != nil {
		return err
	}
	if out.Bootstrap == token.TextNone && bootstrap != token.TextNone && bootstrap != textNot {
		out.Bootstrap = absolute(testsDir, bootstrap)
	}
	if err := r.source(&out.Source, l, dir); err != nil {
		return err
	}
	namespace, err := l.text(keyNamespace)
	if err != nil {
		return err
	}
	if namespace != token.TextNone {
		namespace += suiteMark
	}
	suites, err := r.suites(l, testsDir)
	if err != nil {
		return err
	}
	for _, name := range suites {
		path, err := r.suitePath(l, testsDir, name)
		if err != nil {
			return err
		}
		suite := tests.Suite{Name: namespace + name}
		for _, suffix := range formats {
			suite.Include = append(suite.Include, tests.Pattern{Path: path, Suffix: suffix})
		}
		out.Suites = append(out.Suites, suite)
	}
	return nil
}

// suites gives the names of those in the settings, and then of those with a file of their own.
func (r Runner) suites(l *layers, testsDir string) ([]string, error) {
	var names []string
	add := func(name string) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, node := range l.nodes {
		for name := range yamltree.Entries(yamltree.Get(node, keySuites)) {
			add(name)
		}
	}
	err := hostfs.Walk(r.project.Host.FS, testsDir, func(abs string, isDir bool) bool {
		if isDir {
			return abs == testsDir
		}
		base := filepath.Base(abs)
		for _, suffix := range [...]string{suffixSuite, suffixSuiteDist} {
			if name, ok := strings.CutSuffix(base, suffix); ok {
				add(strings.Clone(name))
			}
		}
		return true
	})
	return names, err
}

func (r Runner) suitePath(l *layers, testsDir, name string) (string, error) {
	path, err := l.text(keySuites, name, keyPath)
	if err != nil {
		return token.TextNone, err
	}
	if path == token.TextNone {
		var own layers
		for _, suffix := range [...]string{suffixSuiteDist, suffixSuite} {
			if err := r.load(&own, filepath.Join(testsDir, name+suffix), nil); err != nil {
				return token.TextNone, err
			}
		}
		if path, err = own.text(keyPath); err != nil {
			return token.TextNone, err
		}
	}
	if path == token.TextNone {
		path = name
	}
	return filepath.Join(testsDir, path), nil
}

func (r Runner) source(out *tests.Selection, l *layers, dir string) error {
	for _, to := range [...]struct {
		key      string
		patterns *[]tests.Pattern
	}{{key: keyInclude, patterns: &out.Include}, {key: keyExclude, patterns: &out.Exclude}} {
		written, err := l.texts(keyCoverage, keyWhitelist, to.key)
		if err != nil {
			return err
		}
		if len(written) == 0 {
			if written, err = l.texts(keyCoverage, to.key); err != nil {
				return err
			}
		}
		for _, path := range written {
			*to.patterns = append(*to.patterns, covered(dir, path))
		}
	}
	if len(out.Include) == 0 && len(out.Exclude) > 0 {
		out.Include = append(out.Include, tests.Pattern{Path: dir, Suffix: suffixPHP})
	}
	return nil
}

// covered reads a path of the coverage. The last part of one with a wildcard is the name of the
// files at any depth below the directory before it.
func covered(dir, written string) tests.Pattern {
	written = filepath.ToSlash(written)
	if !strings.Contains(written, wildcard) {
		return tests.Pattern{Path: absolute(dir, written), Suffix: suffixPHP}
	}
	below, name := filepath.Split(written)
	below = strings.TrimSuffix(filepath.Clean(below), string(filepath.Separator)+wildcard)
	if name == wildcard {
		name = suffixPHP
	}
	prefix, suffix, ok := strings.Cut(name, wildcard)
	if !ok {
		prefix, suffix = token.TextNone, name
	}
	return tests.Pattern{Path: absolute(dir, below), Prefix: prefix, Suffix: suffix}
}

// expanded gives the directories below a path with wildcards that have settings.
func (r Runner) expanded(path string) ([]string, error) {
	first := strings.IndexAny(path, wildcards)
	if first < 0 {
		return []string{path}, nil
	}
	var out []string
	chosen := tests.Pattern{Path: path}
	root := path[:strings.LastIndexByte(path[:first], filepath.Separator)]
	err := hostfs.Walk(r.project.Host.FS, root, func(abs string, isDir bool) bool {
		if base := filepath.Base(abs); !isDir && (base == fileSettings || base == fileSettingsDist) && chosen.Has(abs) {
			if dir := strings.Clone(filepath.Dir(abs)); !slices.Contains(out, dir) {
				out = append(out, dir)
			}
		}
		return true
	})
	return out, err
}
