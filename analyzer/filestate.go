package analyzer

import "github.com/stubbedev/phpkit/codex"

// leaveFile lets go of the tree of a file that is analysed, which the buffers
// kept for the next file would hold on to.
func (a *Analyzer) leaveFile() {
	a.tree, a.file, a.language, a.src, a.fn = nil, nil, nil, codex.Source{}, function{}
	clear(a.shapes)
	clear(a.bodiless)
	clear(a.loaded)
	wipe(&a.anonymous)
	wipe(&a.argBuf)
	wipe(&a.pairs)
	wipe(&a.union.calls)
	wipe(&a.exits)
	wipe(&a.overwritten)
	wipe(&a.connected)
	wipe(&a.operandRuns)
	wipe(&a.flow.replaced)
	wipe(&a.flow.asserted)
	wipe(&a.flow.leaving)
	wipe(&a.flow.catches)
	wipe(&a.flow.clauses)
	wipe(&a.flow.finals)
	wipe(&a.flow.leftThrown)
	wipe(&a.flow.mixed.made)
	a.references.wipe()
	a.lossBuffers.wipe()
	a.chunks.wipe()
	a.declaredNames.reset()
	a.propertyNames.reset()
	a.useNames.reset()
	a.leading.reset()
	a.calledNames.reset()
	a.methodUses.reset()
	a.staticUses.reset()
	a.bodyUses.reset()
	a.surroundings = a.anew()
	clear(a.handedDown)
	clear(a.losses)
}

func wipe[T any](buffer *[]T) {
	clear((*buffer)[:cap(*buffer)])
	*buffer = (*buffer)[:0]
}
