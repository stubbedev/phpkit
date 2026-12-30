package mago

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/stubbedev/phpkit/token"
)

const (
	yamlTagNull  = "!!null"
	yamlTagBool  = "!!bool"
	yamlTagInt   = "!!int"
	yamlTagFloat = "!!float"
	yamlTagText  = "!!str"
	yamlTagMap   = "!!map"
	yamlTagList  = "!!seq"

	yamlNullWords     = "~ null Null NULL"
	yamlTrueWords     = "true True TRUE"
	yamlFalseWords    = "false False FALSE"
	yamlInfinityWords = ".inf .Inf .INF"
	yamlNaNWords      = ".nan .NaN .NAN"

	yamlHexadecimal = "0x"
	yamlOctal       = "0o"
	yamlBinary      = "0b"

	// maxYAMLNodes is more than a configuration has, and ends one whose aliases contain themselves.
	maxYAMLNodes = 1 << 20

	yamlPlus   = "+"
	yamlMinus  = "-"
	yamlSigns  = yamlPlus + yamlMinus
	yamlDigits = "0123456789"
	// yamlNoFloat has what strconv takes in a number and YAML does not.
	yamlNoFloat = "xX_pP"

	msgYAML     = "YAML that mago does not take"
	errYAMLNode = "%w: line %d: %s"
	yamlSeveral = "a second document"
	yamlKey     = "a key that is no text"
	yamlLarge   = "too many values"
)

// ErrYAML is given for YAML that can be read, but that mago has no value for.
var ErrYAML = errors.New(msgYAML)

var (
	yamlNulls      = strings.Fields(yamlNullWords)
	yamlTrues      = strings.Fields(yamlTrueWords)
	yamlFalses     = strings.Fields(yamlFalseWords)
	yamlInfinities = strings.Fields(yamlInfinityWords)
	yamlNaNs       = strings.Fields(yamlNaNWords)

	yamlBases = [...]struct {
		prefix string
		base   int
	}{{yamlHexadecimal, 16}, {yamlOctal, 8}, {yamlBinary, 2}}
)

