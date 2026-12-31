package twig

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	classToken = `Twig\Token`

	methodTag      = wordTag
	methodTest     = "test"
	methodTrait    = "addTrait"
	methodEmbed    = "embedTemplate"
	methodMacro    = "setMacro"
	methodBlock    = "setBlock"
	methodImported = "addImportedSymbol"

	symbolTemplate = "template"
	symbolFunction = "function"
	tokenValueAt   = 1
	paramValue     = "value"
	paramType      = "type"
)

// parserMethods are those of the parser of Twig by which a tag does what one of Twig does.
var parserMethods = map[string]syntax.TagOfTwig{
	methodTrait: syntax.LikeUse, methodEmbed: syntax.LikeEmbed, methodMacro: syntax.LikeMacro, methodBlock: syntax.LikeBlock,
}

// tag reads a class that parses a tag for whether it is like one of Twig that gives or takes over blocks
// and macros, which it tells the parser.
func (r scanner) tag(decl symbols.ClassDecl) {
	name, found := r.returnedBy(decl, methodTag)
	if !found {
		return
	}
	r.app.tags, r.app.taken = append(r.app.tags, strings.Clone(name)), true
	one, like, extends := syntax.Tag{Name: strings.Clone(name)}, false, false
	for _, member := range decl.Members.All() {
		ast.Walk(member.Node(), func(n ast.Node) bool {
			if created, ok := ast.As[ast.New](n); ok && strings.EqualFold(r.f.ClassName(created.Class()), classToken) {
				value, given := created.Args().Find(tokenValueAt, paramValue, r.f.Src)
				if text, known := r.f.Literal(value); given && known && text == wordExtends {
					extends = true
				}
			}
			call, ok := ast.As[ast.MethodCall](n)
			if !ok {
				return true
			}
			method := r.f.Identifier(call.Name())
			first, given := call.Args().Find(0, paramType, r.f.Src)
			switch of, known := parserMethods[method]; {
			case known:
				one.Like, like = of, true
			case !given:
			case method == methodTest:
				if end, known := r.f.Literal(first); known {
					one.End = strings.Clone(end)
				}
			case method == methodImported:
				switch symbol, _ := r.f.Literal(first); symbol {
				case symbolTemplate:
					one.Like, like = syntax.LikeImport, true
				case symbolFunction:
					one.Like, like = syntax.LikeFrom, true
				}
			}
			return true
		})
	}
	if !like && extends {
		one.Like, like = syntax.LikeExtends, true
	}
	if one.End != token.TextNone {
		r.app.tags = append(r.app.tags, one.End)
	}
	if like {
		r.app.additions.Tags = append(r.app.additions.Tags, one)
	}
}

// returnedBy gives the text that a method of a class returns.
func (r scanner) returnedBy(decl symbols.ClassDecl, method string) (text string, found bool) {
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok || m.Name().Span().Text(r.f.Src) != method {
			continue
		}
		ast.Walk(m.Node(), func(n ast.Node) bool {
			if returned, ok := ast.As[ast.Return](n); ok && !returned.Value().IsNil() {
				text, found = r.f.Literal(returned.Value())
			}
			return !found
		})
	}
	return text, found
}
