package yii

import (
	"bytes"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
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

func (app *App) scanSources(r *reader, paths []string) {
	if err := phpfile.Sift(hostfs.NewReader(r.fsys), paths, Reads, func(f *phpfile.File) phpfile.Sum { return app.scan(r, &source{f: f}) }); err != nil {
		r.fail(err)
	}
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

// scan gives the sum of what the file has. What else that follows from, as a file that it includes, is read.
func (app *App) scan(r *reader, src *source) phpfile.Sum {
	told := codec.Writer()
	ast.Walk(src.f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := src.f.Declared(decl); ok {
			app.classDecl(r, src, class, decl, told)
		}
		return true
	})
	return coding.Told(told)
}

func (app *App) classDecl(r *reader, src *source, class string, decl symbols.ClassDecl, told *codec.Codec) {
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
				r.entries(returned, func(e entry) {
					if behavior, ok := r.classOf(e.value); ok {
						app.behaviors[strings.Clone(class)] = appendNew(app.behaviors[class], behavior)
						coding.Tell(told, class, behaviorsMethod, behavior)
					}
				})
			case strings.EqualFold(name, findMethod):
				if query, ok := r.built(returned); ok {
					app.finders[strings.Clone(class)] = strings.Clone(query)
					app.queries[strings.Clone(query)] = strings.Clone(class)
					coding.Tell(told, class, findMethod, query)
				}
			case extension.HasPrefixFold(name, getterPrefix):
				if rel, ok := r.relation(returned); ok {
					rel.getter = strings.Clone(name)
					app.relations[extension.Member{Class: strings.Clone(class), Name: strings.ToLower(name)}] = rel
					coding.Tell(told, class, name, rel.model)
					told.Flag(&rel.many)
				}
			}
		}
	}
}

func (r *reader) relation(v value) (relation, bool) {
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
		model, ok := r.text(value{src: v.src, x: args.At(0).Value()})
		return relation{model: strings.Clone(model), many: many}, ok
	}
}
