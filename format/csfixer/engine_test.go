package csfixer

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	engineCases  = "testdata/engine.jsonl"
	failsRule    = "unknown rule"
	failsSet     = "unknown set"
	failsOption  = "option"
	failsSetting = "setting"
	failsIgnored = "ignored"
	errSet       = "%s: %v"
	errSets      = "with %s\n%s is not what the tool has: %v"

	automaticCases    = "testdata/auto.jsonl"
	noMigrationOfTool = "UnresolvableAutoRuleSetConfigurationException"
	errEngine         = "%s\nbecomes\n%s\nand not\n%s"
	errEngineFail     = "%s\nwith %v gives the error %v and not that of %q"
)

var failures = map[string]error{
	failsRule:    ErrUnknownRule,
	failsSet:     ErrUnknownSet,
	failsOption:  ErrOption,
	failsSetting: ErrSetting,
	failsIgnored: ErrIgnored,
}

type engineCase struct {
	Rules                 Settings
	Source, Result, Error string
}

// TestEngine has files with comments that turn rules off, of which the results are those of the command
// of PHP CS Fixer, and what is an error.
func TestEngine(t *testing.T) {
	f, err := os.Open(engineCases)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		var c engineCase
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		made, err := formatWith(c)
		if want := failures[c.Error]; c.Error != token.TextNone && (err == nil || !errors.Is(err, want) && want != nil) {
			t.Errorf(errEngineFail, c.Source, c.Rules, err, c.Error)
		}
		if c.Error == token.TextNone && (err != nil || made.Source != c.Result) {
			t.Errorf(errEngine, c.Source, made.Source, c.Result)
		}
	}
}

// TestEverySetIsKnown has no set with a rule or an option that phpkit does not know.
func TestEverySetIsKnown(t *testing.T) {
	for name := range ruleSets() {
		rules, err := Settings{{Name: name, Value: json.RawMessage(valueTrue)}}.Rules(nil)
		if err != nil {
			t.Error(err)
			continue
		}
		if _, err := New(DefaultStyle(), rules); err != nil {
			t.Errorf(errSet, name, err)
		}
	}
}

// TestAutomaticSets has files composer.json with the sets that those which go by it are for PHP CS Fixer, or
// the name of the exception.
func TestAutomaticSets(t *testing.T) {
	f, err := os.Open(automaticCases)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		var c struct {
			Manifest *string
			Sets     map[string]any
		}
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		var manifest []byte
		if c.Manifest != nil {
			manifest = []byte(*c.Manifest)
		}
		for name, want := range c.Sets {
			got, err := Settings{{Name: name, Value: json.RawMessage(valueTrue)}}.Rules(manifest)
			sets, resolved := want.([]any)
			if !resolved {
				if err == nil || want == noMigrationOfTool && !errors.Is(err, ErrNoMigration) {
					t.Errorf(errSets, lines.Text(), name, err)
				}
				continue
			}
			var settings Settings
			for _, set := range sets {
				settings = append(settings, Setting{Name: set.(string), Value: json.RawMessage(valueTrue)})
			}
			rules, errSettings := settings.Rules(nil)
			if err := errors.Join(err, errSettings); err != nil || !reflect.DeepEqual(got, rules) {
				t.Errorf(errSets, lines.Text(), name, err)
			}
		}
	}
}

func formatWith(c engineCase) (Result, error) {
	rules, err := c.Rules.Rules(nil)
	if err != nil {
		return Result{}, err
	}
	f, err := New(DefaultStyle(), rules)
	if err != nil {
		return Result{}, err
	}
	return f.Format(caseFile, c.Source)
}
