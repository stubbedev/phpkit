package analyzer

import "github.com/stubbedev/phpkit/codex"

// leaveFile lets go of the tree of a file that is analysed, which the buffers
// kept for the next file would hold on to.
func (a *Analyzer) leaveFile() {
	a.tree, a.file, a.src, a.fn = nil, nil, codex.Source{}, function{}
	clear(a.shapes)
	wipe(&a.anonymous)
	wipe(&a.argBuf)
	wipe(&a.pairs)
	wipe(&a.union.calls)
	wipe(&a.exits)
	wipe(&a.overwritten)
	wipe(&a.connected)
	wipe(&a.flow.replaced)
	wipe(&a.flow.asserted)
	wipe(&a.flow.leaving)
	wipe(&a.flow.catches)
	wipe(&a.flow.finals)
	wipe(&a.flow.mixed.made)
	for _, s := range a.spare {
		wipe(&s.references)
	}
	a.chunks.wipe()
	a.declaredNames.reset()
	a.methodWriters.reset()
}

func wipe[T any](buffer *[]T) {
	clear((*buffer)[:cap(*buffer)])
	*buffer = (*buffer)[:0]
}
