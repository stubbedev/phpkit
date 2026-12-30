package laravel

import (
	"strings"

	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	componentClasses = `View\Components\`
	componentPrefix  = componentsDir + keySeparator
	componentIndex   = "index"
	directiveProps   = "@props"
	wordMarks        = "-_ "
)

// tags gives what the components of a template render. Those of packages are not known.
func (app *App) tags(src string) (found []naming.Tag) {
	for _, c := range app.directives.Components(src) {
		if !strings.Contains(c.Name, namespaceSeparator) && c.Name != token.TextNone {
			found = append(found, tagOf(c))
		}
	}
	return found
}

func tagOf(c blade.Component) naming.Tag {
	view := componentPrefix + c.Name
	last := c.Name[strings.LastIndex(c.Name, keySeparator)+1:]
	pieces := strings.Split(c.Name, keySeparator)
	for i, piece := range pieces {
		pieces[i] = recased(camel(piece), token.UpperASCII)
	}
	class := appNamespace + componentClasses + strings.Join(pieces, token.TextNamespaceSeparator)
	tag := naming.Tag{
		Views:   []string{view, view + keySeparator + componentIndex, view + keySeparator + last},
		Classes: []string{class, class + token.TextNamespaceSeparator + pieces[len(pieces)-1]},
		At:      c.At,
		Prefix:  componentPrefix,
		Open:    c.Open,
	}
	for _, a := range c.Attributes {
		v := naming.TagVariable{Name: camel(a.Name), At: a.At}
		switch a.Kind {
		case blade.Text:
			v.Type = func(dst *types.Arena) types.Type { return dst.String(0) }
		case blade.Flag:
			v.Type = func(dst *types.Arena) types.Type { return dst.True() }
		}
		tag.Passed = append(tag.Passed, v)
	}
	for _, name := range c.Slots {
		tag.Passed = append(tag.Passed, naming.TagVariable{Name: camel(name), Type: func(dst *types.Arena) types.Type { return dst.Named(classSlot, types.Exact) }})
	}
	return tag
}

// camel is Str::camel(): font-size becomes fontSize.
func camel(name string) string {
	var out strings.Builder
	for word := range strings.FieldsFuncSeq(name, func(r rune) bool { return strings.ContainsRune(wordMarks, r) }) {
		if out.Len() == 0 {
			out.WriteString(recased(word, token.LowerASCII))
		} else {
			out.WriteString(recased(word, token.UpperASCII))
		}
	}
	return out.String()
}

func recased(word string, first func(byte) byte) string {
	if word == token.TextNone {
		return word
	}
	return string(first(word[0])) + word[1:]
}
