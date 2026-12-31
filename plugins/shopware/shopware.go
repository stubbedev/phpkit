// Package shopware tells what the tags and functions of Shopware mean that take a template and its variables, beside
// those of Twig.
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

	// classInheritance has the functions of Twig that find a template in any bundle. Its sw_block() is read as
	// the block() of Twig, whose node it makes.
	classInheritance = `Shopware\Core\Framework\Adapter\Twig\Extension\TwigFeaturesWithInheritanceExtension`
	methodInclude    = "include"
	methodSource     = "source"
	includeAt        = 2
	includeWithAt    = 3
	includeScopedAt  = 4
	sourceAt         = 1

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
	{Kind: naming.View, Parameter: includeAt, Classes: []string{classInheritance}, Functions: []string{methodInclude}, Rendering: naming.Rendering{Renders: true, Variables: includeWithAt, Scope: naming.ScopeOfCall, Scoping: includeScopedAt}},
	{Kind: naming.View, Parameter: sourceAt, Classes: []string{classInheritance}, Functions: []string{methodSource}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagInclude, tagEmbed}, Rendering: naming.Rendering{Renders: true, Variables: variablesAt, Scope: naming.ScopeOfCall, Closing: argumentOnly}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagExtends}, Rendering: naming.Rendering{Renders: true, Scope: naming.ScopeOfEnd}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{tagUse, tagFrom, tagImport}},
}

func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Packages: []string{packageCore, packageStorefront}, Discover: func(plugins.Project) (plugins.Facts, error) {
		return plugins.Facts{Declared: []plugins.Source{{Path: tagsPath, Src: tags}}, Names: naming.Names{Takers: naming.Takers(takings[:])}}, nil
	}}
}
