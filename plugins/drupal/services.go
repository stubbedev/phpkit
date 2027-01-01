package drupal

import (
	"strings"

	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
)

const (
	parentKey    = "parent"
	factoryKey   = "factory"
	serviceCall  = ":"
	factoryParts = 2
)

type factory struct {
	service string
	class   string
	method  string
}

type service struct {
	class   string
	alias   string
	parent  string
	factory factory
}

func readServices(files reader, paths []string) (map[string]service, error) {
	services := map[string]service{}
	for _, path := range paths {
		src, err := files.read(path)
		if err != nil {
			return nil, err
		}
		yaml.Read(strings.Clone(src), func(doc yaml.Node) { parseServices(doc, services) })
	}
	for id := range services {
		if s, ok := resolveService(services, id, 0); ok {
			services[id] = s
			continue
		}
		delete(services, id)
	}
	return services, nil
}

// resolveService goes over as many others as there are at most, as one that is passed again leads in a circle.
func resolveService(raw map[string]service, id string, passed int) (service, bool) {
	s, ok := raw[id]
	if !ok || passed > len(raw) {
		return service{}, false
	}
	if s.alias != token.TextNone {
		return resolveService(raw, s.alias, passed+1)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone && s.parent != token.TextNone {
		return resolveService(raw, s.parent, passed+1)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone && strings.Contains(id, token.TextNamespaceSeparator) {
		s.class = strings.TrimPrefix(id, token.TextNamespaceSeparator)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone {
		return service{}, false
	}
	return service{class: s.class, factory: s.factory}, true
}

// parseServices adds the services the files before did not declare.
func parseServices(doc yaml.Node, out map[string]service) {
	services, ok := doc.Get(extension.ServicesKey)
	if !ok {
		return
	}
	for _, it := range services.Items {
		if _, declared := out[it.Key]; !declared && !strings.HasPrefix(it.Key, extension.PrivateServicePrefix) {
			out[it.Key] = serviceOf(it.Value)
		}
	}
}

func serviceOf(def yaml.Node) service {
	switch def.Kind {
	case yaml.Plain, yaml.Quoted:
		if target, ok := strings.CutPrefix(def.Text, extension.ServiceReference); ok {
			return service{alias: target}
		}
	case yaml.Map:
		var s service
		for _, it := range def.Items {
			s.set(it.Key, it.Value)
		}
		return s
	}
	return service{}
}

func (s *service) set(key string, value yaml.Node) {
	switch key {
	case extension.ServiceClassKey:
		if class := value.Text; class != token.TextNone && !strings.HasPrefix(class, extension.ParameterMark) {
			s.class = strings.TrimPrefix(class, token.TextNamespaceSeparator)
		}
	case extension.ServiceAliasKey:
		s.alias = strings.TrimPrefix(value.Text, extension.ServiceReference)
	case parentKey:
		s.parent = strings.TrimPrefix(value.Text, extension.ServiceReference)
	case factoryKey:
		if value.Kind == yaml.Seq {
			s.factory = factoryOf(value.Items)
			return
		}
		s.factory = factoryText(value.Text)
	}
}

func factoryOf(items []yaml.Item) factory {
	if len(items) != factoryParts {
		return factory{}
	}
	target, method := items[0].Value.Text, items[1].Value.Text
	if service, ok := strings.CutPrefix(target, extension.ServiceReference); ok {
		return factory{service: service, method: method}
	}
	return factory{class: strings.TrimPrefix(target, token.TextNamespaceSeparator), method: method}
}

func factoryText(s string) factory {
	if class, method, ok := strings.Cut(s, token.TextDoubleColon); ok {
		return factory{class: strings.TrimPrefix(class, token.TextNamespaceSeparator), method: method}
	}
	if svc, method, ok := strings.Cut(s, serviceCall); ok {
		return factory{service: strings.TrimPrefix(svc, extension.ServiceReference), method: method}
	}
	return factory{}
}
