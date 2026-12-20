package constevaltest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	NoReturn      = "no return"
	quoted        = "%q"
	pathPrefix    = "path "
	partFormat    = "%s %q"
	partsPrefix   = "parts "
	listSeparator = ", "
	itemArrow     = " => "
	arrayOpen     = "["
	arrayClose    = "]"
	incomplete    = " ..."
	floatPrefix   = "float "
	floatFormat   = 'g'
	floatBits     = 64
)

func Show(v consteval.Value) string {
	switch v.Kind() {
	case consteval.String:
		s, _ := v.Text()
		return fmt.Sprintf(quoted, s)
	case consteval.Path:
		p, _ := v.Path()
		return pathPrefix + p
	case consteval.Int:
		n, _ := v.Int()
		return strconv.FormatInt(n, 10)
	case consteval.Bool:
		b, _ := v.Bool()
		return strconv.FormatBool(b)
	case consteval.Composite:
		parts, _ := v.Parts()
		out := make([]string, len(parts))
		for i, p := range parts {
			out[i] = fmt.Sprintf(partFormat, p.Kind, p.Text)
		}
		return partsPrefix + strings.Join(out, listSeparator)
	case consteval.Float:
		f, _ := v.Float()
		return floatPrefix + strconv.FormatFloat(f, floatFormat, -1, floatBits)
	case consteval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			parts = append(parts, Show(item.Key)+itemArrow+Show(item.Value))
		}
		shown := strings.Join(parts, listSeparator)
		if !v.Complete() {
			shown += incomplete
		}
		return arrayOpen + shown + arrayClose
	}
	return v.Kind().String()
}

func Interpret(t *testing.T, src string, opts consteval.Options) string {
	t.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.NewInterpreter(src, names.Resolve(tree, src), opts).Run(tree)
	if !ok {
		return NoReturn
	}
	return Show(v)
}
