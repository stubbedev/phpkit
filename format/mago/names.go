package mago

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	msgValue = "a value that mago does not have"
	errValue = "%w: %s, and not one of %s"
	listSep  = ", "
	nameEnd  = " "
)

// ErrValue is given for the name of a value that a setting cannot have.
var ErrValue = errors.New(msgValue)

// names has the names of the values of a type, in their order. Each text is the name that mago writes and,
// after spaces, the others that it reads.
type names []string

func (n names) name(value uint8) string {
	name, _, _ := strings.Cut(n[value], nameEnd)
	return name
}

func (n names) read(text string) (uint8, error) {
	at := slices.IndexFunc(n, func(all string) bool { return slices.Contains(strings.Fields(all), text) })
	if at < 0 {
		return 0, fmt.Errorf(errValue, ErrValue, text, n.list())
	}
	return uint8(at), nil
}

func (n names) list() string {
	all := make([]string, len(n))
	for i := range n {
		all[i] = n.name(uint8(i))
	}
	return strings.Join(all, listSep)
}
