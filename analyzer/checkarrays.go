package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

const msgDuplicateKey = "the array has more than one item with key %s"

func (a *Analyzer) duplicateKeys(entries []types.Type, spans []ast.Span) {
	if len(spans) < 2 || !a.reportable(DuplicateArrayKey, spans[0]) {
		return
	}
	if a.keysSeen == nil {
		a.keysSeen = map[types.Type]ast.Span{}
	}
	clear(a.keysSeen)
	for i, at := range spans {
		key := entries[i*arrayEntry+entryKey]
		if at == (ast.Span{}) || !a.allOf(key, literalKey) {
			continue
		}
		repeated := a.allOf(key, func(atom types.Type) bool { _, seen := a.keysSeen[atom]; return seen })
		if repeated {
			for atom := range key.Atoms() {
				a.breach(DuplicateArrayKey, a.keysSeen[atom], msgDuplicateKey, atom.Describe())
			}
		} else if key.NumAtoms() == 1 {
			a.keysSeen[key] = at
		}
	}
}
