package pint

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/format/csfixer"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	toolScript   = "testdata/format.php"
	toolAutoload = "../../testdata/fixer/vendor/autoload.php"
	presetsFile  = "presets.json"
	sampled      = 8
	processes    = 4
	shownLines   = 9
	msgNoTool    = "the tool isn't installed: run just formatter"
	errRefused   = "%s: %v, and the tool refused it: %v"
	errDiffers   = "%s:\n%s"
	errEdits     = "%s: %v"
)

// TestFormatsAsTool formats a part of the corpus with each preset and compares it with what the tool makes.
// The script applies the rules without the command around them, which is what refuses a file whose comments
// turn off a rule that is not on; the package csfixer has that recorded.
func TestFormatsAsTool(t *testing.T) {
	autoload, err := filepath.Abs(toolAutoload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(autoload); err != nil {
		t.Skip(msgNoTool)
	}
	php := phpref.LocalPHP(t, token.PHP85)
	presets, err := filepath.Abs(presetsFile)
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(toolScript)
	if err != nil {
		t.Fatal(err)
	}
	parts := make([]map[string]string, processes)
	for i := range parts {
		parts[i] = map[string]string{}
	}
	for i, path := range phpref.Corpus(t) {
		if i%sampled != 0 {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parts[i/sampled%processes][path] = string(src)
	}
	for _, preset := range []string{PresetPSR12, PresetPER, PresetLaravel, PresetSymfony} {
		for _, sources := range parts {
			t.Run(preset, func(t *testing.T) {
				t.Parallel()
				compare(t, preset, sources, php.Run(t, string(script), sources, autoload, presets, preset))
			})
		}
	}
}

func compare(t *testing.T, preset string, sources, made map[string]string) {
	f, err := Config{Preset: preset}.Formatter(token.PHP85)
	if err != nil {
		t.Error(err)
		return
	}
	for path, src := range sources {
		want, err := base64.StdEncoding.DecodeString(made[path])
		if err != nil {
			t.Error(err)
			return
		}
		got, err := f.Format(path, src)
		if errors.Is(err, csfixer.ErrIgnored) {
			continue
		}
		if refused := len(want) == 0 && src != token.TextNone; refused || err != nil {
			if !refused || err == nil {
				t.Errorf(errRefused, path, err, refused)
			}
			continue
		}
		if got.Source != string(want) {
			t.Errorf(errDiffers, path, firstLines(golden.Diff(got.Source, string(want))))
		}
		if applied, err := format.Edits(src, got.Source).Apply(src); err != nil || applied != got.Source {
			t.Errorf(errEdits, path, err)
		}
	}
}

func firstLines(text string) string {
	lines := strings.SplitN(text, token.TextNewline, shownLines+1)
	return strings.Join(lines[:min(len(lines), shownLines)], token.TextNewline)
}
