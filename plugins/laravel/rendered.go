package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	classView          = `Illuminate\View\View`
	classViewOfFactory = `Illuminate\Contracts\View\View`
	classResponse      = `Illuminate\Http\Response`
	functionResponse   = "response"
	methodFile         = "file"
	methodViewInstance = "viewInstance"
)

func (r *resolver) viewReturns() []extension.Return {
	return []extension.Return{
		{On: slices.Concat(extension.Callees(classViewContract, methodMake, methodFile, firstMethod), extension.Callees(classViewFacade, methodMake, methodFile, firstMethod), []analyzer.Callee{{Name: functionView}}), Of: r.view},
		{On: []analyzer.Callee{{Name: functionResponse}}, Of: r.response},
	}
}

// response gives the response that response() makes when it is told anything of it. Without that it gives
// the factory, which the documentation tells by the content alone.
func (r *resolver) response(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(classResponse)
	if !ok || len(c.Args) == 0 {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

// view gives the class of the views that the framework makes, which it only tells the contract of,
// where the application has no factory that makes others.
func (r *resolver) view(c analyzer.Call) (types.Type, bool) {
	if c.Returns.IsNil() || c.Returns.Kind() != types.KindNamed || !strings.EqualFold(c.Returns.Class(), classViewOfFactory) {
		return types.Type{}, false
	}
	root, ok := r.app.FacadeRootNamed(classViewFacade)
	if !ok {
		return types.Type{}, false
	}
	factory, ok := r.cb.Class(root)
	if !ok {
		return types.Type{}, false
	}
	look, ok := factory.Method(methodViewInstance)
	if !ok || !strings.EqualFold(look.Declaring().Name(), classViewFactory) {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(classView)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}
