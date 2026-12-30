package symfony

import (
	"html"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/servicecalls"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	configDir       = "config"
	translationsDir = "translations"
	envPattern      = ".env*"
	environmentKey  = "when@"
	routesName      = "routes"
	keyPath         = "path"
	keySeparator    = "."

	yamlExtension      = ".yaml"
	ymlExtension       = ".yml"
	xliffExtension     = ".xlf"
	xliffLongExtension = ".xliff"

	elemTransUnit = "trans-unit"
	elemUnit      = "unit"
	elemSource    = "source"
	attrResname   = "resname"

	classPsrContainer         = `Psr\Container\ContainerInterface`
	classContainerImpl        = `Symfony\Component\DependencyInjection\Container`
	classParameterBagImpl     = `Symfony\Component\DependencyInjection\ParameterBag\ParameterBag`
	classContainerBagImpl     = `Symfony\Component\DependencyInjection\ParameterBag\ContainerBag`
	classAutowire             = `Symfony\Component\DependencyInjection\Attribute\Autowire`
	classURLGeneratorIface    = `Symfony\Component\Routing\Generator\UrlGeneratorInterface`
	classURLGenerator         = `Symfony\Component\Routing\Generator\UrlGenerator`
	classRouter               = `Symfony\Component\Routing\Router`
	classTemplate             = `Symfony\Bridge\Twig\Attribute\Template`
	classTemplatedEmail       = `Symfony\Bridge\Twig\Mime\TemplatedEmail`
	classTranslatorContract   = `Symfony\Contracts\Translation\TranslatorInterface`
	classTranslator           = `Symfony\Component\Translation\Translator`
	classTranslationExtension = `Symfony\Bridge\Twig\Extension\TranslationExtension`
	classRoutingExtension     = `Symfony\Bridge\Twig\Extension\RoutingExtension`
	classTranslatable         = `Symfony\Component\Translation\TranslatableMessage`
	functionTranslatable      = `Symfony\Component\Translation\t`

	methodGet             = "get"
	methodHas             = "has"
	methodSet             = "set"
	methodInitialized     = "initialized"
	methodGetParameter    = "getParameter"
	methodHasParameter    = "hasParameter"
	methodSetParameter    = "setParameter"
	methodGenerate        = "generate"
	methodGenerateURL     = "generateUrl"
	methodRedirectToRoute = "redirectToRoute"
	methodRender          = "render"
	methodRenderView      = "renderView"
	methodRenderBlock     = "renderBlock"
	methodRenderBlockView = "renderBlockView"
	methodRenderForm      = "renderForm"
	methodStream          = "stream"
	methodContext         = "context"
	methodHTMLTemplate    = "htmlTemplate"
	methodTextTemplate    = "textTemplate"
	methodTrans           = "trans"
	methodGetPath         = "getPath"
	methodGetURL          = "getUrl"

	autowireServiceAt = 1
	autowireEnvAt     = 3
	autowireParamAt   = 4
)