// unmarshalYAML reads a document as mago does. That is not what the package yaml makes of one: text such as
// yes, 0100 or 2024-01-01 stays text, << is a key like any other, and the last of several equal keys counts.
func unmarshalYAML(data []byte, tree *map[string]any) error {
	d := yaml.NewDecoder(bytes.NewReader(data))
	var document, second yaml.Node
	if err := d.Decode(&document); errors.Is(err, io.EOF) {
		return ErrNull
	} else if err != nil {
		return err
	}
	if err := d.Decode(&second); err == nil {
		return yamlError(&second, yamlSeveral)
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	r := yamlReader{left: maxYAMLNodes}
	value, err := r.value(document.Content[0])
	if err != nil {
		return err
	}
	table, ok := value.(map[string]any)
	if !ok {
		return yamlError(document.Content[0], document.Content[0].Tag)
	}
	*tree = table
	return nil
}

func yamlError(n *yaml.Node, what string) error {
	return fmt.Errorf(errYAMLNode, ErrYAML, n.Line, what)
}

type yamlReader struct {
	// left is how many more values there may be.
	left int
}

func (r *yamlReader) value(n *yaml.Node) (any, error) {
	if r.left--; r.left < 0 {
		return nil, yamlError(n, yamlLarge)
	}
	switch n.Kind {
	case yaml.AliasNode:
		return r.value(n.Alias)
	case yaml.MappingNode:
		return r.table(n)
	case yaml.SequenceNode:
		return r.list(n)
	default:
		return yamlScalar(n)
	}
}

func (r *yamlReader) table(n *yaml.Node) (any, error) {
	if n.ShortTag() != yamlTagMap {
		return nil, yamlError(n, n.Tag)
	}
	table := make(map[string]any, len(n.Content)/2)
	for i := 0; i < len(n.Content); i += 2 {
		key := n.Content[i]
		if key.Kind == yaml.AliasNode {
			key = key.Alias
		}
		if key.Kind != yaml.ScalarNode {
			return nil, yamlError(key, yamlKey)
		}
		value, err := r.value(n.Content[i+1])
		if err != nil {
			return nil, err
		}
		table[key.Value] = value
	}
	return table, nil
}

func (r *yamlReader) list(n *yaml.Node) (any, error) {
	if n.ShortTag() != yamlTagList {
		return nil, yamlError(n, n.Tag)
	}
	list := make([]any, len(n.Content))
	for i, item := range n.Content {
		value, err := r.value(item)
		if err != nil {
			return nil, err
		}
		list[i] = value
	}
	return list, nil
}

func yamlScalar(n *yaml.Node) (any, error) {
	if n.Style&yaml.TaggedStyle != 0 {
		return yamlTagged(n)
	}
	if n.Style != 0 {
		return n.Value, nil
	}
	if n.Value == token.TextNone || slices.Contains(yamlNulls, n.Value) {
		return nil, nil
	}
	if value, ok := yamlBool(n.Value); ok {
		return value, nil
	}
	if value, ok := yamlInteger(n.Value); ok {
		return value, nil
	}
	if value, ok := yamlFloat(n.Value); ok && !hasLeadingZero(n.Value) {
		return value, nil
	}
	return n.Value, nil
}

func yamlTagged(n *yaml.Node) (any, error) {
	var value any
	ok := false
	switch n.ShortTag() {
	case yamlTagText:
		return n.Value, nil
	case yamlTagNull:
		ok = slices.Contains(yamlNulls, n.Value)
	case yamlTagBool:
		value, ok = yamlBool(n.Value)
	case yamlTagInt:
		value, ok = yamlInteger(n.Value)
	case yamlTagFloat:
		value, ok = yamlFloat(n.Value)
	}
	if !ok {
		return nil, yamlError(n, n.Tag+oneSpace+n.Value)
	}
	return value, nil
}

func yamlBool(text string) (value, ok bool) {
	value = slices.Contains(yamlTrues, text)
	return value, value || slices.Contains(yamlFalses, text)
}

func yamlInteger(text string) (any, bool) {
	digits, negative := strings.CutPrefix(text, yamlMinus)
	if !negative {
		digits = strings.TrimPrefix(text, yamlPlus)
	}
	base := 10
	for _, b := range yamlBases {
		if rest, ok := strings.CutPrefix(digits, b.prefix); ok {
			digits, base = rest, b.base
			break
		}
	}
	if base == 10 && hasLeadingZero(text) {
		return nil, false
	}
	if !negative {
		number, err := strconv.ParseUint(digits, base, 64)
		return number, err == nil
	}
	if strings.HasPrefix(digits, yamlPlus) || strings.HasPrefix(digits, yamlMinus) {
		return nil, false
	}
	number, err := strconv.ParseInt(yamlMinus+digits, base, 64)
	return number, err == nil
}

// yamlFloat reads a number, which is null when it is infinite or none: the tree of mago is one of JSON.
func yamlFloat(text string) (any, bool) {
	if slices.Contains(yamlInfinities, strings.TrimPrefix(strings.TrimPrefix(text, yamlPlus), yamlMinus)) || slices.Contains(yamlNaNs, text) {
		return nil, true
	}
	if strings.ContainsAny(text, yamlNoFloat) {
		return nil, false
	}
	number, err := strconv.ParseFloat(text, 64)
	return number, err == nil && !math.IsInf(number, 0) && !math.IsNaN(number)
}

// hasLeadingZero tells whether a text is digits of which the first is a zero that is not needed.
func hasLeadingZero(text string) bool {
	digits := strings.TrimLeft(text, yamlSigns)
	return len(digits) > 1 && strings.HasPrefix(digits, yamlDigits[:1]) && strings.Trim(digits, yamlDigits) == token.TextNone
}
