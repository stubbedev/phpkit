package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// noteTouched notes the name of a property that a body writes on an object, after those that are
// noted of it from a place on. There is none where it is made at run time.
func (u *staticUses) noteTouched(from int32, site bodySite, target ast.Expr) {
	p, ok := ast.As[ast.PropertyFetch](offsetBase(target))
	if !ok || codex.IsThis(p.Object(), site.src.Text) && site.member != (codex.Member{}) && constructor(site.member) {
		return
	}
	if property, _ := codex.PropertyName(p, site.src.Text); !slices.Contains(u.touched[from:], property) {
		u.touched = append(u.touched, property)
	}
}

// touching lists the bodies followed last that write properties of objects.
func (u *staticUses) touching() spread {
	from := int32(len(u.touches))
	for _, at := range u.pending {
		if !u.bodies[at].touches.empty() {
			u.touches = append(u.touches, at)
		}
	}
	return spread{from, int32(len(u.touches))}
}

// objectsTouched doubts the properties that code writes on objects which came to it other than by
// a name that is known here.
func (a *Analyzer) objectsTouched(reach staticReach, s *scope) {
	if a.forgetsAliases() {
		return
	}
	for at := reach.touches.from; at < reach.touches.to; at++ {
		body := a.staticUses.touches[at]
		for i, to := a.staticUses.bodies[body].touches.from, a.staticUses.bodies[body].touches.to; i < to; i++ {
			if property := a.staticUses.touched[i]; s.vars.undoubtedReader(property) {
				a.bodyTouched(body, property, s)
			}
		}
	}
}

// bodyTouched doubts a property on the objects of the classes on which a body writes it.
func (a *Analyzer) bodyTouched(body int32, property string, s *scope) {
	b := a.staticUses.bodies[body]
	var site bodySite
	var params ast.Nodes[ast.Param]
	if b.lambda.IsNil() {
		site, _ = a.siteOf(b.declared())
	} else {
		var code ast.Node
		code, params, _ = lambdaParts(b.lambda)
		site = a.lambdaSite(code)
	}
	codex.WalkOwnCode(site.body, func(n ast.Node) bool {
		codex.WriteTargets(n, func(target ast.Expr) {
			p, ok := ast.As[ast.PropertyFetch](offsetBase(target))
			if !ok {
				return
			}
			if name, _ := codex.PropertyName(p, site.src.Text); name != property {
				return
			}
			a.touchedOn(site, params, p.Object(), property, s)
		})
		return true
	})
}

func (a *Analyzer) touchedOn(site bodySite, params ast.Nodes[ast.Param], object ast.Expr, property string, s *scope) {
	if v, ok := ast.As[ast.Variable](object); ok && madeAlone(a.receiverUses(site, ast.VariableName(site.src.Text, v))) {
		return
	}
	classes, known := a.lambdaReceivers(site, params, object)
	if !known {
		classes, known = a.siteReceivers(site, object)
	}
	a.pathsDoubted(property, func(path string) bool {
		return !known && a.readsOn(path, property, types.Type{}, s) ||
			slices.ContainsFunc(classes, func(class codex.Class) bool { return a.readsOn(path, property, a.arena.Class(class.Name()), s) })
	}, s)
}

// madeAlone tells whether a variable holds an object that the code with these uses of it makes and
// gives to nothing else.
func madeAlone(uses objectUses, kept bool) bool {
	return kept && uses.assignments == 1 && makesObject(uses.value)
}

func (a *Analyzer) codeReached(reach staticReach, s *scope) {
	a.staticsForgotten(reach, s)
	a.objectsTouched(reach, s)
}

// anyCodeReached doubts what code may write that is not known.
func (a *Analyzer) anyCodeReached(s *scope) {
	a.anyStaticWritten(s)
	a.anyObjectTouched(s)
}

// anyObjectTouched doubts the properties of the objects that other code may refer to. What it does
// to those of the object at hand is followed on its own.
func (a *Analyzer) anyObjectTouched(s *scope) {
	if a.forgetsAliases() {
		return
	}
	a.pathsDoubted(token.TextNone, func(path string) bool {
		variable, _, _ := strings.Cut(path, pathSeparator)
		return variable != token.TextThis
	}, s)
}

// pathsDoubted doubts the paths that read a property and of which reached tells, but for those of an
// object that nothing else can refer to.
func (a *Analyzer) pathsDoubted(property string, reached func(path string) bool, s *scope) {
	var paths []string
	site := a.lambdaSite(a.functionRoot())
	s.vars.undoubtedReading(property, func(_ int, v *variable) {
		if variable, _, _ := strings.Cut(v.name, pathSeparator); reached(v.name) && !madeAlone(a.receiverUsesHere(site, variable)) {
			paths = append(paths, v.name)
		}
	})
	for _, path := range paths {
		s.doubt(path)
		a.flow.doubts = true
	}
}

// readsOn tells whether a path reads a property of an object that may be of a type.
func (a *Analyzer) readsOn(path, property string, on types.Type, s *scope) bool {
	for at := 0; ; {
		next := strings.Index(path[at:], pathSeparator)
		if next < 0 {
			return false
		}
		holder := path[:at+next]
		at += next + len(pathSeparator)
		if label := propertyLabel(path[at:]); property != token.TextNone && label != property && !strings.HasPrefix(label, token.TextVariablePrefix) {
			continue
		}
		if held, ok := s.get(holder); !ok || a.mayBeSame(held.typ, on) {
			return true
		}
	}
}
