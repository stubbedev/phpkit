package csfixer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	msgOption     = "an option that is not known or has a value it cannot have"
	errOption     = "rule %s: %w: %s"
	errOptions    = "rule %s: %w"
	optionIs      = "%s is %v"
	optionIsNot   = "%s is %v and not one of %s"
	optionUnknown = "%s"
	listSeparator = ", "
	emptyList     = "[]"
)

// ErrOption is given for a rule with an option that PHP CS Fixer does not take.
var ErrOption = errors.New(msgOption)

// options are those that a rule is given. A rule asks for each that it knows, with the value that it
// has when it is not given; done then tells what is wrong with them.
type options struct {
	rule  string
	raw   []byte
	given map[string]any
	asked map[string]bool
	wrong []error
}

func newOptions(r Rule) (*options, error) {
	o := &options{rule: r.Name, asked: map[string]bool{}}
	text := bytes.TrimSpace(r.Options)
	if len(text) == 0 || string(text) == emptyList {
		return o, nil
	}
	o.raw = text
	if err := json.Unmarshal(text, &o.given); err != nil {
		return nil, fmt.Errorf(errOptions, r.Name, err)
	}
	return o, nil
}

func (o *options) refuse(format string, args ...any) {
	o.wrong = append(o.wrong, fmt.Errorf(errOption, o.rule, ErrOption, fmt.Sprintf(format, args...)))
}

func (o *options) done() error {
	for _, name := range slices.Sorted(maps.Keys(o.given)) {
		if !o.asked[name] {
			o.refuse(optionUnknown, name)
		}
	}
	return errors.Join(o.wrong...)
}

// value gives an option as JSON has it, and false when it is not given.
func (o *options) value(name string) (any, bool) {
	o.asked[name] = true
	v, ok := o.given[name]
	return v, ok
}

func optionOf[T any](o *options, name string, otherwise T) T {
	v, ok := o.value(name)
	if !ok {
		return otherwise
	}
	as, ok := v.(T)
	if !ok {
		o.refuse(optionIs, name, v)
		return otherwise
	}
	return as
}

func (o *options) flag(name string, otherwise bool) bool {
	return optionOf(o, name, otherwise)
}

func (o *options) text(name, otherwise string) string {
	return optionOf(o, name, otherwise)
}

func (o *options) number(name string, otherwise int) int {
	return int(optionOf(o, name, float64(otherwise)))
}

// choice gives an option that has one of several values.
func (o *options) choice(name, otherwise string, allowed ...string) string {
	v := o.text(name, otherwise)
	if v != otherwise && !slices.Contains(allowed, v) {
		o.refuse(optionIsNot, name, v, strings.Join(allowed, listSeparator))
	}
	return v
}

// texts gives an option that is a list. Its items are some of those allowed, or any when that is nil.
func (o *options) texts(name string, otherwise, allowed []string) []string {
	v, ok := o.value(name)
	if !ok {
		return otherwise
	}
	list, ok := v.([]any)
	if !ok {
		o.refuse(optionIs, name, v)
		return otherwise
	}
	texts := make([]string, 0, len(list))
	for _, item := range list {
		text, ok := item.(string)
		if !ok || allowed != nil && !slices.Contains(allowed, text) {
			o.refuse(optionIsNot, name, item, strings.Join(allowed, listSeparator))
			continue
		}
		texts = append(texts, text)
	}
	return texts
}

// table gives an option that has names with a value each, as JSON has them.
func (o *options) table(name string) map[string]any {
	v, ok := o.value(name)
	if !ok {
		return nil
	}
	if list, isList := v.([]any); isList && len(list) == 0 {
		return map[string]any{}
	}
	table, ok := v.(map[string]any)
	if !ok {
		o.refuse(optionIs, name, v)
	}
	return table
}

// tableNames gives the names of a table that is given, in the order that it has them.
func (o *options) tableNames(name string) []string {
	var tables map[string]json.RawMessage
	if err := json.Unmarshal(o.raw, &tables); err != nil {
		return nil
	}
	table := json.NewDecoder(bytes.NewReader(tables[name]))
	if start, err := table.Token(); err != nil || start != json.Delim(token.CharLeftBrace) {
		return nil
	}
	var names []string
	for table.More() {
		key, err := table.Token()
		if err != nil {
			return nil
		}
		if text, ok := key.(string); ok && !slices.Contains(names, text) {
			names = append(names, text)
		}
		var value json.RawMessage
		if err := table.Decode(&value); err != nil {
			return nil
		}
	}
	return names
}
