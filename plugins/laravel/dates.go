package laravel

import (
	"bytes"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	classDate         = `Illuminate\Support\Carbon`
	classDateFacade   = `Illuminate\Support\Facades\Date`
	classDateFactory  = `Illuminate\Support\DateFactory`
	functionNow       = "now"
	functionToday     = "today"
	supportNow        = `Illuminate\Support\now`
	supportToday      = `Illuminate\Support\today`
	methodUse         = "use"
	methodUseClass    = "useClass"
	methodUseCallable = "useCallable"
	methodUseFactory  = "useFactory"
)

func mentionsDates(src []byte) bool {
	return bytes.Contains(src, []byte(classDateFacade)) || bytes.Contains(src, []byte(classDateFactory))
}

// datesOf finds what the application has its dates made by: a class, or something of which no class is known.
func (found *findings) datesOf(f *phpfile.File, class string, call ast.StaticCall) {
	if !strings.EqualFold(class, classDateFacade) && !strings.EqualFold(class, classDateFactory) {
		return
	}
	switch {
	case strings.EqualFold(call.Class().Span().Text(f.Src), token.TextStatic):
	case f.Is(call.Name(), methodUse), f.Is(call.Name(), methodUseClass):
		made, _ := macroName(f, call.Args().Args())
		found.dates = append(found.dates, strings.Clone(made))
	case f.Is(call.Name(), methodUseCallable), f.Is(call.Name(), methodUseFactory):
		found.dates = append(found.dates, token.TextNone)
	}
}

func (r *resolver) dateReturns() []extension.Return {
	return []extension.Return{{On: append(extension.Callees(classDateFacade, functionNow, functionToday),
		analyzer.Callee{Name: functionNow}, analyzer.Callee{Name: functionToday}, analyzer.Callee{Name: supportNow}, analyzer.Callee{Name: supportToday}), Of: r.date}}
}

// date gives the class of the dates that the framework makes, which its helpers only tell an interface of.
func (r *resolver) date(c analyzer.Call) (types.Type, bool) {
	class := classDate
	if len(r.app.dates) > 0 {
		class = r.app.dates[0]
	}
	if slices.ContainsFunc(r.app.dates, func(other string) bool { return !strings.EqualFold(other, class) }) {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}
