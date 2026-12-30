package mago

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	formatCases = "testdata/cases.jsonl"
	errCase     = "%s: %v"
	errResult   = "%s:\n%s"
)

type formatCase struct {
	Name     string         `json:"name"`
	Version  string         `json:"version"`
	Settings jsontext.Value `json:"settings"`
	Before   string         `json:"before"`
	// After is not there when the source stays as it is.
	After *string `json:"after"`
	// Base64 is set for a source that is not UTF-8.
	Base64 bool `json:"base64"`
}

// TestFormat has the cases of the tests of mago 1.74.0 with their settings.
func TestFormat(t *testing.T) {
	for _, c := range cases[formatCase](t, formatCases) {
		version, err := token.ParseVersion(c.Version)
		if err != nil {
			t.Fatal(err)
		}
		var preset struct {
			Preset Preset `json:"preset"`
		}
		if err := json.Unmarshal(c.Settings, &preset); err != nil {
			t.Fatal(err)
		}
		set := preset.Preset.Settings()
		if err := json.Unmarshal(c.Settings, &set); err != nil {
			t.Fatal(err)
		}
		want := c.Before
		if c.After != nil {
			want = *c.After
		}
		source := c.text(t, c.Before)
		got, err := New(version, set).Format(c.Name, source)
		if err != nil {
			t.Errorf(errCase, c.Name, err)
		} else if want = c.text(t, want); got != want {
			t.Errorf(errResult, c.Name, golden.Diff(got, want))
		}
	}
}

func (c formatCase) text(t *testing.T, text string) string {
	if !c.Base64 {
		return text
	}
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
