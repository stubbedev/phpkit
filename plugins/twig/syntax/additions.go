package syntax

import "slices"

// Additions are what the extensions of an application add to the syntax of Twig.
type Additions struct {
	Operators Operators
	Tags      []Tag
	// Blocks are the functions that give a block, as that of Twig does.
	Blocks []string
	// Components gives the views that may be the template of a component, and is none for an application
	// without components.
	Components func(name string) []string
}

// Block is the function of Twig that gives a block.
const Block = "block"

func (a Additions) givesBlock(function string) bool {
	return function == Block || slices.Contains(a.Blocks, function)
}

// Tag is one of an application that does what one of Twig does. End is the name of what closes it.
type Tag struct {
	Name, End string
	Like      TagOfTwig
}

// TagOfTwig is one of Twig that gives or takes over blocks and macros.
type TagOfTwig uint8

const (
	LikeExtends TagOfTwig = iota
	LikeUse
	LikeImport
	LikeFrom
	LikeEmbed
	LikeMacro
	LikeBlock
	numTagsOfTwig
)

var tagsOfTwig = [numTagsOfTwig]struct{ name, end string }{
	LikeExtends: {name: tagExtends}, LikeUse: {name: tagUse}, LikeImport: {name: tagImport}, LikeFrom: {name: tagFrom},
	LikeEmbed: {tagEmbed, tagEndEmbed}, LikeMacro: {tagMacro, tagEndMacro}, LikeBlock: {tagBlock, tagEndBlock},
}

// of gives the tag of Twig that one is like, or the name itself.
func (a Additions) of(name string) string {
	for _, one := range a.Tags {
		switch name {
		case one.Name:
			return tagsOfTwig[one.Like].name
		case one.End:
			return tagsOfTwig[one.Like].end
		}
	}
	return name
}
