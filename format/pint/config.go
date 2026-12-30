// Package pint formats PHP as Laravel Pint does, from the pint.json of a project. The presets are those
// of Pint 1.33.0, whose licence is in LICENSE.pint.
package pint

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/format/csfixer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/onemany"
	"github.com/stubbedev/phpkit/token"
)

const (
	FileName = "pint.json"

	PresetLaravel = "laravel"
	PresetPER     = "per"
	PresetPSR12   = "psr12"
	PresetSymfony = "symfony"
	PresetEmpty   = "empty"

	msgPreset     = "a preset that Pint does not have"
	msgExtend     = "a configuration that is extended cannot extend another one"
	msgOutside    = "a configuration can extend only one in the project"
	errPreset     = "%w: %s"
	errDecoding   = "decoding %s: %w"
	errExtending  = "%s extends %s: %w"
	errFormatting = "preset %s: %w"
)

var (
	ErrPreset  = errors.New(msgPreset)
	ErrExtend  = errors.New(msgExtend)
	ErrOutside = errors.New(msgOutside)
)

// Config is what a pint.json says. Its rules are put over those of the preset.
type Config struct {
	Preset  string           `json:"preset"`
	Rules   csfixer.Settings `json:"rules"`
	In      onemany.Texts    `json:"in"`
	Exclude onemany.Texts    `json:"exclude"`
	NotPath onemany.Texts    `json:"notPath"`
	NotName onemany.Texts    `json:"notName"`
	Extend  string           `json:"extend"`
	// Manifest is the composer.json of the project, or nil without one. Sets such as @auto go by it.
	Manifest []byte `json:"-"`
}

// Default is the configuration of a project without a pint.json.
func Default() Config {
	return Config{Preset: PresetLaravel}
}

// Load reads the pint.json of the project in a directory, or gives Default when it has none.
func Load(fsys fs.FS, root string) (Config, error) {
	if configured, err := Configured(fsys, root); !configured {
		return Default(), err
	}
	return Read(fsys, root, filepath.Join(root, FileName))
}

// Configured tells whether the project in a directory has a pint.json.
func Configured(fsys fs.FS, root string) (bool, error) {
	path := filepath.Join(root, FileName)
	_, err := fs.Stat(fsys, hostfs.Name(path))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, hostfs.ReadError(path, err)
	}
	return true, nil
}

// Read reads a configuration at a path of its own, for the project in a directory.
func Read(fsys fs.FS, root, path string) (Config, error) {
	c, err := readExtended(fsys, root, path)
	if err != nil {
		return Config{}, err
	}
	manifest := filepath.Join(root, composer.ManifestName)
	c.Manifest, err = hostfs.ReadFile(fsys, manifest)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, hostfs.ReadError(manifest, err)
	}
	return c, nil
}

func readExtended(fsys fs.FS, root, path string) (Config, error) {
	data, c, err := read(fsys, path)
	if err != nil || c.Extend == token.TextNone {
		return c, err
	}
	extended := filepath.Join(filepath.Dir(path), c.Extend)
	if _, inside := hostfs.Within(root, extended); !inside {
		return Config{}, fmt.Errorf(errExtending, path, c.Extend, ErrOutside)
	}
	baseData, base, err := read(fsys, extended)
	if err != nil {
		return Config{}, fmt.Errorf(errExtending, path, c.Extend, err)
	}
	if base.Extend != token.TextNone {
		return Config{}, fmt.Errorf(errExtending, path, c.Extend, ErrExtend)
	}
	merged, err := replaced(baseData, data)
	if err != nil {
		return Config{}, fmt.Errorf(errExtending, path, c.Extend, err)
	}
	return decode(path, merged)
}

func read(fsys fs.FS, path string) ([]byte, Config, error) {
	data, err := hostfs.ReadFile(fsys, path)
	if err != nil {
		return nil, Config{}, hostfs.ReadError(path, err)
	}
	c, err := decode(path, data)
	return data, c, err
}

func decode(path string, data []byte) (Config, error) {
	c := Default()
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf(errDecoding, path, err)
	}
	return c, nil
}

//go:embed presets.json
var presetsData []byte

var presets = sync.OnceValue(func() map[string]csfixer.Settings {
	var all map[string]csfixer.Settings
	if err := json.Unmarshal(presetsData, &all); err != nil {
		panic(err)
	}
	return all
})

// Formatter gives the formatter for the rules of the configuration, for the PHP of the project.
func (c Config) Formatter(version token.Version) (*csfixer.Formatter, error) {
	rules, err := c.rules()
	if err != nil {
		return nil, err
	}
	style := csfixer.DefaultStyle()
	style.Version = version
	f, err := csfixer.New(style, rules)
	if err != nil {
		return nil, fmt.Errorf(errFormatting, c.Preset, err)
	}
	return f, nil
}

func (c Config) rules() ([]csfixer.Rule, error) {
	preset, ok := presets()[c.Preset]
	if !ok {
		return nil, fmt.Errorf(errPreset, ErrPreset, c.Preset)
	}
	rules, err := preset.With(c.Rules...).Rules(c.Manifest)
	if err != nil {
		return nil, fmt.Errorf(errFormatting, c.Preset, err)
	}
	return rules, nil
}
