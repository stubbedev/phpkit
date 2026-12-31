package symfony

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	getMethod          = "get"
	hasMethod          = "has"
	getParameterMethod = "getParameter"
	hasParameterMethod = "hasParameter"
	nullOnInvalid      = "NULL_ON_INVALID_REFERENCE"
	paramID            = "id"

	codePrivateService = "symfony-private-service"
	idPrivateService   = "symfonyContainer.privateService"
	msgPrivateService  = `service "%s" is private`
	codeUnknownService = "symfony-unknown-service"
	idUnknownService   = "symfonyContainer.serviceNotFound"
	msgUnknownService  = `service "%s" is not registered in the container`
	topicService       = "symfony.service"
)

var (
	privateService = analyzer.RegisterCode(analyzer.CodeSpec{Name: codePrivateService, Format: msgPrivateService, PHPStan: idPrivateService})
	unknownService = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownService, Format: msgUnknownService, PHPStan: idUnknownService})
)

var (
	serviceGetters = []analyzer.Callee{{Class: extension.ClassPsrContainer, Name: getMethod}, {Class: extension.ClassAbstractController, Name: getMethod}}
	serviceHassers = []analyzer.Callee{{Class: extension.ClassPsrContainer, Name: hasMethod}, {Class: extension.ClassAbstractController, Name: hasMethod}}
)

var privateAccessors = [...]string{classTestContainer, classOldSubscriber, classServiceSubscriber, classServiceLocator}

func (r *resolver) containerReturns() []extension.Return {
	return []extension.Return{
		{On: serviceGetters, Of: r.get},
		{On: serviceHassers, Of: r.has},
		{On: []analyzer.Callee{
			{Class: classContainer, Name: getParameterMethod},
			{Class: extension.ClassAbstractController, Name: getParameterMethod},
			{Class: classParameterBag, Name: getMethod},
		}, Of: r.getParameter},
		{On: []analyzer.Callee{{Class: classContainer, Name: hasParameterMethod}, {Class: classParameterBag, Name: hasMethod}}, Of: r.hasParameter},
	}
}

func (r *resolver) parameterBag(c analyzer.Call) bool {
	k, ok := r.cb.Class(c.Callee.Class)
	return ok && k.Extends(classContainerBag)
}

func (r *resolver) get(c analyzer.Call) (types.Type, bool) {
	if r.parameterBag(c) {
		return r.getParameter(c)
	}
	id, ok := textArg(c, paramID)
	if !ok {
		return types.Type{}, false
	}
	t := r.service(id)
	if t.IsNil() {
		return types.Type{}, false
	}
	t = c.Arena.Import(t)
	if behaviour := extension.Arg(c, 1); behaviour.Kind() == types.KindIntLit && r.nullable(behaviour.IntValue()) {
		return c.Arena.Union(t, c.Arena.Null()), true
	}
	return t, true
}

func (r *resolver) containerChecks() []extension.Check {
	return []extension.Check{{On: serviceGetters, Run: r.checkService}}
}

func (r *resolver) checkService(c analyzer.Call) {
	if !r.app.compiled {
		return
	}
	i, ok := extension.Argument(c, 0, paramID)
	if !ok {
		return
	}
	id, ok := extension.Text(c.Args[i])
	if !ok {
		return
	}
	_, private := r.app.private[id]
	_, known := r.app.services[id]
	if known && !private || r.parameterBag(c) {
		return
	}
	if private && !r.reachesPrivate(c) {
		c.Report(privateService, i, id)
	}
	if !known && !c.Guarded(serviceGuard(id)) {
		c.Report(unknownService, analyzer.WholeCall, id)
	}
}

func serviceGuard(id string) analyzer.Guard { return analyzer.Guard{Topic: topicService, Subject: id} }

type serviceGuards struct {
	r   *resolver
	out [1]analyzer.Guard
}

func (*serviceGuards) Callees() []analyzer.Callee { return serviceHassers }

func (g *serviceGuards) Guards(c analyzer.Call, when codex.AssertKind) []analyzer.Guard {
	if when != codex.AssertsIfTrue {
		return nil
	}
	id, ok := textArg(c, paramID)
	if !ok || g.r.parameterBag(c) {
		return nil
	}
	g.out[0] = serviceGuard(id)
	return g.out[:]
}

func (r *resolver) reachesPrivate(c analyzer.Call) bool {
	receiver := c.Callee.Class
	if c.Receiver.Kind() == types.KindNamed {
		receiver = c.Receiver.Class()
	}
	for _, class := range privateAccessors {
		if r.cb.Extends(receiver, class) {
			return true
		}
	}
	return r.cb.Extends(c.Caller.Class, classServiceSubscriber) || r.cb.Extends(receiver, classContainer) && r.cb.Extends(c.Caller.Class, classKernelTestCase)
}

func (r *resolver) service(id string) types.Type {
	return r.services.Get(id, func() types.Type {
		if class, ok := r.app.services[id]; ok {
			return extension.Named(r.cb, r.arena, class)
		}
		if class := extension.Named(r.cb, r.arena, id); !class.IsNil() {
			return class
		}
		return extension.Named(r.cb, r.arena, r.app.builtClass(id))
	})
}

func (r *resolver) has(c analyzer.Call) (types.Type, bool) {
	if r.parameterBag(c) {
		return r.hasParameter(c)
	}
	id, ok := textArg(c, paramID)
	if !ok || !r.app.compiled || r.app.varying {
		return types.Type{}, false
	}
	_, private := r.app.private[id]
	if private && r.reachesPrivate(c) {
		return types.Type{}, false
	}
	_, known := r.app.services[id]
	return c.Arena.BoolLit(known && !private), true
}

func (app *App) answer(dst *types.Arena, known bool) (types.Type, bool) {
	if !app.varying && (known || app.compiled) {
		return dst.BoolLit(known), true
	}
	return types.Type{}, false
}

func (r *resolver) getParameter(c analyzer.Call) (types.Type, bool) {
	name, ok := textArg(c, paramName)
	if !ok {
		return types.Type{}, false
	}
	return extension.Imported(c.Arena, r.app.parameters[name])
}

func (r *resolver) hasParameter(c analyzer.Call) (types.Type, bool) {
	name, ok := textArg(c, paramName)
	if !ok {
		return types.Type{}, false
	}
	_, known := r.app.parameters[name]
	return r.app.answer(c.Arena, known)
}

func (r *resolver) nullable(behaviour int64) bool {
	v, ok := r.intConstant(classContainer, nullOnInvalid)
	return ok && v == behaviour
}
