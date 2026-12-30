// Package shopware tells what the tags of Shopware mean that take a template and its variables, beside those of
// Twig.
package shopware

import (
	_ "embed"

	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	name              = "shopware"
	packageCore       = "shopware/core"
	packageStorefront = "shopware/storefront"

	tagsPath = "shopware://tags.php"

	classStorefrontController = `Shopware\Storefront\Controller\StorefrontController`
	methodRenderStorefront    = "renderStorefront"

	tagInclude   = `Twig\Tag\sw_include`
	tagEmbed     = `Twig\Tag\sw_embed`
	tagExtends   = `Twig\Tag\sw_extends`
	tagUse       = `Twig\Tag\sw_use`
	tagFrom      = `Twig\Tag\sw_from`
	tagImport    = `Twig\Tag\sw_import`
	argumentOnly = "only"
	variablesAt  = 1
)

// tags declares the tags, as plugins/twig does those of Twig.
//
//go:embed tags.php.stub
var tags string

var takings = [...]naming.Taking{
	{Kind: naming.View, Classes: []string{classStorefrontController}, Functions: []string{methodRenderStorefront}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagInclude, tagEmbed}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt, Scope: naming.ScopeOfCall, Closing: argumentOnly}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagExtends}, Rendering: naming.Rendering{Renders: true, Scope: naming.ScopeOfEnd}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagUse, tagFrom, tagImport}},
}

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCore, packageStorefront}, Discover: func(plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Declared: []plugins.Source{{Path: tagsPath, Src: tags}}, Names: naming.Names{Takers: naming.Takers(takings[:])}}, nil
	}}
}
