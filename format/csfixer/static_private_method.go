package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type staticPrivateMethod struct{ onAll }

const functionDebugBacktrace = "debug_backtrace"

func (staticPrivateMethod) fix(f *file) {
	for changed := true; changed; {
		changed = false
		for i := f.Len() - 3; i > 0; i-- {
			if f.At(i).Is(token.Class) && f.makeMethodsStatic(f.NextOf(i, leftBrace)) {
				changed = true
			}
		}
	}
}

// makeMethodsStatic does so in the class with its body at a place, and tells whether it had such methods.
func (f *file) makeMethodsStatic(class int) bool {
	made := map[string]bool{}
	f.eachMethodBody(class, func(function, open, end int) {
		if f.mayBeStatic(function, open, end) {
			made[f.At(f.Next(function)).Text] = true
			f.Insert(function, tokens.Of(token.Static), tokens.Space(oneSpace))
		}
	})
	if len(made) == 0 {
		return false
	}
	f.eachMethodBody(class, func(_, open, end int) { f.callStatically(open, end, made) })
	return true
}

// eachMethodBody goes over the methods of the class with its body at a place that have a body, from the
// last to the first.
func (f *file) eachMethodBody(class int, visit func(function, open, end int)) {
	for i := f.BlockEnd(class) - 1; i > class+1; i-- {
		switch f.At(i).Kind {
		case token.RightBrace:
			i = f.BlockStart(i)
		case token.Function:
			if f.MethodModifiers(i).Abstract == tokens.None {
				open := f.NextOf(i, leftBrace)
				visit(i, open, f.BlockEnd(open))
			}
		}
	}
}

func isObjectBoundMethod(name string) bool {
	switch name {
	case token.TextCloneMethod, token.TextConstructor, token.TextDestructor, token.TextWakeup:
		return true
	default:
		return false
	}
}

func (f *file) mayBeStatic(function, open, end int) bool {
	name := token.ToLowerASCII(f.At(f.Next(function)).Text)
	visibility := f.Prev(function)
	if f.At(visibility).Is(token.Final) {
		visibility = f.Prev(visibility)
	}
	if isObjectBoundMethod(name) || !f.At(visibility).Is(token.Private) || f.At(f.Prev(visibility)).Is(token.Static) {
		return false
	}
	for i := open + 1; i < end-1; i++ {
		switch t := f.At(i); {
		case f.IsAnonymousClass(i):
			i = f.BlockEnd(f.NextOf(i, leftBrace))
		case t.Is(token.Function), t.Is(token.Identifier) && t.Text == functionDebugBacktrace:
			return false
		case t.Is(token.Variable) && t.Text == variableThis:
			if method := f.calledOnThis(i); method == tokens.None || f.At(method).Text != name {
				return false
			}
		}
	}
	return true
}

// calledOnThis gives the place of the name of what is called on the $this at a place, or None.
func (f *file) calledOnThis(this int) int {
	operator := f.Next(this)
	method := f.Next(operator)
	if !f.At(operator).Is(token.ObjectOperator) || !f.At(f.Next(method)).Is(token.LeftParen) {
		return tokens.None
	}
	return method
}

func (f *file) callStatically(open, end int, methods map[string]bool) {
	for i := open + 1; i < end-1; i++ {
		switch t := f.At(i); {
		case t.Is(token.Function):
			start := f.NextOf(i, leftBrace)
			bodyEnd := f.BlockEnd(start)
			if !f.At(f.Prev(i)).Is(token.Static) {
				f.callStatically(start, bodyEnd, methods)
			}
			i = bodyEnd
		case f.IsAnonymousClass(i):
			i = f.BlockEnd(f.NextOf(i, leftBrace))
		case t.Is(token.Variable) && t.Text == variableThis:
			if method := f.calledOnThis(i); method != tokens.None && methods[f.At(method).Text] {
				f.Set(i, tokens.Name(token.TextSelf))
				f.Set(f.Next(i), doubleColon)
			}
		}
	}
}
