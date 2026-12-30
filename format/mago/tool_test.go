package mago

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	toolName      = "mago"
	toolCommand   = "format"
	toolSources   = "src"
	configText    = "php-version = \"8.5\"\n\n[source]\npaths = [\"src\"]\n\n[formatter]\npreset = \""
	configTextEnd = "\"\n"
	fileMode      = 0o600
	dirMode       = 0o700
	shownLength   = 1500
	msgNoTool     = "mago isn't installed: run just formatter"
	errTool       = "%v: %s"
	errChanged    = "%s: %v, and mago changes it"
	errEdits      = "%s: %v"
)

// TestFormatsAsTool formats the corpus with each preset and compares it with what mago makes of it.
func TestFormatsAsTool(t *testing.T) {
	tool, err := exec.LookPath(toolName)
	if err != nil {
		t.Skip(msgNoTool)
	}
	sources := map[string]string{}
	for _, path := range phpref.Corpus(t) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sources[path] = string(src)
	}
	for i := range presetNames {
		preset := Preset(i).String()
		t.Run(preset, func(t *testing.T) { compare(t, tool, preset, sources) })
	}
}

func compare(t *testing.T, tool, preset string, sources map[string]string) {
	root := t.TempDir()
	write(t, filepath.Join(root, tomlFile), configText+preset+configTextEnd)
	if err := os.Mkdir(filepath.Join(root, toolSources), dirMode); err != nil {
		t.Fatal(err)
	}
	copies := map[string]string{}
	for path, src := range sources {
		copies[path] = filepath.Join(root, toolSources, strconv.Itoa(len(copies))+token.TextSourceExtension)
		write(t, copies[path], src)
	}
	config, err := Load(hostfs.OS(), root)
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(tool, toolCommand)
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Logf(errTool, err, output[max(0, len(output)-shownLength):])
	}
	formatter := config.Formatter()
	for path, src := range sources {
		want, err := os.ReadFile(copies[path])
		if err != nil {
			t.Fatal(err)
		}
		got, err := formatter.Format(path, src)
		switch {
		case err != nil && src != string(want):
			t.Errorf(errChanged, path, err)
		case got != string(want):
			diff := golden.Diff(got, string(want))
			t.Errorf(errResult, path, diff[:min(len(diff), shownLength)])
		}
		if applied, err := format.Edits(src, got).Apply(src); err != nil || applied != got {
			t.Errorf(errEdits, path, err)
		}
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
}
