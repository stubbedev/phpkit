package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	docTagStart = docLineStart + oneSpace + phpdoc.TextTagMark

	phpUnitCovers             = "covers"
	phpUnitCoversDefaultClass = "coversDefaultClass"
	phpUnitCoversNothing      = "coversNothing"

	phpUnitCoversClassAttribute    = "CoversClass"
	phpUnitCoversMethodAttribute   = "CoversMethod"
	phpUnitCoversFunctionAttribute = "CoversFunction"
	phpUnitCoversTraitAttribute    = "CoversTrait"
	phpUnitCoversNothingAttribute  = "CoversNothing"
	phpUnitSmallAttribute          = "Small"
	phpUnitMediumAttribute         = "Medium"
	phpUnitLargeAttribute          = "Large"
)

// phpUnitClassTag is a tag that a class gets when it has none of the tags and attributes that say as much.
type phpUnitClassTag struct {
	name             string
	tags, attributes []string
}

func (t phpUnitClassTag) add(f *file, class int) {
	if !f.hasAttribute(f.classAttributes(class), t.attributes...) {
		f.annotate(class, t.name, t.tags...)
	}
}

// classAttributes gives the place of the last group of attributes of a class, or None.
func (f *file) classAttributes(class int) int {
	i := f.Prev(class)
	for f.At(i).Is(token.Final) || f.At(i).Is(token.Readonly) {
		i = f.Prev(i)
	}
	if !f.At(i).Is(tokens.AttributeClose) {
		return tokens.None
	}
	return f.BlockStart(i)
}

// testCaseClass gives the place of the keyword of the class whose body starts at a place.
func (f *file) testCaseClass(open int) int {
	return f.PrevOf(open, tokens.SetOf(token.Class))
}

type phpUnitInternalClass struct {
	onAll
	types []string
}

func newPhpUnitInternalClass(o *options) fixer {
	return phpUnitInternalClass{
		onAll: phpUnitCandidate,
		types: o.texts(optionTypes, []string{valueNormal, valueFinal}, []string{valueNormal, valueFinal, valueAbstract}),
	}
}

var phpUnitInternalTag = phpUnitClassTag{name: tagInternal, tags: []string{tagInternal}}

func (r phpUnitInternalClass) fix(f *file) {
	f.eachTestCase(func(open, _ int) {
		class := f.testCaseClass(open)
		if f.At(f.Prev(class)).Is(token.New) || !slices.Contains(r.types, f.classType(class)) {
			return
		}
		phpUnitInternalTag.add(f, class)
	})
}

func (f *file) classType(class int) string {
	switch m := f.ClassModifiers(class); {
	case m.Final != tokens.None:
		return valueFinal
	case m.Abstract != tokens.None:
		return valueAbstract
	default:
		return valueNormal
	}
}

type phpUnitSizeClass struct {
	onAll
	phpUnitClassTag
}

func newPhpUnitSizeClass(o *options) fixer {
	sizes := []string{valueSmall, valueMedium, valueLarge}
	return phpUnitSizeClass{phpUnitCandidate, phpUnitClassTag{
		name: o.choice(optionGroup, valueSmall, sizes...),
		tags: sizes,
		attributes: []string{
			phpUnitAttributeSpace + phpUnitSmallAttribute, phpUnitAttributeSpace + phpUnitMediumAttribute,
			phpUnitAttributeSpace + phpUnitLargeAttribute,
		},
	}}
}

func (r phpUnitSizeClass) fix(f *file) {
	f.eachTestCase(func(open, _ int) {
		if class := f.testCaseClass(open); !f.At(f.Prev(class)).Is(token.Abstract) {
			r.add(f, class)
		}
	})
}

type phpUnitTestClassRequiresCovers struct{ onAll }

var phpUnitCoversTag = phpUnitClassTag{
	name: phpUnitCoversNothing,
	tags: []string{phpUnitCovers, phpUnitCoversDefaultClass, phpUnitCoversNothing},
	attributes: []string{
		phpUnitAttributeSpace + phpUnitCoversClassAttribute, phpUnitAttributeSpace + phpUnitCoversNothingAttribute,
		phpUnitAttributeSpace + phpUnitCoversMethodAttribute, phpUnitAttributeSpace + phpUnitCoversFunctionAttribute,
		phpUnitAttributeSpace + phpUnitCoversTraitAttribute,
	},
}

func (phpUnitTestClassRequiresCovers) fix(f *file) {
	f.eachTestCase(func(open, _ int) {
		class := f.testCaseClass(open)
		if !f.IsAnonymousClass(class) && f.ClassModifiers(class).Abstract == tokens.None {
			phpUnitCoversTag.add(f, class)
		}
	})
}
