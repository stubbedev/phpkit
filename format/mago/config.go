// Package mago formats PHP as mago does, from the mago.toml of a project. It goes by mago 1.74.0, whose
// licence is in LICENSE.mago.
package mago

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	FileName     = "mago"
	DistFileName = "mago.dist"

	extTOML = ".toml"
	extYAML = ".yaml"
	extYML  = ".yml"
	extJSON = ".json"

	extensionPHP = "php"

	keyFormatter = "formatter"
	keyExcludes  = "excludes"

	floatFormat = 'e'

	minVersion = 8_00_00
	maxVersion = 8_07_00

	msgFormat      = "a configuration that is not TOML, YAML or JSON"
	msgExtends     = "extends has to be a path or a list of paths"
	msgCircular    = "a configuration that was read before"
	msgVersion     = "a version of PHP that mago does not have"
	msgNull        = "null where a value has to be"
	msgNegative    = "a width below zero"
	errDecoding    = "decoding %s: %w"
	errExtending   = "%s extends %s: %w"
	errVersion     = "%w: %s"
	errVersionText = "%w: %s: %w"
)

var (
	ErrFormat   = errors.New(msgFormat)
	ErrExtends  = errors.New(msgExtends)
	ErrCircular = errors.New(msgCircular)
	ErrVersion  = errors.New(msgVersion)
	ErrNull     = errors.New(msgNull)
	ErrNegative = errors.New(msgNegative)
)

var extensions = []string{extTOML, extYAML, extYML, extJSON}

// Config is what the configuration of a project says about formatting.
type Config struct {
	// Root is the directory of the project.
	Root       string
	PHPVersion token.Version
	Settings   Settings
	// Excludes are the files that are not formatted, besides those that the source excludes.
	Excludes []string
	Source   Source
}

// Source tells where the files of a project are.
type Source struct {
	// Workspace is what the paths and patterns are relative to: the root when it is empty, and otherwise a
	// directory from there.
	Workspace  string   `json:"workspace"`
	Paths      []string `json:"paths"`
	Includes   []string `json:"includes"`
	Patches    []string `json:"patches"`
	Excludes   []string `json:"excludes"`
	Extensions []string `json:"extensions"`
	Glob       Glob     `json:"glob"`
}

// Glob tells how the patterns of what is excluded are read.
type Glob struct {
	CaseInsensitive  bool `json:"case-insensitive"`
	LiteralSeparator bool `json:"literal-separator"`
	BackslashEscape  bool `json:"backslash-escape"`
	EmptyAlternates  bool `json:"empty-alternates"`
}

// document is a whole configuration. What formatting does not need is taken as it is.
type document struct {
	Schema                     jsontext.Value `json:"$schema"`
	Version                    *string        `json:"version"`
	Threads                    uint           `json:"threads"`
	StackSize                  uint           `json:"stack-size"`
	PHPVersion                 string         `json:"php-version"`
	AllowUnsupportedPHPVersion bool           `json:"allow-unsupported-php-version"`
	NoVersionCheck             bool           `json:"no-version-check"`
	VersionDriftFailLevel      jsontext.Value `json:"version-drift-fail-level"`
	Source                     Source         `json:"source"`
	ExtensionHosts             jsontext.Value `json:"extension-hosts"`
	LanguageServer             jsontext.Value `json:"language-server"`
	Linter                     jsontext.Value `json:"linter"`
	Parser                     jsontext.Value `json:"parser"`
	Formatter                  formatter      `json:"formatter"`
	Twig                       jsontext.Value `json:"twig"`
	Analyzer                   jsontext.Value `json:"analyzer"`
	Guard                      jsontext.Value `json:"guard"`
	EditorURL                  *string        `json:"editor-url"`
	ConfigFile                 *string        `json:"config-file"`
	ConfigFileIsExplicit       bool           `json:"config-file-is-explicit"`
	ConfigLayers               []string       `json:"config-layers"`
}

type formatter struct {
	Excludes []string `json:"excludes"`
	Preset   Preset   `json:"preset"`
	Settings `json:",inline"`
}

