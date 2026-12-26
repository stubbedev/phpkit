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
