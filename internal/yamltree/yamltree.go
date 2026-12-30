// Package yamltree reads the maps and lists of a YAML document that a tool is configured with.
package yamltree

import (
	"iter"

	"go.yaml.in/yaml/v3"

	"github.com/stubbedev/phpkit/token"
)

const nullTag = "!!null"

// Parse gives the root of a document, which has no Content when the document is empty.
func Parse(src string) (*yaml.Node, error) {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(src), &document); err != nil {
		return nil, err
	}
	if len(document.Content) == 0 {
		return &yaml.Node{}, nil
	}
	return document.Content[0], nil
}

// Entries gives the keys of a map in the order they are written, and nothing for what is no map.
func Entries(n *yaml.Node) iter.Seq2[string, *yaml.Node] {
	return func(yield func(string, *yaml.Node) bool) {
		if n = followed(n); n == nil || n.Kind != yaml.MappingNode {
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if !yield(n.Content[i].Value, followed(n.Content[i+1])) {
				return
			}
		}
	}
}

// Get gives what a map has at the keys, one in the other, and nil when it has nothing there.
func Get(n *yaml.Node, keys ...string) *yaml.Node {
	for _, key := range keys {
		var next *yaml.Node
		for name, value := range Entries(n) {
			if name == key {
				next = value
			}
		}
		n = next
	}
	return n
}

// Text gives a scalar, and an empty text for what is none.
func Text(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag == nullTag {
		return token.TextNone
	}
	return n.Value
}

// Texts gives the scalars of a list, or the one that stands in place of a list.
func Texts(n *yaml.Node) []string {
	if n = followed(n); n == nil {
		return nil
	}
	if text := Text(n); text != token.TextNone {
		return []string{text}
	}
	var out []string
	if n.Kind == yaml.SequenceNode {
		for _, item := range n.Content {
			if text := Text(followed(item)); text != token.TextNone {
				out = append(out, text)
			}
		}
	}
	return out
}

func followed(n *yaml.Node) *yaml.Node {
	if n != nil && n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}
