package mago

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	settingsCases = "testdata/settings.jsonl"
	filesCases    = "testdata/files.jsonl"
	projectDir    = "project"
	tomlFile      = FileName + extTOML
	yamlFile      = FileName + extYAML
	errAccepted   = "%v is read, and mago says %s"
	errRefused    = "%v: %v"
	errSettings   = "%v gives\n%s %s %q\nand not\n%s %s %q"
	errHas        = "with %s: Has(%s) is %v"
	errYAML       = "a YAML file gives %v"
)

func cases[T any](t *testing.T, path string) []T {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all []T
	for d := jsontext.NewDecoder(f); ; {
		var c T
		err := json.UnmarshalDecode(d, &c)
		if errors.Is(err, io.EOF) {
			return all
		}
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
	}
}

func projectOf(t *testing.T, files map[string]string) (fstest.MapFS, string) {
	t.Helper()
	root, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{}
	for name, text := range files {
		fsys[hostfs.Name(filepath.Join(root, name))] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys, root
}

// TestSettingsAreThoseOfTool has configurations with what mago config shows for them.
func TestSettingsAreThoseOfTool(t *testing.T) {
	type settingsCase struct {
		Files      map[string]string
		Refused    string
		PHPVersion string
		Excludes   []string
		Settings   jsontext.Value
	}
	for _, c := range cases[settingsCase](t, settingsCases) {
		fsys, root := projectOf(t, c.Files)
		config, err := Load(fsys, root)
		if c.Refused != token.TextNone {
			if err == nil {
				t.Errorf(errAccepted, c.Files, c.Refused)
			}
			continue
		}
		if err != nil {
			t.Errorf(errRefused, c.Files, err)
			continue
		}
		got, err := json.Marshal(config.Settings)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Settings.Compact(); err != nil {
			t.Fatal(err)
		}
		version := config.PHPVersion.String()
		if string(got) != string(c.Settings) || !strings.HasPrefix(c.PHPVersion, version+token.VersionSeparator) ||
			!slices.Equal(config.Excludes, c.Excludes) {
			t.Errorf(errSettings, c.Files, version, got, config.Excludes, c.PHPVersion, c.Settings, c.Excludes)
		}
	}
}

// TestFilesAreThoseOfTool has configurations with the files that mago format changed in a project.
func TestFilesAreThoseOfTool(t *testing.T) {
	type filesCase struct {
		Config, Refused string
		Files, Others   []string
	}
	for _, c := range cases[filesCase](t, filesCases) {
		fsys, root := projectOf(t, map[string]string{tomlFile: c.Config})
		config, err := Load(fsys, root)
		if err != nil {
			t.Fatal(err)
		}
		files, err := config.Files()
		if c.Refused != token.TextNone {
			if !errors.Is(err, ErrPattern) {
				t.Errorf(errAccepted, c.Config, c.Refused)
			}
			continue
		}
		if err != nil {
			t.Errorf(errRefused, c.Config, err)
			continue
		}
		for _, f := range slices.Concat(c.Files, c.Others) {
			if has := files.Has(f); has != slices.Contains(c.Files, f) {
				t.Errorf(errHas, c.Config, f, has)
			}
		}
	}
}

func TestYAMLIsRefused(t *testing.T) {
	fsys, root := projectOf(t, map[string]string{yamlFile: token.TextNone})
	if _, err := Load(fsys, root); !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), yamlFile) {
		t.Errorf(errYAML, err)
	}
}
