package twig

import (
	"io/fs"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
)

const (
	methodRender       = "render"
	methodDisplay      = "display"
	methodLoad         = "load"
	wordInclude        = "include"
	wordIncludeOnly    = "include_only"
	wordEmbed          = "embed"
	wordExtends        = "extends"
	wordFrom           = "from"
	wordImport         = "import"
	wordUse            = "use"
	functionSource     = "source"
	functionBlock      = "block"
	argumentOnly       = "only"
	includeWithContext = 2
	blockTemplateAt    = 1
	variablesAt        = 1
)

var takings = [...]naming.Taking{
	{Kind: naming.View, Classes: []string{classEnvironment}, Functions: []string{methodRender, methodDisplay}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt}},
	{Kind: naming.View, Classes: []string{classEnvironment}, Functions: []string{methodLoad}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{namespaceTag + wordInclude, namespaceTag + wordEmbed}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt, Scope: naming.ScopeOfCall, Closing: argumentOnly}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{namespaceTag + wordExtends}, Rendering: naming.Rendering{Renders: true, Scope: naming.ScopeOfEnd}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{namespaceTag + wordFrom, namespaceTag + wordImport, namespaceTag + wordUse, namespaceFunction + functionSource}},
	{Kind: naming.View, Parameter: blockTemplateAt, Classes: []string{token.TextNone}, Functions: []string{namespaceFunction + functionBlock}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{namespaceFunction + wordInclude}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt, Scope: naming.ScopeOfCall, Scoping: includeWithContext}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{namespaceFunction + wordIncludeOnly}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt}},
}

func (app *App) names(fsys fs.FS) naming.Names {
	named := naming.Names{Takers: naming.Takers(takings[:]), Shared: []string{variableSelf, variableContext, variableCharset, variableLoop}, Parts: app.parts}
	for _, global := range app.globals {
		named.Shared = append(named.Shared, global.name)
	}
	for _, root := range app.roots {
		named.Files = append(named.Files, naming.Files{Kind: naming.View, Templates: true, List: naming.Listing(fsys, root.dir, syntax.Extension), Read: func(path string, _ naming.Text, add naming.Add) error {
			if name, ok := root.nameOf(path); ok {
				add(name, ast.Span{})
			}
			return nil
		}})
	}
	return named
}

func (app *App) parts(path, src string) []naming.Part {
	if !app.isTemplate(path) {
		return nil
	}
	return syntax.Parts(src, app.additions)
}
