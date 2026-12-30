package wordpress

import (
	"fmt"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/plugins/wordpress/internal/stubfile"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type globalTypes struct {
	arena  *types.Arena
	byName map[string]types.Type
}

var globals = sync.OnceValue(func() globalTypes {
	src := mustEmbedded(stubfile.Globals)
	g := globalTypes{arena: types.NewArena(), byName: map[string]types.Type{}}
	var doc phpdoc.Doc
	doc.Parse(src, ast.Span{Start: uint32(strings.Index(src, token.TextDocCommentStart)), End: uint32(len(src))})
	for tag := range doc.TagsOf(phpdoc.TagVar) {
		t, err := g.arena.FromDoc(tag.Type, types.GlobalScope{})
		if err != nil {
			panic(fmt.Errorf(errGlobal, tag.Variable.Text(src), err))
		}
		g.byName[strings.TrimPrefix(tag.Variable.Text(src), token.TextVariablePrefix)] = t
	}
	g.arena.Freeze()
	return g
})

type coreGlobals struct{}

func (coreGlobals) Global(dst *types.Arena, name string) (types.Type, bool) {
	t, ok := globals().byName[name]
	if !ok {
		return types.Type{}, false
	}
	return dst.Import(t), true
}
