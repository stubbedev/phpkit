package wordpress

import (
	"embed"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/embedphp"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/plugins/wordpress/internal/stubfile"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

//go:generate go run ./gen

//go:embed stubs
var stubs embed.FS

const (
	Scheme      = "wordpress://"
	coreMarker  = "wp-includes/plugin.php"
	wooMarker   = "includes/class-woocommerce.php"
	cliMarker   = "php/class-wp-cli.php"
	gzExtension = ".gz"
	noopFile    = "wp-admin/includes/noop.php"
	scriptsFile = "wp-admin/load-scripts.php"
	stylesFile  = "wp-admin/load-styles.php"
	setupFile   = "wp-admin/setup-config.php"
	sampleFile  = "wp-config-sample.php"
	indexFile   = "index.php"
)

var standalone = [...]string{
	token.TextPathSeparator + noopFile, token.TextPathSeparator + scriptsFile, token.TextPathSeparator + stylesFile,
	token.TextPathSeparator + setupFile, token.TextPathSeparator + sampleFile,
}

type Packages uint8

const (
	Core Packages = 1 << iota
	WooCommerce
	WPCLI
)

type pkg struct {
	pkg    Packages
	marker string
	files  []string
	entry  string
}

var packages = [...]pkg{
	{Core, token.TextPathSeparator + coreMarker, []string{stubfile.Core, stubfile.Constants}, indexFile},
	{WooCommerce, token.TextPathSeparator + wooMarker, []string{stubfile.WooCommerce}, token.TextNone},
	{WPCLI, token.TextPathSeparator + cliMarker, []string{stubfile.WPCLI}, token.TextNone},
}

type App struct {
	present   Packages
	excluded  []string
	loadOrder []string
	hooks     map[string]types.Type
	arena     *types.Arena
}

func Discover(p plugins.Project) (*App, error) {
	s := &App{hooks: map[string]types.Type{}, arena: types.NewArena()}
	var entries []string
	for _, file := range p.Sources {
		slashed := filepath.ToSlash(file)
		for _, k := range packages {
			if !strings.HasSuffix(slashed, k.marker) {
				continue
			}
			s.present |= k.pkg
			if k.entry != token.TextNone {
				entries = append(entries, filepath.Join(file[:len(file)-len(k.marker)], k.entry))
			}
		}
		for _, suffix := range standalone {
			if strings.HasSuffix(slashed, suffix) {
				s.excluded = append(s.excluded, file)
			}
		}
	}
	reading := coding.Reading[findings]{By: name, Find: find, Code: (*findings).code, Reads: Reads, Take: s.take}
	if err := reading.Over(hostfs.NewReader(p.Host.FS), p.Sources); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if slices.Contains(p.Sources, entry) {
			s.loadOrder = append(s.loadOrder, entry)
		}
	}
	s.arena.Freeze()
	return s, nil
}

func (s *App) Excludes() []string { return s.excluded }

func (s *App) LoadOrder() []string { return s.loadOrder }

func (s *App) Stubs(want Packages) ([]plugins.Source, error) {
	var out []plugins.Source
	for _, k := range packages {
		if want&k.pkg == 0 || s.present&k.pkg != 0 {
			continue
		}
		for _, name := range k.files {
			src, err := embedded(name)
			if err != nil {
				return nil, err
			}
			out = append(out, plugins.Source{Path: Scheme + strings.TrimSuffix(name, gzExtension), Src: src})
		}
	}
	return out, nil
}

func embedded(name string) (string, error) {
	src, err := embedphp.Read(stubs, path.Join(stubfile.Dir, name))
	if err != nil {
		return token.TextNone, fmt.Errorf(errEmbedded, name, err)
	}
	return src, nil
}

func mustEmbedded(name string) string {
	src, err := embedded(name)
	if err != nil {
		panic(err)
	}
	return src
}
