package magento

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	factorySuffix            = "Factory"
	proxySuffix              = `\Proxy`
	interceptorSuffix        = `\Interceptor`
	extensionSuffix          = "Extension"
	extensionInterfaceSuffix = extensionSuffix + interfaceSuffix
	searchResultsSuffix      = "SearchResults"
	interfaceSuffix          = "Interface"
	nullableDoc              = "|null"
	headerTemplate           = "<?php\n\nnamespace %s;\n\n"
	factoryTemplate          = "class %s\n{\n    public function __construct(\\%s $objectManager, string $instanceName = \\%s::class)\n    {\n    }\n\n    public function create(array $data = []): \\%s\n    {\n    }\n"
	subclassTemplate         = "class %s extends \\%s implements \\%s\n{\n"
	implementingTemplate     = "class %s implements \\%s, \\%s\n{\n"
	interfaceTemplate        = "interface %s extends \\%s\n{\n"
	getterTemplate           = "    /**\n     * @return %s%s\n     */\n    public function get%s()"
	setterTemplate           = "    /**\n     * @param %s $%s\n     * @return $this\n     */\n    public function set%s($%s)"
	abstractEnd              = ";\n\n"
	bodyEnd                  = "\n    {\n    }\n\n"
	classEnd                 = "}\n"
)

type kind uint8

const (
	factory kind = iota
	proxy
	interceptor
	extensionInterface
	extensionClass
	searchResults
)

type class struct {
	kind     kind
	name     string
	base     string
	baseKind symbols.ClassKind
}

type baseRule uint8

const (
	anyBase baseRule = iota
	classBase
	extensibleBase
	searchResultsBase
)

type spec struct {
	suffix   string
	declares symbols.ClassKind
	base     baseRule
	render   func(app *App, dst []byte, c class, short string) []byte
}

var specs = [...]spec{
	factory:            {suffix: factorySuffix, declares: symbols.Class, base: anyBase, render: renderFactory},
	proxy:              {suffix: proxySuffix, declares: symbols.Class, base: anyBase, render: renderProxy},
	interceptor:        {suffix: interceptorSuffix, declares: symbols.Class, base: classBase, render: renderInterceptor},
	extensionInterface: {suffix: extensionInterfaceSuffix, declares: symbols.Interface, base: extensibleBase, render: renderExtensionInterface},
	extensionClass:     {suffix: extensionSuffix, declares: symbols.Class, base: extensibleBase, render: renderExtension},
	searchResults:      {suffix: searchResultsSuffix, declares: symbols.Class, base: searchResultsBase, render: renderSearchResults},
}

func shapeOf(name string) (kind, string, bool) {
	for k, s := range specs {
		if stem, ok := strings.CutSuffix(name, s.suffix); ok && stem != token.TextNone {
			return kind(k), stem, true
		}
	}
	return 0, token.TextNone, false
}

func (app *App) Classes(index *project.Index) project.ClassSource {
	return func(name string) (string, string, bool) {
		c, ok := resolve(index, name)
		if !ok {
			return token.TextNone, token.TextNone, false
		}
		return app.path(c.name), app.source(c), true
	}
}

func resolve(index *project.Index, name string) (class, bool) {
	k, stem, ok := shapeOf(name)
	if !ok {
		return class{}, false
	}
	base, ok := baseOf(index, specs[k].base, name, stem)
	if !ok {
		return class{}, false
	}
	baseKind, _ := kindOf(index, base)
	return class{kind: k, name: name, base: base, baseKind: baseKind}, true
}

func kindOf(index *project.Index, name string) (symbols.ClassKind, bool) {
	decl, ok := index.Class(name)
	if !ok {
		return 0, false
	}
	return decl.Symbol.Kind(), true
}

func baseOf(index *project.Index, rule baseRule, name, stem string) (string, bool) {
	switch rule {
	case classBase:
		k, ok := kindOf(index, stem)
		return stem, ok && k == symbols.Class
	case extensibleBase:
		if k, ok := kindOf(index, stem+interfaceSuffix); ok && k == symbols.Interface {
			return stem + interfaceSuffix, true
		}
		_, ok := kindOf(index, stem)
		return stem, ok
	case searchResultsBase:
		k, ok := kindOf(index, name+interfaceSuffix)
		return name + interfaceSuffix, ok && k == symbols.Interface
	default:
		_, ok := kindOf(index, stem)
		return stem, ok
	}
}

func (app *App) path(name string) string {
	rel := strings.ReplaceAll(name, token.TextNamespaceSeparator, token.TextPathSeparator) + token.TextSourceExtension
	return filepath.Join(app.generated, filepath.FromSlash(rel))
}

func (app *App) source(c class) string {
	var buf []byte
	at := strings.LastIndexByte(c.name, token.CharBackslash)
	if at >= 0 {
		buf = fmt.Appendf(buf, headerTemplate, c.name[:at])
	}
	buf = specs[c.kind].render(app, buf, c, c.name[at+1:])
	return string(append(buf, classEnd...))
}

func renderFactory(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, factoryTemplate, short, classObjectManager, c.base, c.base)
}

func renderProxy(_ *App, dst []byte, c class, short string) []byte {
	if c.baseKind == symbols.Interface {
		return fmt.Appendf(dst, implementingTemplate, short, c.base, classNoninterceptable)
	}
	return fmt.Appendf(dst, subclassTemplate, short, c.base, classNoninterceptable)
}

func renderInterceptor(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, subclassTemplate, short, c.base, classInterceptor)
}

func renderSearchResults(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, subclassTemplate, short, classSearchResults, c.base)
}

func renderExtensionInterface(app *App, dst []byte, c class, short string) []byte {
	dst = fmt.Appendf(dst, interfaceTemplate, short, classExtensionAttrs)
	return app.accessors(dst, c.base, abstractEnd)
}

func renderExtension(app *App, dst []byte, c class, short string) []byte {
	dst = fmt.Appendf(dst, subclassTemplate, short, classSimpleObject, c.name+interfaceSuffix)
	return app.accessors(dst, c.base, bodyEnd)
}

func (app *App) accessors(dst []byte, base, end string) []byte {
	attributes := app.attributes[token.ToLowerASCII(base)]
	for _, a := range attributes {
		dst = append(fmt.Appendf(dst, getterTemplate, a.typ, nullableDoc, a.method), end...)
		dst = append(fmt.Appendf(dst, setterTemplate, a.typ, a.param, a.method, a.param), end...)
	}
	if len(attributes) == 0 {
		return dst
	}
	return dst[:len(dst)-1]
}
