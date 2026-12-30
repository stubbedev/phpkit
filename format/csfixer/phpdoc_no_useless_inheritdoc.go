package csfixer

import (
	"regexp"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	patternInheritdoc = patternAnyCase + patternBlank + "*(?:@\\{*|\\{*" + patternBlank + "*@)" + patternBlank +
		"*inheritdoc" + patternBlank + "*([^}]*)\\}*" + patternBlank + "*"
	inheritdocText        = oneSpace + "${1}"
	leastTokensAfterClass = 4
)

var (
	anyInheritdoc    = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternInheritdoc) })
	classOrInterface = tokens.SetOf(token.Class, token.Interface)
)

type phpdocNoUselessInheritdoc struct{}

func (phpdocNoUselessInheritdoc) candidate(l *tokens.List) bool {
	return l.Found(token.DocComment) && l.FoundAny(classOrInterface)
}

func (phpdocNoUselessInheritdoc) fix(f *file) {
	for i := 1; i < f.Len()-leastTokensAfterClass; i++ {
		if f.At(i).In(classOrInterface) {
			i = f.removeInheritdocOf(i)
		}
	}
}

// removeInheritdocOf takes the tags out of a class that inherits nothing and gives where it ends.
func (f *file) removeInheritdocOf(class int) int {
	open := f.NextOf(class, tokens.SetOf(token.LeftBrace))
	end := f.BlockEnd(open)
	clause := f.NextOf(class, inheritanceStarts)
	inherits := clause != tokens.None && clause < open
	if !inherits {
		f.removeInheritdocAt(f.PrevNonSpace(class))
		if trait := f.NextOf(open, tokens.SetOf(tokens.UseTrait)); !f.At(class).Is(token.Interface) {
			inherits = trait != tokens.None && trait < end
		}
	}
	for i := open; i < end; i++ {
		if f.At(i).Is(token.Class) {
			i = f.removeInheritdocOf(i)
		} else if !inherits {
			f.removeInheritdocAt(i)
		}
	}
	return end
}

func (f *file) removeInheritdocAt(i int) {
	if doc := f.At(i); doc.Is(token.DocComment) && containsFold(doc.Text, tagInheritdoc) {
		f.SetText(i, anyInheritdoc().ReplaceAllString(doc.Text, inheritdocText))
	}
}
