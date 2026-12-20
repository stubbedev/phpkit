package composer

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	manifestEnv         = "COMPOSER"
	vendorDirEnv        = "COMPOSER_VENDOR_DIR"
	homeEnv             = "COMPOSER_HOME"
	userHomeEnv         = "HOME"
	globalConfigFile    = "config.json"
	defaultManifest     = "composer.json"
	manifestExtension   = ".json"
	lockExtension       = ".lock"
	defaultVendorDir    = "vendor"
	homePlaceholder     = "{$home}"
	userHome            = "~"
	envReferencePattern = `^(?:\$(\w+)|%(\w+)%)(.*)$`
	phpTrimmed          = token.TextBlanks + string(rune(token.CharNewline)) + string(rune(token.CharCarriageReturn)) + string(rune(token.CharVerticalTab))
)

var envReference = regexp.MustCompile(envReferencePattern)

type Layout struct {
	Dir          string
	VendorDir    string
	Manifest     string
	GlobalConfig string
	homeProbes   homeProbes
}

type homeProbes [numHomeProbes]string

type homeLookup struct {
	dir    string
	found  bool
	probes homeProbes
}

func (l Layout) Lock() string {
	if base, ok := strings.CutSuffix(l.Manifest, manifestExtension); ok {
		return base + lockExtension
	}
	return l.Manifest + lockExtension
}

func (l Layout) Inputs() []string {
	inputs := make([]string, 0, 2+numHomeProbes+int(numGenerated))
	inputs = append(inputs, l.Manifest)
	for _, probe := range l.homeProbes {
		if probe != token.TextNone {
			inputs = append(inputs, probe)
		}
	}
	if l.GlobalConfig != token.TextNone {
		inputs = append(inputs, l.GlobalConfig)
	}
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
	l := &locator{host: host, dir: filepath.Clean(dir)}
	name, fromEnv := l.manifestName()
	m, err := readManifest(host.FS, name)
	if err != nil && fromEnv && hostfs.IsDir(host.FS, name) {
		err = fmt.Errorf(errManifestDir, manifestEnv, name, ErrManifestDir)
	}
	if err != nil {
		return Layout{}, m, err
	}
	root := filepath.Dir(name)
	vendor, global, err := l.vendorDir(m)
	if err != nil {
		return Layout{}, m, err
	}
	vendorDir := l.setting(vendor, root)
	return Layout{Dir: root, VendorDir: vendorDir, Manifest: name, GlobalConfig: global, homeProbes: l.homeLookup.probes}, m, nil
}

type locator struct {
	host         Host
	dir          string
	homeResolved bool
	homeLookup   homeLookup
}

func (l *locator) manifestName() (string, bool) {
	v, _ := l.host.LookupEnv(manifestEnv)
	if v = strings.Trim(v, phpTrimmed); v != token.TextNone {
		return l.expand(v, l.dir), true
	}
	return filepath.Join(l.dir, defaultManifest), false
}

func (l *locator) env(name string) (string, bool) {
	v, ok := l.host.LookupEnv(name)
	return v, ok && v != token.TextNone
}

func (l *locator) home() (string, bool) {
	if !l.homeResolved {
		l.homeLookup, l.homeResolved = l.lookupHome(), true
	}
	return l.homeLookup.dir, l.homeLookup.found
}

func (l *locator) lookupHome() homeLookup {
	if v, ok := l.env(homeEnv); ok {
		return homeLookup{dir: l.expand(v, l.dir), found: true}
	}
	return l.defaultHome()
}

func (l *locator) expand(p, base string) string {
	if rest, ok := strings.CutPrefix(p, userHome); ok && rest != token.TextNone && isSeparator(rest[0]) {
		if user, ok := l.userDir(); ok {
			p = user + rest
		}
	} else if m := envReference.FindStringSubmatch(p); m != nil {
		p = l.envValue(m[1]+m[2]) + m[3]
	}
	return resolve(base, p)
}

func isSeparator(c byte) bool { return c == token.CharSlash || c == token.CharBackslash }

func (l *locator) setting(p, base string) string {
	if strings.Contains(p, homePlaceholder) {
		if home, ok := l.home(); ok {
			p = strings.ReplaceAll(p, homePlaceholder, home)
		}
	}
	return l.expand(p, base)
}

func (l *locator) vendorDir(m manifest) (vendor, global string, err error) {
	if v, ok := l.env(vendorDirEnv); ok {
		return v, token.TextNone, nil
	}
	if m.Config.VendorDir != token.TextNone {
		return m.Config.VendorDir, token.TextNone, nil
	}
	home, ok := l.home()
	if !ok {
		return defaultVendorDir, token.TextNone, nil
	}
	global = filepath.Join(home, globalConfigFile)
	g, err := readManifest(l.host.FS, global)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return defaultVendorDir, global, nil
	case err != nil:
		return token.TextNone, token.TextNone, err
	case g.Config.VendorDir != token.TextNone:
		return g.Config.VendorDir, global, nil
	}
	return defaultVendorDir, global, nil
}
