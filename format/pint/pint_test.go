package pint

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/format/csfixer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	filesCases = "testdata/files.jsonl"
	rulesCases = "testdata/rules.jsonl"
	baseName   = "base.json"
	errHas     = "with %s: Has(%s) is %v"
	errRules   = "%s over %q gives\n%s\nand not\n%s"
	fileMode   = 0o600
)

func cases[T any](t *testing.T, path string) []T {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var all []T
	for d := json.NewDecoder(bytes.NewReader(data)); d.More(); {
		var c T
		if err := d.Decode(&c); err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
	}
	return all
}

func TestFilesAreThoseOfTool(t *testing.T) {
	type filesCase struct {
		Config        json.RawMessage
		Files, Others []string
	}
	for _, c := range cases[filesCase](t, filesCases) {
		config, err := decode(filesCases, c.Config)
		if err != nil {
			t.Fatal(err)
		}
		files, err := config.Files()
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range slices.Concat(c.Files, c.Others) {
			if has := files.Has(f); has != slices.Contains(c.Files, f) {
				t.Errorf(errHas, c.Config, f, has)
			}
		}
	}
}

func TestRulesAreThoseOfTool(t *testing.T) {
	type rulesCase struct {
		Base, Config, Manifest string
		Rules                  csfixer.Settings
	}
	for _, c := range cases[rulesCase](t, rulesCases) {
		root := t.TempDir()
		write(t, filepath.Join(root, FileName), c.Config)
		if c.Base != token.TextNone {
			write(t, filepath.Join(root, baseName), c.Base)
		}
		if c.Manifest != token.TextNone {
			write(t, filepath.Join(root, composer.ManifestName), c.Manifest)
		}
		config, err := Load(hostfs.OS(), root)
		if err != nil {
			t.Fatal(err)
		}
		got, err := config.rules()
		if err != nil {
			t.Fatal(err)
		}
		want, err := c.Rules.Rules(nil)
		if err != nil {
			t.Fatal(err)
		}
		if g, w := marshal(t, got), marshal(t, want); g != w {
			t.Errorf(errRules, c.Config, c.Base, g, w)
		}
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
}

func marshal(t *testing.T, rules []csfixer.Rule) string {
	t.Helper()
	data, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
