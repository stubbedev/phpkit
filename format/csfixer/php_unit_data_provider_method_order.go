package csfixer

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitDataProviderMethodOrder struct {
	onAll
	after bool
}

func newPhpUnitDataProviderMethodOrder(o *options) fixer {
	return phpUnitDataProviderMethodOrder{
		onAll: phpUnitCandidate,
		after: o.choice(optionPlacement, valueAfter, valueAfter, valueBefore) == valueAfter,
	}
}

func (r phpUnitDataProviderMethodOrder) fix(f *file) {
	f.eachTestCase(func(open, _ int) {
		elements := f.orderedElements(open)
		if len(elements) == 0 {
			return
		}
		end := elements[len(elements)-1].end
		usages := f.providedTests(open, end)
		move := placeBefore
		if r.after {
			move = placeAfter
		}
		if move(elements, usages) {
			f.arrangeElements(open, end, elements)
		}
	})
}

// providedTest is a test with the name of a provider of it.
type providedTest struct {
	index, offset  int
	test, provider string
}

// providedTests gives the tests with their providers in the order that they are written.
func (f *file) providedTests(open, end int) []providedTest {
	var all []providedTest
	for _, p := range f.dataProviders(open, end) {
		first := len(all)
		for _, usage := range p.usages {
			test := f.nextMethodName(usage.index, end)
			if test == tokens.None {
				continue
			}
			of := providedTest{index: test, offset: usage.offset, test: f.At(test).Text, provider: f.At(p.name).Text}
			if at := slices.IndexFunc(all[first:], func(t providedTest) bool { return t.index == test }); at >= 0 {
				all[first+at] = of
				continue
			}
			all = append(all, of)
		}
	}
	slices.SortStableFunc(all, func(a, b providedTest) int {
		return cmp.Or(cmp.Compare(a.index, b.index), cmp.Compare(a.offset, b.offset))
	})
	return all
}

func (f *file) nextMethodName(from, end int) int {
	for i := from; i <= end; i++ {
		if name := f.Next(i); f.At(i).Is(token.Function) && name <= end && f.At(name).Is(token.Identifier) {
			return name
		}
	}
	return tokens.None
}

// placeBefore moves each provider before the first test that it is for, and tells whether it moved any.
func placeBefore(elements []orderedElement, usages []providedTest) bool {
	moved := false
	placed := map[string]bool{}
	for _, usage := range usages {
		if !placed[usage.provider] {
			placed[usage.provider] = true
			moved = moveMethod(elements, usage.test, usage.provider, 0) || moved
		}
	}
	return moved
}

// placeAfter moves each provider after the test that it is for and the other providers of that. One
// that was moved for a test moves again for a later one.
func placeAfter(elements []orderedElement, usages []providedTest) bool {
	moved := false
	placed := map[string]bool{}
	var last providedTest
	for _, usage := range usages {
		if placed[usage.provider] {
			continue
		}
		keep := usage.test
		if keep == last.test {
			keep = last.provider
		}
		last = usage
		if moveMethod(elements, keep, usage.provider, 1) {
			moved = true
		} else {
			placed[usage.provider] = true
		}
	}
	return moved
}

// moveMethod puts a method right before another one, or with offset 1 right after it, and tells whether
// it was elsewhere.
func moveMethod(elements []orderedElement, keep, move string, offset int) bool {
	to, from := methodNamed(elements, keep), methodNamed(elements, move)
	if to < 0 || from < 0 || from == to {
		return false
	}
	to += offset
	if from < to {
		to--
	}
	if from == to {
		return false
	}
	e := elements[from]
	if from < to {
		copy(elements[from:to], elements[from+1:to+1])
	} else {
		copy(elements[to+1:from+1], elements[to:from])
	}
	elements[to] = e
	return true
}

func methodNamed(elements []orderedElement, name string) int {
	at := tokens.None
	for i, e := range elements {
		if e.kind == valueMethod && e.name == name {
			at = i
		}
	}
	return at
}
