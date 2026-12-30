package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitProviderPrefix = "provide"
	phpUnitProviderSuffix = "Cases"
)

type phpUnitDataProviderName struct {
	onAll
	prefix, suffix string
}

func newPhpUnitDataProviderName(o *options) fixer {
	return phpUnitDataProviderName{
		onAll:  phpUnitCandidate,
		prefix: o.text(optionPrefix, phpUnitProviderPrefix),
		suffix: o.text(optionSuffix, phpUnitProviderSuffix),
	}
}

func (r phpUnitDataProviderName) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		providers := f.dataProviders(open, end)
		tests := make([]int, len(providers))
		providersOf := map[int]int{}
		for i, p := range providers {
			used := map[int]bool{}
			for _, usage := range p.usages {
				test := f.NextOf(usage.index, tokens.SetOf(token.Function))
				if !used[test] {
					used[test] = true
					providersOf[test]++
				}
			}
			tests[i] = tokens.None
			if len(used) == 1 {
				tests[i] = f.NextOf(p.usages[0].index, tokens.SetOf(token.Function))
			}
		}
		for i, p := range providers {
			if tests[i] == tokens.None || providersOf[tests[i]] > 1 {
				continue
			}
			if name := r.nameFor(f, tests[i]); !f.declaresMethod(open, end, name) {
				f.renameProvider(p, name)
			}
		}
	})
}

func (f *file) declaresMethod(start, end int, name string) bool {
	for i := start; i <= end; i++ {
		if f.At(i).Is(token.Function) && f.At(f.Next(i)) == tokens.Name(name) {
			return true
		}
	}
	return false
}

// nameFor gives the name of the provider of the test at a place.
func (r phpUnitDataProviderName) nameFor(f *file, test int) string {
	name := f.At(f.NextOf(test, tokens.SetOf(token.Identifier))).Text
	if token.HasPrefixFold(name, phpUnitTestPrefix) {
		name = strings.TrimLeft(name[len(phpUnitTestPrefix):], string(rune(token.CharUnderscore)))
	}
	switch {
	case r.prefix == token.TextNone:
		name = lowerFirst(name)
	case r.prefix[len(r.prefix)-1] != token.CharUnderscore:
		name = upperFirst(name)
	}
	return r.prefix + name + r.suffix
}

func (f *file) renameProvider(p dataProvider, name string) {
	was := f.At(p.name).Text
	f.SetText(p.name, name)
	for _, usage := range p.usages {
		text := f.At(usage.index).Text
		if f.At(usage.index).Is(token.DocComment) {
			f.SetText(usage.index, renameInTags(text, was, name))
			continue
		}
		f.SetText(usage.index, text[:1]+name+text[:1])
	}
}

// renameInTags replaces the name that a provider has after the tags of a docblock.
func renameInTags(doc, was, name string) string {
	r := rewrite{src: doc}
	for rest := doc; ; {
		at := strings.Index(rest, phpUnitDataProviderTag)
		if at < 0 {
			r.put(rest)
			return r.text()
		}
		tag := at + len(phpUnitDataProviderTag)
		start := docs.SkipSpaces(rest, tag)
		if start == tag || !strings.HasPrefix(rest[start:], was) {
			r.put(rest[:start])
			rest = rest[start:]
			continue
		}
		r.put(rest[:start])
		r.put(name)
		rest = rest[start+len(was):]
	}
}
