package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitDataProvider          = "dataProvider"
	phpUnitDataProviderTag       = phpdoc.TextTagMark + phpUnitDataProvider
	phpUnitDataProviderAttribute = "DataProvider"
)

// dataProvider is a method that gives tests their data.
type dataProvider struct {
	// name is the place of the name of the method.
	name   int
	usages []providerUsage
}

// providerUsage is where a test names its provider: the place of the string in an attribute, or of a
// docblock with where the tag starts in it.
type providerUsage struct {
	index, offset int
}

// dataProviders gives the methods between two places that provide data for others, in their order.
func (f *file) dataProviders(start, end int) []dataProvider {
	named := map[string]int{}
	var order []string
	for i := start; i < end; i++ {
		name := f.NextNonSpace(i)
		if !f.At(i).Is(token.Function) || !f.At(name).Is(token.Identifier) {
			continue
		}
		lower := token.ToLowerASCII(f.At(name).Text)
		if _, known := named[lower]; !known {
			order = append(order, lower)
		}
		named[lower] = name
	}
	usages := map[string][]providerUsage{}
	var used []string
	use := func(provider string, at providerUsage) {
		if usages[provider] == nil {
			used = append(used, provider)
		}
		usages[provider] = append(usages[provider], at)
	}
	for _, method := range order {
		f.eachProviderUsage(named[method], use)
	}
	byName := map[int][]providerUsage{}
	for _, provider := range used {
		if name, ok := named[token.ToLowerASCII(provider)]; ok {
			byName[name] = usages[provider]
		}
	}
	providers := make([]dataProvider, 0, len(byName))
	for name, usages := range byName {
		providers = append(providers, dataProvider{name: name, usages: usages})
	}
	slices.SortFunc(providers, func(a, b dataProvider) int { return cmp.Compare(a.name, b.name) })
	return providers
}

func (f *file) eachProviderUsage(method int, use func(provider string, at providerUsage)) {
	attribute, doc := f.methodHead(method)
	if attribute != tokens.None {
		for _, group := range f.AttributeGroups(attribute) {
			for _, a := range group.Attributes {
				if at := f.providerInAttribute(a); at != tokens.None {
					text := f.At(at).Text
					use(text[1:len(text)-1], providerUsage{index: at})
				}
			}
		}
	}
	if doc == tokens.None {
		return
	}
	text := f.At(doc).Text
	for from := 0; ; {
		at := strings.Index(text[from:], phpUnitDataProviderTag)
		if at < 0 {
			return
		}
		at += from
		from = at + len(phpUnitDataProviderTag)
		start := docs.SkipBlanks(text, from)
		if start == from {
			continue
		}
		if end := providerNameEnd(text, start); end != tokens.None {
			use(text[start:end], providerUsage{index: doc, offset: at})
			from = end
		}
	}
}

// methodHead gives the places of the first attribute and the first docblock between a method and
// what is before it.
func (f *file) methodHead(method int) (attribute, doc int) {
	attribute, doc = tokens.None, tokens.None
	for i := method; !f.At(i).In(methodEdges); {
		i--
		switch f.At(i).Kind {
		case token.Attribute:
			attribute = i
		case token.DocComment:
			doc = i
		}
	}
	return attribute, doc
}

var (
	methodEdges         = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag)
	attributeOrCloseEnd = tokens.SetOf(token.RightParen, token.Attribute)
)

func (f *file) providerInAttribute(a tokens.Attribute) int {
	if f.Resolve(a.Name, f.Next(a.Start), tokens.ImportClass) != phpUnitAttributeSpace+phpUnitDataProviderAttribute {
		return tokens.None
	}
	closing := f.PrevOf(a.End+1, attributeOrCloseEnd)
	name := f.Prev(closing)
	if f.At(closing).Is(token.Attribute) || !f.At(name).Is(token.ConstantString) || !f.At(f.Prev(name)).Is(token.LeftParen) {
		return tokens.None
	}
	return name
}

// providerNameEnd gives where the name of a method that may follow that of its class ends, or None.
func providerNameEnd(s string, i int) int {
	if class := classNameEnd(s, i); class > i && strings.HasPrefix(s[class:], token.TextDoubleColon) {
		if end := docs.IdentifierEnd(s, class+len(token.TextDoubleColon)); end != tokens.None {
			return end
		}
	}
	return docs.IdentifierEnd(s, i)
}
