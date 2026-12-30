package csfixer

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/token"
)

const (
	setPrefix      = "@"
	msgUnknownSet  = "a set of rules that is not known"
	msgSetting     = "a rule is on, off or has options, and a set of rules is on or off"
	msgNoObject    = "not an object"
	errSetting     = "%w: %s is %s"
	errSettingName = "%s: %w"
)

var (
	ErrUnknownSet = errors.New(msgUnknownSet)
	// ErrSetting is given for a rule or a set of rules that is neither on nor off and has no options.
	ErrSetting = errors.New(msgSetting)

	errNoObject = errors.New(msgNoObject)
)

// Setting turns a rule, or a set of rules, on or off: Value is true, false or the options of a rule.
type Setting struct {
	Name  string
	Value json.RawMessage
}

// Settings are the rules as a configuration has them. A later one counts more than one before it, also
// for the rules of a set.
type Settings []Setting

// UnmarshalJSON reads an object, and an empty list as one, as PHP does.
func (s *Settings) UnmarshalJSON(data []byte) error {
	*s = (*s)[:0]
	if string(bytes.Join(bytes.Fields(data), nil)) == emptyList {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if start, err := d.Token(); err != nil {
		return err
	} else if start != json.Delim(token.CharLeftBrace) {
		return errNoObject
	}
	for d.More() {
		name, err := d.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return err
		}
		*s = s.With(Setting{Name: name.(string), Value: value})
	}
	return nil
}

// With gives the settings with others put over them: one that is there already keeps its place.
func (s Settings) With(others ...Setting) Settings {
	merged := slices.Clone(s)
	for _, o := range others {
		if at := slices.IndexFunc(merged, func(m Setting) bool { return m.Name == o.Name }); at >= 0 {
			merged[at] = o
			continue
		}
		merged = append(merged, o)
	}
	return merged
}

type ruleSet struct {
	Sets  []string
	Rules map[string]json.RawMessage
}

//go:embed sets.json
var setsData []byte

var ruleSets = sync.OnceValue(func() map[string]ruleSet {
	var sets map[string]ruleSet
	if err := json.Unmarshal(setsData, &sets); err != nil {
		panic(err)
	}
	return sets
})

// Rules gives the rules that are on in the end, in the order of their names. Sets such as @auto go by the
// composer.json of the project, which is nil when there is none.
func (s Settings) Rules(manifest []byte) ([]Rule, error) {
	on := map[string]json.RawMessage{}
	var wrong []error
	for _, setting := range s {
		if err := setting.apply(on, manifest); err != nil {
			wrong = append(wrong, err)
		}
	}
	rules := make([]Rule, 0, len(on))
	for _, name := range slices.Sorted(maps.Keys(on)) {
		rules = append(rules, Rule{Name: name, Options: on[name]})
	}
	return rules, errors.Join(wrong...)
}

func (s Setting) apply(on map[string]json.RawMessage, manifest []byte) error {
	value := string(bytes.TrimSpace(s.Value))
	isSet := strings.HasPrefix(s.Name, setPrefix)
	switch {
	case isSet && (value == valueTrue || value == valueFalse):
		return applySet(on, s.Name, value == valueTrue, manifest)
	case value == valueTrue:
		on[s.Name] = nil
	case value == valueFalse:
		delete(on, s.Name)
	case isSet || value == token.TextNone || value[0] != token.CharLeftBrace && value[0] != token.CharLeftBracket:
		return fmt.Errorf(errSetting, ErrSetting, s.Name, value)
	default:
		on[s.Name] = s.Value
	}
	return nil
}

func applySet(on map[string]json.RawMessage, name string, enabled bool, manifest []byte) error {
	if sets, ok := automatic[name]; ok {
		for _, set := range sets {
			if err := applySet(on, set, enabled, manifest); err != nil && !errors.Is(err, ErrNoMigration) {
				return err
			}
		}
		return nil
	}
	if m, ok := migrations[name]; ok {
		set, err := m.set(manifest)
		if err != nil {
			return fmt.Errorf(errSettingName, name, err)
		}
		name = set
	}
	set, ok := ruleSets()[name]
	if !ok {
		return fmt.Errorf(errRule, ErrUnknownSet, name)
	}
	for _, nested := range set.Sets {
		if err := applySet(on, nested, enabled, manifest); err != nil {
			return fmt.Errorf(errSettingName, name, err)
		}
	}
	for rule, value := range set.Rules {
		if !enabled {
			delete(on, rule)
			continue
		}
		if err := (Setting{Name: rule, Value: value}).apply(on, manifest); err != nil {
			return err
		}
	}
	return nil
}
