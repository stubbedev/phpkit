package analyzer

import "github.com/stubbedev/phpkit/codex"

// asks tells Config.Asked which file asks for the bodies of which other one. The
// last two are kept to not tell the same again and again.
type asks struct {
	tell   func(by, of string)
	by, of *codex.File
}

func (a *Analyzer) ask(of *codex.File) {
	if a.asks.tell == nil || a.asks.by == a.file && a.asks.of == of {
		return
	}
	a.asks.by, a.asks.of = a.file, of
	a.asks.tell(a.file.Path(), of.Path())
}

// beginAsks lets go of what was found for the file before, for this one to ask for
// the bodies it rests on.
func (a *Analyzer) beginAsks() {
	if a.asks.tell == nil {
		return
	}
	a.asks.by, a.asks.of = nil, nil
	clear(a.leaked)
	clear(a.paramWrites)
}
