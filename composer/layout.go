package composer

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	manifestEnv         = "COMPOSER"
	HomeEnv             = "COMPOSER_HOME"
	userHomeEnv         = "HOME"
	cacheDirEnv         = "COMPOSER_CACHE_DIR"
	globalConfigFile    = "config.json"
	defaultManifest     = "composer.json"
	manifestExtension   = ".json"
	lockExtension       = ".lock"
	defaultVendorDir    = "vendor"
	cacheSubdir         = "cache"
	userHomePrefix      = "~" + slash
	slash               = token.TextPathSeparator
	backslash           = string(rune(token.CharBackslash))
	envReferencePattern = `^(?:\$(\w+)|%(\w+)%)`
	phpTrimmed          = token.TextBlanks + string(rune(token.CharNewline)) + string(rune(token.CharCarriageReturn)) + string(rune(token.CharVerticalTab))
)

var envReference = regexp.MustCompile(envReferencePattern)

type Layout struct {
	Dir          string
	VendorDir    string
	Manifest     string
	GlobalConfig string
	probes       probes
}

type probes [numProbes]string

func (l Layout) Lock() string {
	if base, ok := strings.CutSuffix(l.Manifest, manifestExtension); ok {
		return base + lockExtension
	}
	return l.Manifest + lockExtension
}

func (l Layout) Inputs() []string {
	inputs := make([]string, 0, 2+numProbes+int(numGenerated))
	inputs = append(inputs, l.Manifest)
	for _, probe := range l.probes {
		if probe != token.TextNone {
			inputs = append(inputs, probe)
		}
	}
	inputs = append(inputs, l.GlobalConfig)
	maps := mapsDir(l.VendorDir)
	for f := range numGenerated {
		inputs = append(inputs, f.in(maps))
	}
	return inputs
}

func Locate(host Host, dir string) (Layout, error) {
	layout, _, err := locate(host, dir)
	return layout, err
}

func locate(host Host, dir string) (Layout, manifest, error) {
	if !filepath.IsAbs(dir) {
		return Layout{}, manifest{}, fmt.Errorf(errNotAbsolute, dir)
	}
	l := &locator{host: host, env: parseEnviron(host.Environ), dir: filepath.Clean(dir)}
	name, fromEnv := l.manifestName()
	m, err := readManifest(host.FS, name)
	if err != nil && fromEnv && hostfs.IsDir(host.FS, name) {
		err = fmt.Errorf(errManifestDir, manifestEnv, name, ErrManifestDir)
	}
	if err != nil {
		return Layout{}, m, err
	}
	l.manifest = m
	if err := l.createConfig(); err != nil {
		return Layout{}, m, err
	}
	vendorDir, err := l.setting(keyVendorDir)
	if err != nil {
		return Layout{}, m, err
	}
	layout := Layout{Dir: l.dir, VendorDir: vendorDir, Manifest: name, GlobalConfig: l.global}
	copy(layout.probes[:], l.probed)
	return layout, m, nil
}

type factoryDirs struct {
	home  string
	cache string
	data  string
}

type locator struct {
	host       Host
	env        environment
	dir        string
	manifest   manifest
	config     config
	probed     []string
	global     string
	evaluating []string
}

func (l *locator) manifestName() (string, bool) {
	v, _ := l.env.get(manifestEnv)
	if v = strings.Trim(v, phpTrimmed); v != token.TextNone {
		return resolve(l.dir, v), true
	}
	return filepath.Join(l.dir, defaultManifest), false
}

func (l *locator) createConfig() error {
	factory, err := l.factoryDirs()
	if err != nil {
		return err
	}
	l.config = newConfig(factory)
	home, err := l.setting(keyHome)
	if err != nil {
		return err
	}
	l.global = resolve(l.dir, home+slash+globalConfigFile)
	g, err := readManifest(l.host.FS, l.global)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := l.config.merge(g.Config); err != nil {
		return err
	}
	if err := l.evaluateCreatedConfig(); err != nil {
		return err
	}
	project := maps.Clone(l.manifest.Config)
	delete(project, keyHome)
	return l.config.merge(project)
}

func (l *locator) evaluateCreatedConfig() error {
	protect, err := l.get(keyHtaccessProtect)
	if err != nil {
		return err
	}
	evaluated := []string{keyHome}
	if protect == true {
		evaluated = htaccessProtected
	}
	for _, key := range evaluated {
		if _, err := l.get(key); err != nil {
			return err
		}
	}
	return nil
}

func (l *locator) factoryDirs() (factoryDirs, error) {
	if home, ok := l.env.truthy(HomeEnv); ok {
		return factoryDirs{home: home, cache: l.cacheDirOr(func() string { return home + slash + cacheSubdir }), data: home}, nil
	}
	return l.platformDirs()
}

func (l *locator) cacheDirOr(platform func() string) string {
	if v, ok := l.env.truthy(cacheDirEnv); ok {
		return v
	}
	return platform()
}

func (l *locator) expandPath(p string) (string, error) {
	if rest, ok := strings.CutPrefix(p, userHomePrefix); ok {
		user, err := l.userDirectory()
		return user + slash + rest, err
	}
	if m := envReference.FindStringSubmatchIndex(p); m != nil {
		start, end := m[2], m[3]
		if start < 0 {
			start, end = m[4], m[5]
		}
		return l.envValue(p[start:end]) + p[m[1]:], nil
	}
	return p, nil
}

func slashes(p string) string { return strings.ReplaceAll(p, backslash, slash) }
