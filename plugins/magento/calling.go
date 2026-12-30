package magento

import (
	"encoding/xml"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/xmlattr"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceMagento = `Magento\`
	classAction      = `Magento\Framework\App\ActionInterface`
	classEvents      = `Magento\Framework\Event\ManagerInterface`
	classBlock       = `Magento\Framework\View\Element\BlockInterface`
	classPatch       = `Magento\Framework\Setup\Patch\PatchInterface`
	actionMethods    = "execute dispatch createCsrfValidationException validateForCsrf"
	patchMethods     = "apply revert getDependencies getAliases"
	dispatchMethod   = "dispatch"
	xmlSuffix        = ".xml"
	executeMethod    = "execute"

	pluginTag       = "plugin"
	typeTag         = "type"
	eventTag        = "event"
	observerTag     = "observer"
	jobTag          = "job"
	serviceTag      = "service"
	routeTag        = "route"
	blockTag        = "block"
	argumentTag     = "argument"
	itemTag         = "item"
	queueHandlerTag = "handler"
	consumerTag     = "consumer"
	modelTags       = "source_model backend_model frontend_model"
	nameAttr        = "name"
	instanceAttr    = "instance"
	classAttr       = "class"
	methodAttr      = "method"
	urlAttr         = "url"
	handlerAttr     = "handler"
	objectType      = "object"
	schemaInstance  = "xsi"
	ofPlugins       = "before after around"
	parameterOfPath = ":"
	pathPart        = "/"
	parameterOpen   = "{"
	parameterClose  = "}"
	indexerTag      = "indexer"
	indexerMethods  = "execute executeFull executeList executeRow"
)

// Calls tells what Magento runs of its modules, most of which their XML says: plugins, observers,
// jobs, services of the API and blocks.
func (app *App) Calls(p plugins.Project) calling.Rules {
	return calling.Rules{
		Own:   []string{namespaceMagento},
		Wraps: true,
		Conventions: []calling.Convention{
			{Kind: calling.Route, Base: classAction, Methods: calling.Methods{Each: strings.Fields(actionMethods)}},
			{Kind: calling.Migration, Base: classPatch, Methods: calling.Methods{Each: strings.Fields(patchMethods)}},
			{Kind: calling.Template, Base: classBlock, Methods: calling.Methods{Each: []string{calling.Any}}, Certainty: calling.Possible},
		},
		Triggering: []calling.Triggering{{Kind: calling.Event, Classes: []string{classEvents}, Functions: []string{dispatchMethod}, Of: calling.None}},
		Code:       []calling.Code{{In: func(string, string) bool { return len(app.plugins) > 0 }, Read: app.intercepted}},
		Files:      []calling.Files{{List: app.configured(p), Read: app.configuredCalls}},
		Container: calling.Container{
			Makes: func(abstract string) (string, bool) {
				class := app.preferred(abstract)
				return class, class != abstract
			},
			Fills: func(_ codex.Class, method string) bool { return token.EqualFoldASCII(method, token.TextConstructor) },
		},
	}
}

func (app *App) preferred(class string) string {
	if preference, ok := app.preferences[token.ToLowerASCII(class)]; ok {
		return preference.typ
	}
	return class
}

// configured gives the files of XML of the project itself.
func (app *App) configured(p plugins.Project) func() ([]string, error) {
	list := naming.Listing(p.Host.FS, filepath.Join(p.Autoload.Dir(), appDir), xmlSuffix)
	return func() ([]string, error) {
		paths, err := list()
		slices.Sort(paths)
		return paths, err
	}
}

