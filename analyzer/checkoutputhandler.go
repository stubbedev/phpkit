package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionObClean             = "ob_clean"
	functionObFlush             = "ob_flush"
	functionPhpinfo             = "phpinfo"
	functionHighlightFile       = "highlight_file"
	functionShowSource          = "show_source"
	functionPhpStripped         = "php_strip_whitespace"
	functionOutputAddRewriteVar = "output_add_rewrite_var"
)

// buffering tells which calls of a function use an output buffer.
type buffering uint8

const (
	buffersAlways buffering = iota + 1
	buffersReturning
)

// buffersOutput are the functions that PHP refuses while an output handler runs.
var buffersOutput = map[string]buffering{
	functionObStart:             buffersAlways,
	functionObClean:             buffersAlways,
	functionObFlush:             buffersAlways,
	functionObEndClean:          buffersAlways,
	functionObEndFlush:          buffersAlways,
	functionObGetClean:          buffersAlways,
	functionObGetFlush:          buffersAlways,
	functionPhpinfo:             buffersAlways,
	functionPhpStripped:         buffersAlways,
	functionOutputAddRewriteVar: buffersAlways,
	functionHighlightString:     buffersReturning,
	functionHighlightFile:       buffersReturning,
	functionShowSource:          buffersReturning,
}

type outputHandlerChecking struct{}

func (outputHandlerChecking) Callees() []Callee { return []Callee{{Name: functionObStart}} }

func (outputHandlerChecking) CheckCall(c Call) {
	if a := c.from; len(c.args) > firstArg && a.quiet == 0 && a.enabled.has(BufferingInOutputHandler) {
		a.outputHandled(c.args[firstArg])
	}
}

// outputHandled reports the first call in the code of an output handler that PHP refuses there:
// where it is written in a lambda, and else at the handler, which may be registered elsewhere too.
func (a *Analyzer) outputHandled(handler argument) {
	site, ok := a.handlerSite(handler)
	if !ok {
		return
	}
	named := !isLambda(handler.value)
	reported := false
	ast.Walk(site.body, func(n ast.Node) bool {
		if name, refused := a.refusedInHandler(site, n); refused && !reported {
			at := n.Span()
			if named {
				at = handler.span
			}
			a.reportFormatted(BufferingInOutputHandler, at, []any{name})
			reported = true
		}
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindClassDecl, ast.KindFunctionDecl:
			return false
		}
		return !reported
	})
}

// handlerSite gives the body of a written lambda, or of the function or method that a handler
// names.
func (a *Analyzer) handlerSite(handler argument) (bodySite, bool) {
	if closure, ok := ast.As[ast.Closure](handler.value); ok {
		return bodySite{body: closure.Body().Node(), src: a.src}, true
	}
	if arrow, ok := ast.As[ast.ArrowFunction](handler.value); ok {
		return bodySite{body: arrow.Body().Node(), src: a.src}, true
	}
	if d, ok := a.calleeOf(handler.typ); ok && !a.cb.Builtin(d.member.File()) {
		return a.siteOf(d)
	}
	return bodySite{}, false
}

func (a *Analyzer) refusedInHandler(site bodySite, n ast.Node) (string, bool) {
	call, ok := ast.As[ast.Call](n)
	if !ok {
		return token.TextNone, false
	}
	var few [fewTargets]declared
	targets, resolved := a.siteTargets(site, n, few[:0])
	if !resolved || !a.cb.Builtin(targets[0].member.File()) {
		return token.TextNone, false
	}
	name := targets[0].member.Name()
	switch buffersOutput[name] {
	case buffersAlways:
		return name, true
	case buffersReturning:
		args := call.Args().Args()
		return name, args.Len() > secondArg && strings.EqualFold(args.At(secondArg).Value().Span().Text(site.src.Text), token.TextTrue)
	}
	return token.TextNone, false
}