var takings = [...]naming.Taking{
	{Kind: naming.Service, Classes: []string{classPsrContainer, classContainer, classContainerImpl, classTestContainer}, Functions: []string{methodGet, methodHas, methodSet, methodInitialized}},
	{Kind: naming.Service, Parameter: autowireServiceAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Parameter, Classes: []string{classContainer, classContainerImpl, classTestContainer}, Functions: []string{methodGetParameter, methodHasParameter, methodSetParameter}},
	{Kind: naming.Parameter, Classes: []string{classParameterBag, classContainerBag, classParameterBagImpl, classContainerBagImpl}, Functions: []string{methodGet, methodHas, methodSet}},
	{Kind: naming.Parameter, Classes: []string{classAbstractController}, Functions: []string{methodGetParameter}},
	{Kind: naming.Parameter, Parameter: autowireParamAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Route, Classes: []string{classURLGeneratorIface, classURLGenerator, classRouter}, Functions: []string{methodGenerate}},
	{Kind: naming.Route, Classes: []string{classAbstractController}, Functions: []string{methodGenerateURL, methodRedirectToRoute}},
	{Kind: naming.View, Classes: []string{classAbstractController}, Functions: []string{methodRender, methodRenderView, methodRenderForm, methodStream}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{classAbstractController}, Functions: []string{methodRenderBlock, methodRenderBlockView}, Rendering: naming.Rendering{Renders: true, Variables: 2}},
	{Kind: naming.View, Classes: []string{classTemplate}, Functions: []string{token.TextConstructor}, Rendering: naming.Rendering{Renders: true, Returned: true}},
	{Kind: naming.View, Classes: []string{classTemplatedEmail}, Functions: []string{methodHTMLTemplate, methodTextTemplate}, Rendering: naming.Rendering{Renders: true}},
	{Kind: naming.Route, Classes: []string{classRoutingExtension}, Functions: []string{methodGetPath, methodGetURL}},
	{Kind: naming.Translation, Classes: []string{classTranslationExtension}, Functions: []string{methodTrans}},
	{Kind: naming.Translation, Classes: []string{classTranslatorContract, classTranslator}, Functions: []string{methodTrans}},
	{Kind: naming.Translation, Classes: []string{classTranslatable}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Translation, Classes: []string{token.TextNone}, Functions: []string{functionTranslatable}},
	{Kind: naming.Environment, Parameter: autowireEnvAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
}

// names tells where the application gives the names that its code has in strings. What bundles
// and configuration written in PHP give is not among them.
func names(fsys fs.FS, root string) naming.Names {
	config, translations := filepath.Join(root, configDir), filepath.Join(root, translationsDir)
	configured := naming.Listing(fsys, config, yamlExtension, ymlExtension)
	return naming.Names{
		Takers: naming.Takers(takings[:]),
		Adding: []string{methodContext},
		Code:   []naming.Code{{Kind: naming.Route, In: attributesRoutes, Read: attributeRoutes}},
		Files: []naming.Files{
			{Kind: naming.Service, List: configured, Read: inYAML(serviceIDs)},
			{Kind: naming.Parameter, List: configured, Read: inYAML(parameterNames)},
			{Kind: naming.Route, List: configured, Read: func(path string, text naming.Text, add naming.Add) error {
				if rest, _ := hostfs.Within(config, path); !strings.HasPrefix(rest, routesName) {
					return nil
				}
				return inYAML(routeNames)(path, text, add)
			}},
			{Kind: naming.Translation, List: naming.Listing(fsys, translations, yamlExtension, ymlExtension), Read: inYAML(func(doc yaml.Node, add naming.Add) { messages(token.TextNone, doc, add) })},
			{Kind: naming.Translation, List: naming.Listing(fsys, translations, xliffExtension, xliffLongExtension), Read: xliffSources},
			{Kind: naming.Environment, List: func() ([]string, error) {
				found, err := fs.Glob(fsys, hostfs.Name(filepath.Join(root, envPattern)))
				for i, path := range found {
					found[i] = filepath.Join(root, filepath.Base(path))
				}
				return found, err
			}, Read: naming.Variables},
		},
	}
}

func inYAML(read func(yaml.Node, naming.Add)) func(string, naming.Text, naming.Add) error {
	return func(_ string, text naming.Text, add naming.Add) error {
		src, err := text()
		if err != nil {
			return err
		}
		yaml.Read(src, func(doc yaml.Node) {
			read(doc, func(name string, at ast.Span) { add(strings.Clone(name), at) })
		})
		return nil
	}
}

// inEnvironments gives a document, and each part of it that is for one environment.
func inEnvironments(doc yaml.Node, use func(yaml.Node)) {
	use(doc)
	for _, it := range doc.Items {
		if strings.HasPrefix(it.Key, environmentKey) {
			use(it.Value)
		}
	}
}

func serviceIDs(doc yaml.Node, add naming.Add) {
	inEnvironments(doc, func(n yaml.Node) {
		services, _ := n.Get(extension.ServicesKey)
		for _, it := range services.Items {
			if extension.IsServiceID(it.Key) {
				add(it.Key, servicecalls.KeySpan(it))
			}
		}
	})
}

func parameterNames(doc yaml.Node, add naming.Add) {
	inEnvironments(doc, func(n yaml.Node) {
		parameters, _ := n.Get(keyParameters)
		for _, it := range parameters.Items {
			add(it.Key, servicecalls.KeySpan(it))
		}
	})
}

func routeNames(doc yaml.Node, add naming.Add) {
	inEnvironments(doc, func(n yaml.Node) {
		for _, it := range n.Items {
			_, path := it.Value.Get(keyPath)
			_, alias := it.Value.Get(extension.ServiceAliasKey)
			if path || alias {
				add(it.Key, servicecalls.KeySpan(it))
			}
		}
	})
}

// messages adds the keys of translations, with those above them before the dots.
func messages(above string, n yaml.Node, add naming.Add) {
	for _, it := range n.Items {
		switch it.Value.Kind {
		case yaml.Null:
		case yaml.Map:
			messages(above+it.Key+keySeparator, it.Value, add)
		case yaml.Plain, yaml.Quoted, yaml.Seq, yaml.Opaque:
			add(above+it.Key, servicecalls.KeySpan(it))
		}
	}
}

// xliffSources adds what the units of an XLIFF file translate: the name that a unit has, or else
// its source text.
func xliffSources(_ string, text naming.Text, add naming.Add) error {
	src, err := text()
	if err != nil {
		return err
	}
	s := xmlScanner{src: src}
	named := false
	for t := s.next(); t.kind != xmlEOF; t = s.next() {
		if t.kind != xmlStart {
			continue
		}
		switch t.name {
		case elemTransUnit, elemUnit:
			nameAttr := attrResname
			if t.name == elemUnit {
				nameAttr = attrName
			}
			name, _ := attr(t.attrs, nameAttr)
			if named = name != token.TextNone; named {
				add(name, ast.Span{Start: uint32(t.at), End: uint32(s.at)})
			}
		case elemSource:
			start := s.at
			if end := s.next(); !t.empty && !named && end.kind == xmlEnd {
				add(html.UnescapeString(end.text), ast.Span{Start: uint32(start), End: uint32(start + len(end.text))})
			}
		}
	}
	return nil
}