// UnmarshalJSONFrom puts the settings over those of the preset, which can come after them.
func (f *formatter) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	data, err := d.ReadValue()
	if err != nil {
		return err
	}
	var start struct {
		Preset Preset `json:"preset"`
	}
	if err := json.Unmarshal(data, &start); err != nil {
		return err
	}
	type plain formatter
	all := plain{Settings: start.Preset.Settings()}
	if err := json.Unmarshal(data, &all, d.Options()); err != nil {
		return err
	}
	if all.PrintWidth < 0 || all.TabWidth < 0 {
		return ErrNegative
	}
	*f = formatter(all)
	return nil
}

// Default is the configuration of a project without a configuration file. It has no paths, for which mago
// formats no file but those that it is given.
func Default(root string) Config {
	return Config{
		Root:       root,
		PHPVersion: token.PHP86,
		Settings:   DefaultSettings(),
		Source:     Source{Extensions: []string{extensionPHP}, Glob: Glob{BackslashEscape: true}},
	}
}

// Load reads the configuration of the project in a directory. When the project has none, that of the first
// of the other directories which has one counts, and Default when none has: mago looks in $XDG_CONFIG_HOME,
// in .config of the home of the user, and in the home itself. The environment does not count.
func Load(fsys fs.FS, root string, others ...string) (Config, error) {
	path, err := own(fsys, root)
	for _, dir := range others {
		if path != token.TextNone || err != nil {
			break
		}
		path, err = find(fsys, dir, FileName)
	}
	if err != nil {
		return Config{}, err
	}
	if path == token.TextNone {
		return Default(root), nil
	}
	return Read(fsys, root, path)
}

// Configured tells whether the project in a directory has a configuration of its own.
func Configured(fsys fs.FS, root string) (bool, error) {
	path, err := own(fsys, root)
	return path != token.TextNone, err
}

func own(fsys fs.FS, root string) (string, error) {
	path, err := find(fsys, root, FileName)
	if path != token.TextNone || err != nil {
		return path, err
	}
	return find(fsys, root, DistFileName)
}

// Read reads a configuration at a path of its own, for the project in a directory.
func Read(fsys fs.FS, root, path string) (Config, error) {
	l := layers{fsys: fsys, seen: map[string]bool{}}
	tree, err := l.read(path)
	if err != nil {
		return Config{}, err
	}
	c, err := decode(root, tree)
	if err != nil {
		return Config{}, fmt.Errorf(errDecoding, path, err)
	}
	return c, nil
}

// find gives the path of the configuration in a directory, which is empty when there is none.
func find(fsys fs.FS, dir, name string) (string, error) {
	for _, ext := range extensions {
		path := filepath.Join(dir, name+ext)
		_, err := fs.Stat(fsys, hostfs.Name(path))
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return token.TextNone, hostfs.ReadError(path, err)
		}
	}
	return token.TextNone, nil
}

// layers reads a configuration with those that it extends.
type layers struct {
	fsys fs.FS
	seen map[string]bool
}

func (l layers) read(path string) (map[string]any, error) {
	path = filepath.Clean(path)
	if l.seen[path] {
		return nil, ErrCircular
	}
	l.seen[path] = true
	tree, err := parse(l.fsys, path)
	if err != nil {
		return nil, err
	}
	extended, err := extends(tree)
	if err != nil {
		return nil, fmt.Errorf(errDecoding, path, err)
	}
	merged := map[string]any{}
	for _, entry := range extended {
		base, err := l.extended(filepath.Dir(path), entry)
		if err != nil {
			return nil, fmt.Errorf(errExtending, path, entry, err)
		}
		merge(merged, base)
	}
	merge(merged, tree)
	return merged, nil
}

// extended reads what an entry names, which gives nothing for a directory without a configuration.
func (l layers) extended(dir, entry string) (map[string]any, error) {
	path := entry
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, entry)
	}
	if hostfs.IsDir(l.fsys, path) {
		found, err := find(l.fsys, path, FileName)
		if err != nil || found == token.TextNone {
			return nil, err
		}
		path = found
	}
	return l.read(path)
}

func parse(fsys fs.FS, path string) (map[string]any, error) {
	var read func([]byte, *map[string]any) error
	switch strings.ToLower(filepath.Ext(path)) {
	case extTOML:
		read = func(data []byte, tree *map[string]any) error { return toml.Unmarshal(data, tree) }
	case extYAML, extYML:
		read = unmarshalYAML
	case extJSON:
		read = func(data []byte, tree *map[string]any) error {
			return json.Unmarshal(data, tree, asWritten, jsontext.AllowDuplicateNames(true))
		}
	default:
		return nil, fmt.Errorf(errDecoding, path, ErrFormat)
	}
	data, err := hostfs.ReadFile(fsys, path)
	if err != nil {
		return nil, hostfs.ReadError(path, err)
	}
	var tree map[string]any
	if err := read(data, &tree); err != nil {
		return nil, fmt.Errorf(errDecoding, path, err)
	}
	return tree, nil
}

