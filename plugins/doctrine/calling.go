package doctrine

import (
	"encoding/xml"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/xmlattr"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceDoctrine = `Doctrine\`
	nsBundle          = `Doctrine\Bundle\DoctrineBundle\Attribute\`
	attributeListener = nsBundle + `AsDoctrineListener`
	entityListener    = nsBundle + `AsEntityListener`
	middlewareMark    = nsBundle + `AsMiddleware`
	entityListeners   = nsORM + `EntityListeners`
	eventSubscriber   = `Doctrine\Common\EventSubscriber`
	classMigration    = `Doctrine\Migrations\AbstractMigration`
	classFixture      = `Doctrine\Common\DataFixtures\FixtureInterface`
	subscribedEvents  = "getSubscribedEvents"
	migrationMethods  = "up down preUp postUp preDown postDown getDescription isTransactional"
	fixtureMethods    = "load getDependencies getGroups getOrder"
	lifecycleEvents   = "prePersist postPersist preUpdate postUpdate preRemove postRemove postLoad preFlush onFlush postFlush onClear loadClassMetadata postGenerateSchema postGenerateSchemaTable"
	paramEvent        = "event"
	paramMethod       = "method"
	entityMethodAt    = 1
	xmlCallback       = "lifecycle-callback"
	xmlListener       = "entity-listener"
	xmlMethod         = "method"
	xmlClass          = "class"
	annotationMark    = "@"
)

// Calls tells what the managers run of a project: the callbacks of entities, listeners, migrations and
// fixtures.
func (m *App) Calls(p plugins.Project) calling.Rules {
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	named := func(event string) string { return event }
	event := calling.Parameter{Name: paramEvent}
	rules := calling.Rules{
		Own: []string{namespaceDoctrine},
		Marking: []calling.Marking{
			{Kind: calling.Event, Attribute: attributeListener, On: event, Named: named, Methods: calling.Methods{First: []string{token.TextInvoke}}},
			{Kind: calling.Event, Attribute: entityListener, On: event, Method: calling.Parameter{At: entityMethodAt, Name: paramMethod}, Named: named, Methods: calling.Methods{First: []string{token.TextInvoke}}},
		},
		Conventions: []calling.Convention{
			{Kind: calling.Migration, Base: classMigration, Methods: each(migrationMethods)},
			{Kind: calling.Migration, Base: classFixture, Methods: each(fixtureMethods)},
		},
		Holding: []calling.Holding{{Kind: calling.Event, Base: eventSubscriber, Members: []string{subscribedEvents}, Own: true}},
		Registering: []calling.Registering{
			{Kind: calling.Model, Classes: []string{entityListeners}, Functions: []string{token.TextConstructor}, On: calling.None, Methods: each(lifecycleEvents)},
		},
		Code:  []calling.Code{{In: func(_, src string) bool { return declaresMapping(src) }, Read: annotatedCallbacks}},
		Files: []calling.Files{{List: naming.Listing(p.Host.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(mappingsDir)), xmlExtension), Read: mappedCallbacks}},
	}
	for name := range strings.FieldsSeq(lifecycleEvents) {
		rules.Marking = append(rules.Marking, calling.Marking{Kind: calling.Model, Attribute: nsORM + name})
	}
	return rules
}

// annotatedCallbacks finds the methods with an annotation such as @ORM\PrePersist.
func annotatedCallbacks(in calling.Reading, found *calling.Found) {
	for class, m := range in.Methods() {
		for at := range annotatedEvents(in, m.Doc()) {
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: class, Method: m.Name().Span().Text(in.Src)}, At: at, Itself: true})
		}
	}
}

func annotatedEvents(in calling.Reading, doc ast.Span) func(func(ast.Span) bool) {
	return func(yield func(ast.Span) bool) {
		text := doc.Text(in.Src)
		for i := 0; ; {
			at := strings.Index(text[i:], annotationMark)
			if at < 0 {
				return
			}
			start := i + at + len(annotationMark)
			i = nameEnd(text, start)
			class := in.Names.Class(text[start:i], doc.Start)
			for name := range strings.FieldsSeq(lifecycleEvents) {
				if token.EqualFoldASCII(class, nsORM+name) && !yield(ast.Span{Start: doc.Start + uint32(start), End: doc.Start + uint32(i)}) {
					return
				}
			}
		}
	}
}

// mappedCallbacks reads the callbacks and listeners in a mapping of XML.
func mappedCallbacks(path, src string, found *calling.Found) error {
	err := xmlattr.Walk(src, func(t xml.StartElement, at ast.Span, within []xml.StartElement) {
		value := func(of xml.StartElement, name string) string { return xmlattr.Value(of, token.TextNone, name) }
		run := func(class, method string) {
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: class, Method: method, IfAny: t.Name.Local == xmlListener}, At: at})
		}
		switch t.Name.Local {
		case xmlEntity, xmlDocument:
			if repository := value(t, xmlRepositoryClass); repository != token.TextNone {
				run(qualifyClass(namespaceOf(value(t, xmlName)), repository), token.TextConstructor)
			}
		case xmlListener:
			for name := range strings.FieldsSeq(lifecycleEvents) {
				run(value(t, xmlClass), name)
			}
		case xmlCallback:
			for _, of := range within {
				switch of.Name.Local {
				case xmlEntity, xmlDocument, xmlMappedSuperclass:
					run(value(of, xmlName), value(t, xmlMethod))
				case xmlListener:
					run(value(of, xmlClass), value(t, xmlMethod))
				}
			}
		}
	})
	if err != nil {
		return parser.FileError(path, err)
	}
	return nil
}
