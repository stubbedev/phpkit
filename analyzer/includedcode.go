package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
)

// included lets the code of a file do to the variables here what it does. A file that is
// known writes the variables that it names, and any other one may write all of them.
func (a *Analyzer) included(e ast.Include, s *scope) {
	does, known := a.cb.Included(a, a.file.Path(), e.Span())
	if !known {
		a.unknownRan(s)
		return
	}
	if does.Effects {
		s.dropPath(bufferKey)
		a.anythingRan(s)
		for _, names := range does.Names {
			for _, name := range names {
				a.reachedWritten(name, s)
			}
		}
	}
	for _, name := range does.Names[codex.NameLent] {
		a.mayBeWritten(name, a.anyWritten(), s)
	}
	for _, name := range does.Names[codex.NameWritten] {
		a.includedWrote(name, s)
	}
}

// includedWrote leaves nothing known of a variable that included code writes. It is not
// certain to have run, nor to have written it on each path, which nobody is told of.
func (a *Analyzer) includedWrote(name string, s *scope) {
	if name == token.TextThis || superglobals[name] {
		return
	}
	if !s.surelyHolds(name) {
		s.unset(name)
		s.maySet(name)
		return
	}
	written := valued{}
	if a.strict&StrictCallees != 0 {
		written = a.anyWritten()
	}
	s.set(name, written)
	s.holderWritten(name)
}

// unknownRan lets code of which nothing is known run with the variables here.
func (a *Analyzer) unknownRan(s *scope) {
	s.dropPath(bufferKey)
	a.anythingRan(s)
	a.anyMayBeWritten(a.anyWritten(), everyName, s)
	a.reachedWritten(token.TextThis, s)
	s.extract()
}

func everyName(string) bool { return true }

// anyMayBeWritten lets the variables of some names be written.
func (a *Analyzer) anyMayBeWritten(written valued, reached func(name string) bool, s *scope) {
	for _, name := range s.names() {
		if reached(name) {
			a.mayBeWritten(name, written, s)
		}
	}
}

// mayBeWritten joins what a variable holds with what code may have written to it. Without
// StrictCallees it is only doubted.
func (a *Analyzer) mayBeWritten(name string, written valued, s *scope) {
	held, ok := s.get(name)
	if !ok || name == token.TextThis || superglobals[name] {
		return
	}
	if a.strict&StrictCallees == 0 {
		s.doubt(name)
		a.reachedWritten(name, s)
		return
	}
	s.set(name, held.with(written, a.unionOf))
	s.holderWritten(name)
	if held.maybe {
		s.possibly(name)
	}
}

// reachedWritten lets code write to what a variable leads to. Without StrictAliases that is
// only doubted.
func (a *Analyzer) reachedWritten(name string, s *scope) {
	if a.strict&StrictAliases != 0 {
		s.forget(name)
		return
	}
	s.vars.undoubtedUnder(name, func(at int) { s.vars.doubt(at) })
	a.flow.doubts = true
}
