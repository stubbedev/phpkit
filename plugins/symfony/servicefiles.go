package symfony

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	containerConfigurator = "ContainerConfigurator"
	containerBuilder      = "ContainerBuilder"
	appConfigClass        = `Symfony\Component\DependencyInjection\Loader\Configurator\App`
	asAliasWord           = "AsAlias"
	classAsAlias          = `Symfony\Component\DependencyInjection\Attribute\AsAlias`
	classAsDecorator      = `Symfony\Component\DependencyInjection\Attribute\AsDecorator`
	resourcesConfigDir    = "Resources/config"

	elemParameter         = "parameter"
	configuratorFunctions = `Symfony\Component\DependencyInjection\Loader\Configurator\`
	functionService       = configuratorFunctions + "service"
	functionClosure       = configuratorFunctions + "service_closure"
	functionParam         = configuratorFunctions + "param"

	builtServices      = "register setDefinition setAlias autowire"
	configuredServices = "set alias stack"
	parameterMark      = "%"
	serviceMark        = "@"
	expressionMark     = "@="
)

func configuresServices(_, src string) bool {
	return strings.Contains(src, containerConfigurator) || strings.Contains(src, containerBuilder) || strings.Contains(src, asAliasWord) || strings.Contains(src, elemServices)
}

// configuredNames finds the services or the parameters that code gives: with the configurators, with a
// builder, as an array that a file of configuration returns, and with #[AsAlias].
func configuredNames(kind naming.Kind) nameread.Reading {
	key := map[naming.Kind]string{naming.Service: extension.ServicesKey, naming.Parameter: keyParameters}[kind]
	return func(f *phpfile.File, to *nameread.Said) {
		if array, ok := returnedConfig(f, appConfigClass); ok && inConfig(f.Name) {
			configuredItems(f, array, key, to)
		}
		held := map[string]naming.Kind{}
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindAssign:
				assign := ast.Narrow[ast.Assign](n)
				if v, ok := ast.As[ast.Variable](assign.Target()); ok {
					if of, ok := configuratorOf(f, assign.Value(), held); ok {
						held[f.Variable(v)] = of
					}
				}
			case ast.KindMethodCall:
				call := ast.Narrow[ast.MethodCall](n)
				args := call.Args().Args()
				if args.Len() == 0 || args.At(0).Value().IsNil() {
					break
				}
				method, first := f.Identifier(call.Name()), args.At(0).Value()
				of, configures := configuratorOf(f, call.Object(), held)
				switch {
				case configures && of == kind && isOneOf(method, configuredServices),
					!configures && kind == naming.Service && args.Len() > 0 && isOneOf(method, builtServices) && isContainer(f, call.Object()),
					!configures && kind == naming.Parameter && strings.EqualFold(method, methodSetParameter) && isContainer(f, call.Object()):
					to.Name(nameread.In(f, first), first.Span())
				}
			case ast.KindAttribute:
				a := ast.Narrow[ast.Attribute](n)
				if r, ok := f.Names.Lookup(a.Name().ID()); ok && kind == naming.Service && strings.EqualFold(r.Name, classAsAlias) {
					if x, given := a.Args().Find(0, paramID, f.Src); given {
						to.Name(nameread.In(f, x), x.Span())
					}
				}
			}
			return true
		})
	}
}

func isOneOf(method, methods string) bool {
	return slices.ContainsFunc(strings.Fields(methods), func(m string) bool { return strings.EqualFold(m, method) })
}

// isContainer tells whether an expression is the builder of the container by the name of its variable.
func isContainer(f *phpfile.File, x ast.Expr) bool {
	v, ok := ast.As[ast.Variable](x)
	if !ok {
		return false
	}
	name := f.Variable(v)
	return name == containerVariable || name == builderVariable
}

const (
	containerVariable = "container"
	builderVariable   = "builder"
)

// configuratorOf tells what is configured by what an expression gives: a call of services() or
// parameters(), or one behind it, or a variable that holds it.
func configuratorOf(f *phpfile.File, x ast.Expr, held map[string]naming.Kind) (naming.Kind, bool) {
	for {
		switch x.Kind() {
		case ast.KindVariable:
			kind, ok := held[f.Variable(ast.Narrow[ast.Variable](x))]
			return kind, ok
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](x)
			switch {
			case f.Is(call.Name(), elemServices):
				return naming.Service, true
			case f.Is(call.Name(), elemParameters):
				return naming.Parameter, true
			}
			x = call.Object()
		default:
			return 0, false
		}
	}
}

func inConfig(path string) bool {
	return strings.Contains(filepath.ToSlash(path), slash+configDir+slash)
}

func configuredItems(f *phpfile.File, array ast.Array, key string, to *nameread.Said) {
	for _, item := range array.Items().All() {
		if item.IsNil() || item.Key().IsNil() {
			continue
		}
		name, _ := f.Text(item.Key())
		value, ok := ast.As[ast.Array](item.Value())
		switch {
		case ok && strings.HasPrefix(name, environmentKey):
			configuredItems(f, value, key, to)
		case ok && name == key:
			for _, one := range value.Items().All() {
				if one.IsNil() || one.Key().IsNil() {
					continue
				}
				if id := nameread.In(f, one.Key()); key != extension.ServicesKey || extension.IsServiceID(id.Begins) {
					to.Name(id, one.Key().Span())
				}
			}
		}
	}
}

// namesConfigured reads the services or the parameters of a file of configuration, by its extension.
func namesConfigured(kind naming.Kind) nameread.Reader {
	element, key, inFile := elemService, attrID, serviceIDs
	if kind == naming.Parameter {
		element, key, inFile = elemParameter, attrKey, parameterNames
	}
	code := configuredNames(kind).Reader()
	return func(path string, text naming.Text, to *nameread.Said) error {
		switch {
		case isYAML(path):
			return inYAML(inFile)(path, text, to.Add)
		case strings.HasSuffix(path, token.TextSourceExtension):
			return code(path, text, to)
		}
		src, err := text()
		if err != nil {
			return err
		}
		s := xmlScanner{src: src}
		depth := 0
		for t := s.next(); t.kind != xmlEOF; t = s.next() {
			if t.name != element {
				continue
			}
			if t.kind == xmlEnd {
				depth--
				continue
			}
			if name, ok := attr(t.attrs, key); ok && depth == 0 {
				to.Add(strings.Clone(name), ast.Span{Start: uint32(t.at), End: uint32(s.at)})
			}
			if !t.empty {
				depth++
			}
		}
		return nil
	}
}

// bundled lists the files with which the packages configure the container.
func bundled(fsys fs.FS, packages []composer.Package) func() ([]string, error) {
	return func() (all []string, err error) {
		for _, p := range packages {
			for _, below := range []string{resourcesConfigDir, sourceDir + slash + resourcesConfigDir, configDir} {
				found, err := naming.Listing(fsys, filepath.Join(p.Dir, filepath.FromSlash(below)), yamlExtension, ymlExtension, xmlExtension, token.TextSourceExtension)()
				if err != nil {
					return nil, err
				}
				all = append(all, found...)
			}
		}
		return all, nil
	}
}

const sourceDir = "src"

// inAutowired finds the service or the parameters in the first argument of #[Autowire].
func inAutowired(text string) (all []naming.Segment) {
	if id, ok := strings.CutPrefix(text, serviceMark); ok && !strings.HasPrefix(text, expressionMark) && !strings.HasPrefix(id, serviceMark) {
		return []naming.Segment{{Kind: naming.Service, At: ast.Span{Start: uint32(len(serviceMark)), End: uint32(len(text))}}}
	}
	for at := 0; ; {
		open := strings.Index(text[at:], parameterMark)
		if open < 0 {
			return all
		}
		open += at + len(parameterMark)
		length := strings.Index(text[open:], parameterMark)
		if length < 0 {
			return all
		}
		if name := text[open : open+length]; name != token.TextNone && !strings.ContainsAny(name, envMarks) {
			all = append(all, naming.Segment{Kind: naming.Parameter, At: ast.Span{Start: uint32(open), End: uint32(open + length)}})
		}
		at = open + length + len(parameterMark)
	}
}

const envMarks = "( "
