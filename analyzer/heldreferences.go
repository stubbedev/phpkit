package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// referencesLent forgets what the variables hold that an array given to a call
// refers to: a copy of the array still refers to them.
func (a *Analyzer) referencesLent(d declared, args []argument, s *scope) {
	if len(s.references) == 0 || a.strict&StrictAliases == 0 || a.keepsState(d, args) {
		return
	}
	var nameBuf [aliasBuffer]string
	lent := nameBuf[:0]
	a.quiet++
	for _, arg := range args {
		for _, given := range a.referencedSlots(token.TextNone, arg.value, s) {
			for _, r := range s.references {
				if given.covers(r.slot, false) != absent {
					lent = append(lent, r.name)
				}
			}
		}
	}
	a.quiet--
	for _, name := range lent {
		s.assignCell(name, documented(a.arena.Mixed(types.MixedAny)))
	}
}

// globalAssigned follows a write through $GLOBALS to the variables that a global
// statement bound.
func (a *Analyzer) globalAssigned(target ast.Expr, value valued, s *scope) {
	if len(a.fn.globals) == 0 || a.strict&StrictAliases == 0 {
		return
	}
	d, ok := ast.As[ast.ArrayDimFetch](target)
	if !ok {
		return
	}
	for inner, nested := ast.As[ast.ArrayDimFetch](d.Array()); nested; inner, nested = ast.As[ast.ArrayDimFetch](d.Array()) {
		d, value = inner, documented(a.arena.Mixed(types.MixedAny))
	}
	if v, ok := ast.As[ast.Variable](d.Array()); !ok || ast.VariableName(a.src.Text, v) != token.TextGlobals {
		return
	}
	written, literal := ast.StringValue(d.Dim(), a.src.Text)
	for _, name := range a.fn.globals {
		switch {
		case !literal:
			s.set(name, documented(a.arena.Mixed(types.MixedAny)))
		case name == written:
			s.set(name, value)
		}
	}
}
