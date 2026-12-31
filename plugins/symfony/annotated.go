package symfony

import (
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	// routeTag is of @Route("/posts/{id}", name="show", methods={"GET"}) in a docblock.
	routeTag = `@(?:[\w\\]*\\)?Route\(((?:"[^"]*"|[^()"])*)\)`
	// routeOption is a value of one, with its name but for the path that comes first.
	routeOption = `(?:(\w+)\s*=\s*)?(?:"([^"]*)"|\{([^{}]*)\})`
	quotedText  = `"([^"]*)"`
	routeInDocs = "Route("
	docsStart   = "/**"
	// embedded is of controller('App\\Controller\\Status::index') in a template.
	embedded          = `\bcontroller\(\s*(?:'([^']+)'|"([^"]+)")`
	embeds            = "controller("
	twigExtension     = ".twig"
	escapedSeparators = token.TextNamespaceSeparator + token.TextNamespaceSeparator
)

var (
	routeTags    = regexp.MustCompile(routeTag)
	routeOptions = regexp.MustCompile(routeOption)
	quotedTexts  = regexp.MustCompile(quotedText)
	embeddings   = regexp.MustCompile(embedded)
)

func annotatesRoutes(_, src string) bool {
	return strings.Contains(src, routeInDocs) && strings.Contains(src, docsStart)
}

// annotatedRoutes registers the actions that the docblocks of a file make routes to.
func annotatedRoutes(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		class, ok := in.File.Declared(decl)
		if !ok || abstract(decl) {
			return true
		}
		prefix := attributeRoute{}
		if own := routesWritten(in.Src, decl.Doc); len(own) > 0 {
			prefix = own[0]
		}
		for _, member := range decl.Members.All() {
			m, ok := ast.As[ast.Method](member)
			if !ok {
				continue
			}
			target := calling.Target{Class: class, Method: m.Name().Span().Text(in.Src)}
			for i, r := range routesWritten(in.Src, m.Doc()) {
				if r.name == token.TextNone {
					r.name = defaultRouteName(class, target.Method, i)
				}
				run(found, target, subjectsOf(append(r.verbs, prefix.verbs...), prefix.path+r.path, prefix.name+r.name, target), r.at)
			}
		}
		return true
	})
}

// routesWritten reads the routes of a docblock.
func routesWritten(src string, doc ast.Span) (routes []attributeRoute) {
	text := doc.Text(src)
	for _, at := range routeTags.FindAllStringSubmatchIndex(text, -1) {
		r := attributeRoute{at: ast.Span{Start: doc.Start + uint32(at[0]), End: doc.Start + uint32(at[1])}}
		for _, option := range routeOptions.FindAllStringSubmatch(text[at[2]:at[3]], -1) {
			switch option[1] {
			case token.TextNone, paramPath:
				r.path = option[2]
			case paramRouteName:
				r.name = option[2]
			case paramMethods:
				if option[2] != token.TextNone {
					r.verbs = append(r.verbs, option[2])
				}
				for _, verb := range quotedTexts.FindAllStringSubmatch(option[3], -1) {
					r.verbs = append(r.verbs, verb[1])
				}
			}
		}
		routes = append(routes, r)
	}
	return routes
}

func embedsControllers(path, src string) bool {
	return strings.HasSuffix(path, twigExtension) && strings.Contains(src, embeds)
}

// embeddedControllers runs the actions that a template renders within itself.
func (app *App) embeddedControllers(in calling.Reading, found *calling.Found) {
	for _, at := range embeddings.FindAllStringSubmatchIndex(in.Src, -1) {
		name := ast.Span{Start: uint32(max(at[2], at[4])), End: uint32(max(at[3], at[5]))}
		target, ok := calling.Method(strings.ReplaceAll(name.Text(in.Src), escapedSeparators, token.TextNamespaceSeparator), token.TextInvoke)
		if !ok {
			continue
		}
		target.Class = app.classOf(target.Class)
		for _, method := range [...]string{token.TextConstructor, target.Method} {
			found.Run(calling.Call{Kind: calling.Route, Runs: calling.Target{Class: target.Class, Method: method, IfAny: true}, At: name})
		}
	}
}
