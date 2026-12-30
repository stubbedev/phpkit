package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type selfStaticAccessor struct{}

var (
	closableClasses = tokens.SetOf(token.Class, token.Enum)
	staticUses      = tokens.SetOf(token.DoubleColon, token.New, token.InstanceOf)
	bracesOrClass   = tokens.SetOf(token.LeftBrace, token.RightBrace, token.Class)
)

func (selfStaticAccessor) candidate(l *tokens.List) bool {
	return l.Found(token.Static) && l.FoundAny(closableClasses) && l.FoundAny(staticUses)
}

func (selfStaticAccessor) fix(f *file) {
	for i := f.NextOf(0, closableClasses); i != tokens.None; i = f.NextOf(i, closableClasses) {
		if f.At(i).Is(token.Enum) || f.ClassModifiers(i).Final != tokens.None || f.IsAnonymousClass(i) {
			i = f.staticToSelf(i)
		}
	}
}

// staticToSelf replaces static in the class at a place, but not in its closures, and gives where the
// class ends.
func (f *file) staticToSelf(class int) int {
	i := f.NextOf(class, leftBrace)
	for braces := 1; braces > 0; {
		i++
		switch t := f.At(i); {
		case t.Is(token.LeftBrace):
			braces++
		case t.Is(token.RightBrace):
			braces--
		case t.Is(token.Function):
			if f.IsLambda(i) {
				i = f.staticToSelfInClosure(i)
			}
		case t.Is(token.New), t.Is(token.InstanceOf):
			i = f.Next(i)
			if f.At(i).Is(token.Static) {
				f.Set(i, tokens.Name(token.TextSelf))
			}
		case t.Is(token.Static):
			if operator := f.Next(i); f.At(operator).Is(token.DoubleColon) {
				f.Set(i, tokens.Name(token.TextSelf))
				i = operator
			}
		}
	}
	return i
}

func (f *file) staticToSelfInClosure(function int) int {
	i := f.NextOf(function, leftBrace)
	for braces := 1; braces > 0; {
		i = f.NextOf(i, bracesOrClass)
		switch f.At(i).Kind {
		case token.LeftBrace:
			braces++
		case token.RightBrace:
			braces--
		default:
			i = f.staticToSelf(i)
		}
	}
	return i
}
