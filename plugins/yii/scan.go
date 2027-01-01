package yii

import (
	"bytes"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	behaviorsMethod = "behaviors"
	findMethod      = "find"
	getterPrefix    = "get"
	hasOneMethod    = "hasOne"
	hasManyMethod   = "hasMany"
)

const (
	callOpen        = token.CharLeftParen
	functionKeyword = token.TextFunction + string(rune(token.CharSpace))
)

var scanWords = [...][]byte{
	[]byte(hasOneMethod), []byte(hasManyMethod), []byte(functionKeyword + behaviorsMethod), []byte(functionKeyword + findMethod),
}

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool {
	for i := 0; ; i++ {
		at := bytes.IndexByte(src[i:], callOpen)
		if at < 0 {
			return false
		}
		i += at
		for _, word := range scanWords {
			if bytes.HasSuffix(src[:i], word) {
				return true
			}
		}
	}
}

// find reads one file for Discover.
func find(f *phpfile.File, _ *types.Arena) *findings {
	includes := false
	found := opener(func(string) *source {
		includes = true
		return nil
	}).find(f)
	found.includes = includes
	return found
}

func (o opener) find(f *phpfile.File) *findings {
	found, src := &findings{}, &source{f: f}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok {
			found.classDecl(o, src, class, decl)
		}
		return true
	})
	return found
}

func (found *findings) classDecl(o opener, src *source, class string, decl symbols.ClassDecl) {
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		name := method.Name().Span().Text(src.f.Src)
		for _, s := range method.Body().Stmts().All() {
			ret, ok := ast.As[ast.Return](s)
			if !ok {
				continue
			}
			returned := value{src: src, x: ret.Value()}
			switch {
			case strings.EqualFold(name, behaviorsMethod):
				o.entries(returned, func(e entry) {
					if behavior, ok := o.classOf(e.value); ok {
						found.behaviors = append(found.behaviors, foundClass{of: class, class: behavior})
					}
				})
			case strings.EqualFold(name, findMethod):
				if query, ok := o.built(returned); ok {
					found.queries = append(found.queries, foundClass{of: class, class: query})
				}
			case extension.HasPrefixFold(name, getterPrefix):
				if rel, ok := o.relation(returned); ok {
					rel.getter = name
					found.relations = append(found.relations, foundRelation{of: class, relation: rel})
				}
			}
		}
	}
}

func (o opener) relation(v value) (relation, bool) {
	f := v.src.f
	for x := v.x; ; {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return relation{}, false
		}
		if !f.IsThis(call.Object()) {
			x = call.Object()
			continue
		}
		many := f.Is(call.Name(), hasManyMethod)
		args := call.Args().Args()
		if !many && !f.Is(call.Name(), hasOneMethod) || args.Len() == 0 {
			return relation{}, false
		}
		model, ok := o.text(value{src: v.src, x: args.At(0).Value()})
		return relation{model: model, many: many}, ok
	}
}