// asWritten leaves numbers as they are written, for 120.0 is no width, and lets the last of several equal
// keys replace what the others have.
var asWritten = json.WithUnmarshalers(json.UnmarshalFromFunc(func(d *jsontext.Decoder, v *any) error {
	*v = nil
	if d.PeekKind() != jsontext.KindNumber {
		return errors.ErrUnsupported
	}
	number, err := d.ReadValue()
	*v = number.Clone()
	return err
}))

// keepFloats writes 120.0 so that it is still no whole number.
var keepFloats = json.WithMarshalers(json.MarshalToFunc(func(e *jsontext.Encoder, v float64) error {
	return e.WriteValue(strconv.AppendFloat(nil, v, floatFormat, -1, 64))
}))

func extends(tree map[string]any) ([]string, error) {
	value, has := tree[token.TextExtends]
	if !has {
		return nil, nil
	}
	delete(tree, token.TextExtends)
	entries, isList := value.([]any)
	if !isList {
		entries = []any{value}
	}
	paths := make([]string, len(entries))
	for i, entry := range entries {
		path, isText := entry.(string)
		if !isText {
			return nil, ErrExtends
		}
		paths[i] = path
	}
	return paths, nil
}

// merge puts a configuration over another one: tables are merged, lists joined, and other values replaced.
func merge(into, from map[string]any) {
	for key, value := range from {
		switch value := value.(type) {
		case map[string]any:
			if table, ok := into[key].(map[string]any); ok {
				merge(table, value)
				continue
			}
		case []any:
			if list, ok := into[key].([]any); ok {
				into[key] = append(list, value...)
				continue
			}
		}
		into[key] = value
	}
}

func decode(root string, tree map[string]any) (Config, error) {
	if settings, ok := tree[keyFormatter].(map[string]any); ok {
		maps.DeleteFunc(settings, func(key string, value any) bool { return value == nil && key != keyExcludes })
	}
	data, err := json.Marshal(tree, keepFloats)
	if err != nil {
		return Config{}, err
	}
	c := Default(root)
	d := document{PHPVersion: c.PHPVersion.String(), Source: c.Source, Formatter: formatter{Settings: c.Settings}}
	if err := json.Unmarshal(data, &d, json.RejectUnknownMembers(true), noNulls); err != nil {
		return Config{}, err
	}
	if c.PHPVersion, err = version(d.PHPVersion, d.AllowUnsupportedPHPVersion); err != nil {
		return Config{}, err
	}
	c.Settings, c.Excludes, c.Source = d.Formatter.Settings, d.Formatter.Excludes, d.Source
	return c, nil
}

var noNulls = json.WithUnmarshalers(json.JoinUnmarshalers(
	notNull[string](), notNull[bool](), notNull[uint](), notNull[[]string](),
	notNull[Source](), notNull[Glob](), notNull[formatter](),
))

func notNull[T any]() *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(d *jsontext.Decoder, _ *T) error {
		if d.PeekKind() == jsontext.KindNull {
			return ErrNull
		}
		return errors.ErrUnsupported
	})
}

// version reads a version as mago does, which takes one to three numbers.
func version(text string, allowUnsupported bool) (token.Version, error) {
	parts := strings.Split(text, token.VersionSeparator)
	numbers := [3]uint64{}
	if len(parts) > len(numbers) {
		return 0, fmt.Errorf(errVersion, ErrVersion, text)
	}
	for i, part := range parts {
		number, err := strconv.ParseUint(part, 10, 8)
		if err != nil {
			return 0, fmt.Errorf(errVersionText, ErrVersion, text, err)
		}
		numbers[i] = number
	}
	id := numbers[0]*token.MajorIDStep + numbers[1]*token.MinorIDStep + numbers[2]
	if !allowUnsupported && (id < minVersion || id > maxVersion) {
		return 0, fmt.Errorf(errVersion, ErrVersion, text)
	}
	return token.ParseVersion(strconv.FormatUint(numbers[0], 10) + token.VersionSeparator + strconv.FormatUint(numbers[1], 10))
}
