// Package style formats the code of a project with the tool that the project uses for it.
package style

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/format/mago"
	"github.com/stubbedev/phpkit/format/pint"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

// Formatter is a tool that has a style.
type Formatter uint8

const (
	// Auto is the one that Of finds the project to use.
	Auto Formatter = iota
	Pint
	Mago
	// None leaves the code as it is.
	None
	formatters
)

const (
	textAuto     = "auto"
	textPint     = "pint"
	textMago     = "mago"
	textNone     = "none"
	pintPackage  = "laravel/pint"
	extension    = ".php"
	nodeModules  = "node_modules"
	hiddenStart  = "."
	msgFormatter = "no such formatter"
	errFormatter = "%w: %q"
)

var formatterTexts = [formatters]string{Auto: textAuto, Pint: textPint, Mago: textMago, None: textNone}

func (f Formatter) String() string { return formatterTexts[f] }

// ErrFormatter is given for a name that no formatter has.
var ErrFormatter = errors.New(msgFormatter)

func (f Formatter) MarshalText() ([]byte, error) { return []byte(f.String()), nil }

// UnmarshalText reads the name of a formatter. An empty one is Auto.
func (f *Formatter) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*f = Auto
		return nil
	}
	for i, name := range formatterTexts {
		if name == string(text) {
			*f = Formatter(i)
			return nil
		}
	}
	return fmt.Errorf(errFormatter, ErrFormatter, text)
}

// Project is the code that is formatted.
type Project struct {
	FS       fs.FS
	Autoload *composer.Autoload
	Version  token.Version
}

// Tool formats the files of a project.
type Tool struct {
	Formatter Formatter
	// Has tells whether the configuration of the tool has it format a file, whose path is that in
	// the project, with slashes.
	Has    func(file string) bool
	Format func(path, src string) (string, error)
}

// Of gives the tool that a project uses: the one it has a configuration for, and else Pint.
func Of(fsys fs.FS, dir string) (Formatter, error) {
	configured, err := pint.Configured(fsys, dir)
	if configured || err != nil {
		return Pint, err
	}
	if configured, err = mago.Configured(fsys, dir); configured {
		return Mago, nil
	}
	return Pint, err
}

// Load reads the configuration of a formatter. Pint goes by PER in a project that has neither a
// pint.json nor Pint itself.
func Load(p Project, chosen Formatter) (Tool, error) {
	if chosen == Auto {
		var err error
		if chosen, err = Of(p.FS, p.Autoload.Dir()); err != nil {
			return Tool{}, err
		}
	}
	switch chosen {
	case Mago:
		return p.mago()
	case Pint:
		return p.pint()
	}
	return Tool{Formatter: None, Has: func(string) bool { return false }, Format: func(_, src string) (string, error) { return src, nil }}, nil
}

func (p Project) mago() (Tool, error) {
	cfg, err := mago.Load(p.FS, p.Autoload.Dir())
	if err != nil {
		return Tool{}, err
	}
	files, err := cfg.Files()
	if err != nil {
		return Tool{}, err
	}
	return Tool{Formatter: Mago, Has: func(file string) bool { return len(cfg.Source.Paths) == 0 || files.Has(file) }, Format: cfg.Formatter().Format}, nil
}

func (p Project) pint() (Tool, error) {
	cfg, err := p.pintConfig()
	if err != nil {
		return Tool{}, err
	}
	files, err := cfg.Files()
	if err != nil {
		return Tool{}, err
	}
	tool, err := cfg.Formatter(p.Version)
	if err != nil {
		return Tool{}, err
	}
	return Tool{Formatter: Pint, Has: files.Has, Format: func(path, src string) (string, error) {
		out, err := tool.Format(path, src)
		return out.Source, err
	}}, nil
}

func (p Project) pintConfig() (pint.Config, error) {
	configured, err := pint.Configured(p.FS, p.Autoload.Dir())
	if err != nil {
		return pint.Config{}, err
	}
	cfg, err := pint.Load(p.FS, p.Autoload.Dir())
	if configured || err != nil {
		return cfg, err
	}
	installed, err := composer.Installed(p.FS, p.Autoload.VendorDir())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, err
	}
	for _, one := range installed {
		if one.Name == pintPackage {
			return cfg, nil
		}
	}
	cfg.Preset = pint.PresetPER
	return cfg, nil
}

// Files gives the paths of the files of the project itself that the tool formats. Hidden
// directories, node_modules and the dependencies are not looked into.
func (t Tool) Files(p Project) (paths []string, err error) {
	dir := p.Autoload.Dir()
	err = hostfs.Walk(p.FS, dir, func(path string, isDir bool) bool {
		file, inside := hostfs.Within(dir, path)
		if !inside {
			return true
		}
		if isDir {
			name := filepath.Base(path)
			return !strings.HasPrefix(name, hiddenStart) && name != nodeModules && !p.Autoload.Vendored(filepath.Join(path, extension))
		}
		if strings.HasSuffix(path, extension) && !p.Autoload.Vendored(path) && t.Has(filepath.ToSlash(file)) {
			paths = append(paths, strings.Clone(path))
		}
		return true
	})
	return paths, err
}
