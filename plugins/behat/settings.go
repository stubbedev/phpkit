package behat

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/gherkin"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/yamltree"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	filePHP      = "behat.php"
	filePHPDist  = "behat.dist.php"
	fileYAML     = "behat.yaml"
	fileYML      = "behat.yml"
	fileYAMLDist = "behat.yaml.dist"
	fileYMLDist  = "behat.yml.dist"
	fileDistYAML = "behat.dist.yaml"
	fileDistYML  = "behat.dist.yml"
	dirConfig    = "config"
	suffixPHP    = ".php"

	keyImports   = "imports"
	keyPreferred = "preferredProfileName"
	keySuites    = "suites"
	keyPaths     = "paths"
	keyPath      = "path"

	defaultName = "default"
	defaultPath = "features"
	basePath    = "%paths.base%"
	errSettings = "reading %s: %w"
	errCircular = "the settings in %s import themselves"
)

// settingsFiles are the files that Behat looks for, in this order, and then in the directory config.
// Those that are not PHP are of releases before 4.
var settingsFiles = [...]string{fileYAML, fileYML, filePHP, fileYAMLDist, fileYMLDist, fileDistYAML, fileDistYML, filePHPDist}

// suite is a suite as it is written, with no paths when it leaves them to Behat.
type suite struct {
	name  string
	paths []string
}

type profile struct {
	name   string
	suites []suite
}

type config struct {
	profiles  []profile
	imports   []string
	preferred string
}

// Settings reads the suites of the profile that runs when none is asked for. It fails for a
// behat.php that says more than Behat's own classes, called one after another, can be read of.
func (r Runner) Settings() (tests.Settings, error) {
	root := r.Project.Autoload.Dir()
	for _, dir := range [...]string{root, filepath.Join(root, dirConfig)} {
		for _, name := range settingsFiles {
			path := filepath.Join(dir, name)
			suites, err := r.suites(path, defaultName, nil)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return tests.Settings{}, err
			}
			return tests.Settings{File: path, Suites: located(suites, dir)}, nil
		}
	}
	return tests.Settings{Suites: located(nil, root)}, nil
}

func located(suites []suite, root string) []tests.Suite {
	if len(suites) == 0 {
		suites = []suite{{name: defaultName}}
	}
	out := make([]tests.Suite, len(suites))
	for i, s := range suites {
		out[i].Name = s.name
		if len(s.paths) == 0 {
			s.paths = []string{defaultPath}
		}
		for _, path := range s.paths {
			path = strings.ReplaceAll(path, basePath, root)
			if !filepath.IsAbs(path) {
				path = filepath.Join(root, path)
			}
			out[i].Include = append(out[i].Include, tests.Pattern{Path: filepath.Clean(path), Suffix: gherkin.Extension})
		}
	}
	return out
}

// suites gives those of a profile in a file and in what it imports. A suite that is given again
// takes the place of the first.
func (r Runner) suites(path, wanted string, above []string) ([]suite, error) {
	if slices.Contains(above, path) {
		return nil, fmt.Errorf(errCircular, path)
	}
	src, err := hostfs.ReadString(r.Project.Host.FS, path)
	if err != nil {
		return nil, hostfs.ReadError(path, err)
	}
	read := parseYAML
	if filepath.Ext(path) == suffixPHP {
		read = r.parsePHP
	}
	written, err := read(path, src)
	if err != nil {
		return nil, fmt.Errorf(errSettings, path, err)
	}
	if wanted == defaultName && written.preferred != token.TextNone {
		wanted = written.preferred
	}
	var found []suite
	if wanted != defaultName {
		found = written.profile(found, defaultName)
	}
	for _, from := range written.imports {
		if !filepath.IsAbs(from) {
			from = filepath.Join(filepath.Dir(path), from)
		}
		more, err := r.suites(from, wanted, append(slices.Clip(above), path))
		if err != nil {
			return nil, err
		}
		found = merged(found, more)
	}
	return written.profile(found, wanted), nil
}

func (c config) profile(into []suite, name string) []suite {
	for _, p := range c.profiles {
		if p.name == name {
			into = merged(into, p.suites)
		}
	}
	return into
}

func merged(into, more []suite) []suite {
next:
	for _, s := range more {
		for i := range into {
			if into[i].name == s.name {
				into[i] = s
				continue next
			}
		}
		into = append(into, s)
	}
	return into
}

func parseYAML(_, src string) (config, error) {
	root, err := yamltree.Parse(src)
	if err != nil {
		return config{}, err
	}
	var out config
	for key, value := range yamltree.Entries(root) {
		switch key {
		case keyImports:
			out.imports = yamltree.Texts(value)
		case keyPreferred:
			out.preferred = yamltree.Text(value)
		default:
			found := profile{name: key}
			for name, settings := range yamltree.Entries(yamltree.Get(value, keySuites)) {
				paths := append(yamltree.Texts(yamltree.Get(settings, keyPaths)), yamltree.Texts(yamltree.Get(settings, keyPath))...)
				found.suites = append(found.suites, suite{name: name, paths: paths})
			}
			out.profiles = append(out.profiles, found)
		}
	}
	return out, nil
}