func (app *App) configuredCalls(path, src string, found *calling.Found) error {
	err := xmlattr.Walk(src, func(t xml.StartElement, at ast.Span, within []xml.StartElement) {
		value := func(of xml.StartElement, name string) string {
			return className(xmlattr.Value(of, token.TextNone, name))
		}
		var above xml.StartElement
		if len(within) > 0 {
			above = within[len(within)-1]
		}
		run := func(kind calling.Kind, on calling.Subject, class string, methods ...string) {
			if class = app.preferred(class); class == token.TextNone {
				return
			}
			for _, method := range append(methods, token.TextConstructor) {
				found.Run(calling.Call{Kind: kind, On: on, Runs: calling.Target{Class: class, Method: method, IfAny: t.Name.Local == indexerTag}, At: at})
			}
		}
		none := calling.Subject{}
		switch name := t.Name.Local; name {
		case pluginTag:
			if of := value(above, nameAttr); above.Name.Local == typeTag {
				run(calling.Extension, calling.Subject{Class: of}, value(t, typeAttr))
			}
		case observerTag:
			run(calling.Event, calling.Subject{Name: value(above, nameAttr)}, value(t, instanceAttr), executeMethod)
		case jobTag:
			run(calling.Schedule, none, value(t, instanceAttr), value(t, methodAttr))
		case serviceTag:
			if above.Name.Local == routeTag {
				run(calling.Route, calling.Request(value(above, methodAttr), bracketed(value(above, urlAttr))), value(t, classAttr), value(t, methodAttr))
			}
		case blockTag:
			run(calling.Template, none, value(t, classAttr))
		case indexerTag:
			run(calling.Job, none, value(t, classAttr), strings.Fields(indexerMethods)...)
		case queueHandlerTag:
			run(calling.Job, none, value(t, typeAttr), value(t, methodAttr))
		case consumerTag:
			if target, ok := calling.Method(value(t, handlerAttr), token.TextInvoke); ok {
				run(calling.Job, calling.Subject{Name: value(t, nameAttr)}, target.Class, target.Method)
			}
		}
	})
	if err != nil {
		return parser.FileError(path, err)
	}
	return texts(path, src, func(element, kind, text string, at ast.Span) {
		if strings.Contains(modelTags, element) || kind == objectType && (element == argumentTag || element == itemTag) {
			found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: app.preferred(className(text)), Method: token.TextConstructor}, At: at})
		}
	})
}

// texts visits the text of each element, with the type of its value.
func texts(path, src string, visit func(element, kind, text string, at ast.Span)) error {
	d := xml.NewDecoder(strings.NewReader(src))
	var last xml.StartElement
	err := tokens(d, func(t xml.Token) {
		switch t := t.(type) {
		case xml.StartElement:
			last = t.Copy()
		case xml.CharData:
			if text := strings.TrimSpace(string(t)); text != token.TextNone && last.Name.Local != token.TextNone {
				end := uint32(d.InputOffset())
				visit(last.Name.Local, xmlattr.Value(last, schemaInstance, typeAttr), text, ast.Span{Start: end - uint32(len(t)), End: end})
			}
		case xml.EndElement:
			last = xml.StartElement{}
		}
	})
	if err != nil {
		return parser.FileError(path, err)
	}
	return nil
}

// bracketed gives /V1/orders/:id with its parameters in braces.
func bracketed(url string) string {
	parts := strings.Split(url, pathPart)
	for i, part := range parts {
		if name, ok := strings.CutPrefix(part, parameterOfPath); ok {
			parts[i] = parameterOpen + name + parameterClose
		}
	}
	return strings.Join(parts, pathPart)
}

// intercepted finds the methods of plugins that by their names run around those of another class, as
// beforeSave() does for save().
func (app *App) intercepted(in calling.Reading, found *calling.Found) {
	for class, m := range in.Methods() {
		name := m.Name().Span().Text(in.Src)
		for _, of := range app.plugins[token.ToLowerASCII(class)] {
			for start := range strings.FieldsSeq(ofPlugins) {
				rest, ok := strings.CutPrefix(name, start)
				if !ok || rest == token.TextNone {
					continue
				}
				call := calling.Call{Kind: calling.Extension, Runs: calling.Target{Class: class, Method: name}, At: m.Name().Span(), Itself: true, Certainty: calling.Possible}
				found.Run(call)
				call.On, call.Certainty = calling.Subject{Class: of, Name: strings.ToLower(rest[:1]) + rest[1:]}, calling.Certain
				found.Run(call)
			}
		}
	}
}
