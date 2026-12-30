package csfixer

type linebreakAfterOpeningTag struct{ onlyPHP }

func (linebreakAfterOpeningTag) fix(f *file) {
	if f.hasLines() {
		f.breakAfterOpenTag(f.openTag())
	}
}
