package pint

import (
	"bytes"
	"encoding/json"
	"strconv"

	"github.com/stubbedev/phpkit/format/csfixer"
	"github.com/stubbedev/phpkit/token"
)

// replaced puts one JSON value over another as array_replace_recursive does: what both have as an
// object or a list is gone through in turn, and the items of a list go by their place in it.
func replaced(base, over json.RawMessage) (json.RawMessage, error) {
	below, isBase, err := members(base)
	if err != nil {
		return nil, err
	}
	above, isOver, err := members(over)
	if err != nil {
		return nil, err
	}
	if !isBase || !isOver {
		return over, nil
	}
	for _, m := range above {
		for _, b := range below {
			if b.Name == m.Name {
				if m.Value, err = replaced(b.Value, m.Value); err != nil {
					return nil, err
				}
			}
		}
		below = below.With(m)
	}
	return encoded(below)
}

// members gives what an object or a list has, and false for any other value.
func members(value json.RawMessage) (csfixer.Settings, bool, error) {
	value = bytes.TrimSpace(value)
	switch value[0] {
	case token.CharLeftBrace:
		var all csfixer.Settings
		err := json.Unmarshal(value, &all)
		return all, true, err
	case token.CharLeftBracket:
		var items []json.RawMessage
		if err := json.Unmarshal(value, &items); err != nil {
			return nil, false, err
		}
		all := make(csfixer.Settings, len(items))
		for i, item := range items {
			all[i] = csfixer.Setting{Name: strconv.Itoa(i), Value: item}
		}
		return all, true, nil
	default:
		return nil, false, nil
	}
}

func isList(all csfixer.Settings) bool {
	for i, m := range all {
		if m.Name != strconv.Itoa(i) {
			return false
		}
	}
	return true
}

func encoded(all csfixer.Settings) (json.RawMessage, error) {
	list := isList(all)
	open, end := byte(token.CharLeftBrace), byte(token.CharRightBrace)
	if list {
		open, end = token.CharLeftBracket, token.CharRightBracket
	}
	out := []byte{open}
	for i, m := range all {
		if i > 0 {
			out = append(out, token.CharComma)
		}
		if !list {
			name, err := json.Marshal(m.Name)
			if err != nil {
				return nil, err
			}
			out = append(append(out, name...), token.CharColon)
		}
		out = append(out, m.Value...)
	}
	return append(out, end), nil
}
