// Package servicecalls reads what a container runs as it makes the services of a configuration in the
// form that Symfony has, which other frameworks share.
package servicecalls

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
)

const (
	// HandlerTag is the tag of what handles messages.
	HandlerTag = "messenger.message_handler"
	// CommandMethods are what runs of a command of the console.
	CommandMethods     = "initialize interact execute configure __invoke run complete"
	namePartSeparators = "._- "
	aliasMark          = "|"
	keyFactory         = "factory"
	keyConfigurator    = "configurator"
	keyCalls           = "calls"
	commandTag         = "console.command"
	eventMethodStart   = "on"
	keyTags            = "tags"
	keyName            = "name"
	keyEvent           = "event"
	keyMethod          = "method"
	keyHandles         = "handles"
	keyCommand         = "command"
)

// KeySpan gives the place of the key of an entry.
func KeySpan(it yaml.Item) ast.Span { return ast.Span{Start: it.At, End: it.End} }

// BeforeAliases gives the name of a command that may have others after it.
func BeforeAliases(name string) string {
	name, _, _ = strings.Cut(name, aliasMark)
	return name
}

// ListenerFor names the method that listens to an event as RegisterListenersPass does.
func ListenerFor(event string) string {
	event = event[strings.LastIndex(event, token.TextNamespaceSeparator)+1:]
	var out strings.Builder
	out.WriteString(eventMethodStart)
	for _, part := range strings.FieldsFunc(event, func(r rune) bool { return strings.ContainsRune(namePartSeparators, r) }) {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}

// Tagged has the method run that a tag of a service names.
func Tagged(class, tag string, option func(string) string, at ast.Span, found *calling.Found) {
	method, event := option(keyMethod), option(keyEvent)
	call := calling.Call{Kind: calling.Service, At: at}
	switch {
	case tag == HandlerTag:
		call.Kind, event = calling.Job, option(keyHandles)
	case tag == commandTag:
		call.Kind, event = calling.Command, BeforeAliases(option(keyCommand))
	case event != token.TextNone:
		call.Kind = calling.Event
	}
	methods := []string{method}
	if method == token.TextNone {
		switch call.Kind {
		case calling.Event:
			methods = []string{ListenerFor(event), strings.TrimPrefix(event, eventMethodStart), token.TextInvoke}
		case calling.Job:
			methods[0] = token.TextInvoke
		case calling.Command:
			methods = strings.Fields(CommandMethods)
		default:
			return
		}
	}
	if event != token.TextNone {
		call.On.Name = event
		if strings.Contains(event, token.TextNamespaceSeparator) {
			call.On = calling.Subject{Class: strings.TrimPrefix(event, token.TextNamespaceSeparator)}
		}
	}
	for _, name := range methods {
		call.Runs = calling.Target{Class: class, Method: name}
		found.Run(call)
	}
}

// SpanOf gives the place of an entry, or of the one around it where it has none.
func SpanOf(it yaml.Item, around ast.Span) ast.Span {
	if it.End == 0 {
		return around
	}
	return KeySpan(it)
}

// Read finds what the container runs to make the services of a file.
func Read(doc yaml.Node, classOf func(id string) string, found *calling.Found) {
	services, _ := doc.Get(extension.ServicesKey)
	for _, it := range services.Items {
		if !extension.IsServiceID(it.Key) {
			continue
		}
		at := KeySpan(it)
		class := classOf(it.Key)
		if c, ok := it.Value.Get(extension.ServiceClassKey); ok && c.Text != token.TextNone {
			class = c.Text
		}
		if it.Value.Kind == yaml.Null || it.Value.Kind == yaml.Map {
			Makes(class, token.TextConstructor, at, found)
		}
		for _, key := range [...]string{keyFactory, keyConfigurator} {
			if by, ok := it.Value.Get(key); ok {
				madeBy(by, classOf, class, at, found)
			}
		}
		calls, _ := it.Value.Get(keyCalls)
		for _, call := range calls.Items {
			for _, name := range calledIn(call.Value) {
				Makes(class, name, SpanOf(call, at), found)
			}
		}
		tags, _ := it.Value.Get(keyTags)
		for _, tag := range tags.Items {
			name := tag.Value.Text
			options := tag.Value
			if n, ok := options.Get(keyName); ok {
				name = n.Text
			} else if options.Kind == yaml.Map && len(options.Items) == 1 {
				name, options = options.Items[0].Key, options.Items[0].Value
			}
			Tagged(class, name, func(key string) string { value, _ := options.Get(key); return value.Text }, SpanOf(tag, at), found)
		}
	}
}

// Makes has a method run of a service as it is made.
func Makes(class, method string, at ast.Span, found *calling.Found) {
	found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: strings.TrimPrefix(class, token.TextNamespaceSeparator), Method: method}, At: at})
}

// calledIn gives the methods that an entry of the calls of a service names: [setLogger, [...]],
// {method: setLogger} or {setLogger: [...]}.
func calledIn(n yaml.Node) (methods []string) {
	if n.Kind == yaml.Seq && len(n.Items) > 0 {
		return []string{n.Items[0].Value.Text}
	}
	if method, ok := n.Get(keyMethod); ok {
		return []string{method.Text}
	}
	for _, it := range n.Items {
		methods = append(methods, it.Key)
	}
	return methods
}

// madeBy reads a factory: ['@id', 'create'], [null, 'create'], 'Factory::create' or '@id'.
func madeBy(by yaml.Node, classOf func(string) string, class string, at ast.Span, found *calling.Found) {
	if by.Kind == yaml.Seq {
		if len(by.Items) != codex.CallablePairItems {
			return
		}
		if of := by.Items[0].Value; of.Kind != yaml.Null {
			class = classOf(of.Text)
		}
		Makes(class, by.Items[1].Value.Text, at, found)
		return
	}
	if target, ok := calling.Method(by.Text, token.TextInvoke); ok {
		Makes(classOf(target.Class), target.Method, at, found)
	}
}
