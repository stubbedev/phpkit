package symfony

import (
	"html"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/servicecalls"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

var unknownRoute = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownRoute, Format: msgUnknownRoute})

const (
	codeUnknownRoute = "symfony-unknown-route"
	msgUnknownRoute  = `no route has the name "%s"`
	vendorSymfony    = "symfony"
	packagedNames    = "symfony packaged names"

	configDir       = "config"
	translationsDir = "translations"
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
	methodContext         = "context"
	methodTrans           = "trans"
	methodGetPath         = "getPath"
	methodGetURL          = "getUrl"

	autowireServiceAt = 1
	autowireEnvAt     = 3
	autowireParamAt   = 4
)

var takings = [...]naming.Taking{
	{Kind: naming.Service, Classes: []string{classPsrContainer, classContainer, classContainerImpl, classTestContainer}, Functions: []string{methodGet, methodHas, methodSet, methodInitialized}},
	{Kind: naming.Service, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}, Segments: inAutowired},
	{Kind: naming.Service, Classes: []string{classAsDecorator}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Service, Classes: []string{token.TextNone}, Functions: []string{functionService, functionClosure}},
	{Kind: naming.Parameter, Classes: []string{token.TextNone}, Functions: []string{functionParam}},
	{Kind: naming.Service, Parameter: autowireServiceAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Parameter, Classes: []string{classContainer, classContainerImpl, classTestContainer}, Functions: []string{methodGetParameter, methodHasParameter, methodSetParameter}},
	{Kind: naming.Parameter, Classes: []string{classParameterBag, classContainerBag, classParameterBagImpl, classContainerBagImpl}, Functions: []string{methodGet, methodHas, methodSet}},
	{Kind: naming.Parameter, Classes: []string{extension.ClassAbstractController}, Functions: []string{methodGetParameter}},
	{Kind: naming.Parameter, Parameter: autowireParamAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Route, Classes: []string{classURLGeneratorIface, classURLGenerator, classRouter}, Functions: []string{methodGenerate}},
	{Kind: naming.Route, Classes: []string{extension.ClassAbstractController}, Functions: []string{methodGenerateURL, methodRedirectToRoute}},
	{Kind: naming.Route, Classes: []string{classRoutingExtension}, Functions: []string{methodGetPath, methodGetURL}},
	{Kind: naming.Translation, Classes: []string{classTranslationExtension}, Functions: []string{methodTrans}},
	{Kind: naming.Translation, Classes: []string{classTranslatorContract, classTranslator}, Functions: []string{methodTrans}},
	{Kind: naming.Translation, Classes: []string{classTranslatable}, Functions: []string{token.TextConstructor}},
	{Kind: naming.Translation, Classes: []string{token.TextNone}, Functions: []string{functionTranslatable}},
	{Kind: naming.Environment, Parameter: autowireEnvAt, Classes: []string{classAutowire}, Functions: []string{token.TextConstructor}},
}

// names tells where the application gives the names that its code has in strings. Services that an
// extension of the container adds while it is built are not among them.
func names(p plugins.Project) (naming.Names, error) {
	fsys, root := p.Host.FS, p.Autoload.Dir()
	config, translations := filepath.Join(root, configDir), filepath.Join(root, translationsDir)
	own, given := naming.Listing(fsys, config, yamlExtension, ymlExtension, xmlExtension), bundled(fsys, p.Packages)
	services, parameters, routes := namesConfigured(naming.Service), namesConfigured(naming.Parameter), routeFilesOf(p)
	packaged, err := nameread.InPackages(p, packagedNames, p.Autoload.VendorDir()+slash+vendorSymfony, nameread.Packaged{Kind: naming.Route, Read: ownRouters, May: mentionsRouter})
	if err != nil {
		return naming.Names{}, err
	}
	return naming.Names{
		Takers: naming.Takers(takings[:]),
		Adding: []string{methodContext},
		Checks: []naming.Check{{Kind: naming.Route, Code: unknownRoute}},
		Code: []naming.Code{
			nameread.Reading(routes.attributes).Code(naming.Route, attributesRoutes),
			nameread.Reading(routes.php).Code(naming.Route, routes.mayConfigure),
			configuredNames(naming.Service).Code(naming.Service, configuresServices),
			configuredNames(naming.Parameter).Code(naming.Parameter, configuresServices),
		},
		Files: append(packaged,
			services.Files(naming.Service, false, own),
			parameters.Files(naming.Parameter, false, own),
			services.Files(naming.Service, true, given),
			parameters.Files(naming.Parameter, true, given),
			nameread.Reader(routes.read).Files(naming.Route, false, routes.list),
			naming.Files{Kind: naming.Translation, List: naming.Listing(fsys, translations, yamlExtension, ymlExtension), Read: inYAML(func(doc yaml.Node, add naming.Add) { messages(token.TextNone, doc, add) })},
			naming.Files{Kind: naming.Translation, List: naming.Listing(fsys, translations, xliffExtension, xliffLongExtension), Read: xliffSources},
			naming.Files{Kind: naming.Environment, List: func() ([]string, error) {
				entries, err := hostfs.Matching(fsys, root, plugins.EnvironmentFiles)
				found := make([]string, len(entries))
				for i, entry := range entries {
					found[i] = filepath.Join(root, entry.Name())
				}
				return found, err
			}, Read: naming.Variables},
		),
	}, nil
}

func inYAML(read func(yaml.Node, naming.Add)) func(string, naming.Text, *naming.Said) error {
	return func(_ string, text naming.Text, to *naming.Said) error {
		src, err := text()
		if err != nil {
			return err
		}
		yaml.Read(src, func(doc yaml.Node) {
			read(doc, func(name string, at ast.Span) { to.Add(strings.Clone(name), at) })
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
func xliffSources(_ string, text naming.Text, to *naming.Said) error {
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
				to.Add(name, ast.Span{Start: uint32(t.at), End: uint32(s.at)})
			}
		case elemSource:
			start := s.at
			if end := s.next(); !t.empty && !named && end.kind == xmlEnd {
				to.Add(html.UnescapeString(end.text), ast.Span{Start: uint32(start), End: uint32(start + len(end.text))})
			}
		}
	}
	return nil
}
