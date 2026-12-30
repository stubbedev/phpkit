package csfixer

const tagInheritDocCased = "inheritDoc"

func newPhpdocTagCasing(o *options) fixer {
	tags := o.texts(optionTags, []string{tagInheritDocCased}, nil)
	names := make([]tagName, len(tags))
	for i, tag := range tags {
		names[i] = tagName{tag, tag}
	}
	return phpdocTagRename{onKind: onDoc, places: tagsAnywhere, anyCase: true, names: o.checkedTagNames(optionTags, names, true)}
}
