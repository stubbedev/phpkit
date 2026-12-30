package csfixer

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	engineCases   = "testdata/engine.jsonl"
	failsRule     = "unknown rule"
	failsSet      = "unknown set"
	failsOption   = "option"
	failsSetting  = "setting"
	failsIgnored  = "ignored"
	errSet        = "%s: %v"
	errEngine     = "%s\nbecomes\n%s\nand not\n%s"
	errEngineFail = "%s\nwith %v gives the error %v and not that of %q"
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
		rules, err := Settings{{Name: name, Value: json.RawMessage(valueTrue)}}.Rules()
		if err != nil {
			t.Error(err)
			continue
		}
		if _, err := New(DefaultStyle(), rules); err != nil {
			t.Errorf(errSet, name, err)
		}
	}
}

func formatWith(c engineCase) (Result, error) {
	rules, err := c.Rules.Rules()
	if err != nil {
		return Result{}, err
	}
	f, err := New(DefaultStyle(), rules)
	if err != nil {
		return Result{}, err
	}
	return f.Format(caseFile, c.Source)
}
