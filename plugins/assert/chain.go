package assert

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	namespaceAssert     = `Assert\`
	classAssert         = namespaceAssert + `Assert`
	classAssertionChain = namespaceAssert + `AssertionChain`
	classLazyAssertion  = namespaceAssert + `LazyAssertion`

	methodThat          = "that"
	methodThatNullOr    = "thatNullOr"
	methodThatAll       = "thatAll"
	methodThatAllNullOr = "thatAllNullOr"
	methodVerifyNow     = "verifyNow"
)

type modifiers struct {
	nullOr bool
	all    bool
}

func (m modifiers) any() bool { return m.nullOr || m.all }

func (m modifiers) wrap(a *types.Arena, t types.Type) types.Type {
	if m.all {
		t = eachOf(a, t)
	}
	if m.nullOr {
		t = orNull(a, t)
	}
	return t
}

func (m modifiers) with(other modifiers) modifiers {
	return modifiers{nullOr: m.nullOr || other.nullOr, all: m.all || other.all}
}

func (m modifiers) modified(method string) (modifiers, bool) {
	switch {
	case strings.EqualFold(method, prefixNullOr):
		m.nullOr = true
	case strings.EqualFold(method, prefixAll):
		m.all = true
	default:
		return m, false
	}
	return m, true
}

type start struct {
	name string
	mods modifiers
}

func starts() []start {
	return []start{
		{name: methodThat},
		{name: methodThatNullOr, mods: modifiers{nullOr: true}},
		{name: methodThatAll, mods: modifiers{all: true}},
		{name: methodThatAllNullOr, mods: modifiers{nullOr: true, all: true}},
	}
}

type chains struct {
	cb     *codex.Codebase
	listed []check
	checks map[string]check
	starts []start
	args   []types.Type
	links  []analyzer.Link
	out    []analyzer.Narrowing
}

func newChains(cb *codex.Codebase, l library) *chains {
	c := &chains{cb: cb, listed: l.checks, checks: make(map[string]check, len(l.checks)), starts: starts()}
	for _, ch := range l.checks {
		c.checks[token.ToLowerASCII(ch.name)] = ch
	}
	return c
}

func (c *chains) check(name string) (check, bool) {
	ch, ok := c.checks[token.ToLowerASCII(name)]
	return ch, ok
}

func (c *chains) started(l analyzer.Link) (modifiers, bool) {
	for _, s := range c.starts {
		static := l.Kind == analyzer.StaticCall && strings.EqualFold(l.Callee.Name, s.name) && c.cb.Extends(l.Callee.Class, classAssert)
		function := l.Kind == analyzer.FunctionCall && strings.EqualFold(l.Callee.Name, namespaceAssert+s.name)
		if static || function {
			return s.mods, true
		}
	}
	return modifiers{}, false
}

func (c *chains) narrowing(a *types.Arena, ch check, value types.Type, args []types.Type, m modifiers) (types.Type, bool) {
	if ch.negated && m.any() || len(args) < ch.need {
		return types.Type{}, false
	}
	c.args = append(append(c.args[:0], value), args...)
	t, ok := ch.narrow(a, c.args)
	if !ok {
		return types.Type{}, false
	}
	return m.wrap(a, t), true
}

type chainAssertion struct{ *chains }

func (c chainAssertion) Callees() []analyzer.Callee {
	out := make([]analyzer.Callee, 0, len(c.listed))
	for _, ch := range c.listed {
		out = append(out, analyzer.Callee{Class: classAssertionChain, Name: ch.name})
	}
	return out
}

func (c chainAssertion) Specify(call analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	ch, ok := c.check(call.Callee.Name)
	if when != codex.Asserts || !ok {
		return nil
	}
	var m modifiers
	for k := 1; ; k++ {
		l, ok := call.Link(k)
		if !ok {
			return nil
		}
		if s, ok := c.started(l); ok {
			if len(l.Args) <= valueArg {
				return nil
			}
			t, ok := c.narrowing(call.Arena, ch, l.Args[valueArg], call.Args, s.with(m))
			if !ok {
				return nil
			}
			c.out = append(c.out[:0], analyzer.Narrowing{Link: k, Arg: valueArg, Type: t, Negated: ch.negated})
			return c.out
		}
		if l.Kind != analyzer.MethodCall || l.Callee.Class != classAssertionChain {
			return nil
		}
		m, _ = m.modified(l.Callee.Name)
	}
}

type lazyAssertion struct{ *chains }

func (lazyAssertion) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: classLazyAssertion, Name: methodVerifyNow}}
}

func (c lazyAssertion) Specify(call analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.Asserts {
		return nil
	}
	c.links = c.links[:0]
	for k := 1; ; k++ {
		l, ok := call.Link(k)
		if !ok || l.Kind != analyzer.MethodCall || l.Callee.Class != classLazyAssertion {
			break
		}
		c.links = append(c.links, l)
	}
	c.out = c.out[:0]
	subject, active := 0, false
	var m modifiers
	for i, l := range slices.Backward(c.links) {
		if strings.EqualFold(l.Callee.Name, methodThat) {
			subject, active, m = i, len(l.Args) > valueArg, modifiers{}
			continue
		}
		if next, ok := m.modified(l.Callee.Name); ok {
			m = next
			continue
		}
		ch, ok := c.check(l.Callee.Name)
		if !active || !ok {
			continue
		}
		if t, ok := c.narrowing(call.Arena, ch, c.links[subject].Args[valueArg], l.Args, m); ok {
			c.out = append(c.out, analyzer.Narrowing{Link: subject + 1, Arg: valueArg, Type: t, Negated: ch.negated})
		}
	}
	return c.out
}
