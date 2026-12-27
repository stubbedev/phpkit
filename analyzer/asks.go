package analyzer

import "github.com/stubbedev/phpkit/codex"

// Ask is what code of a file asks another file for.
type Ask uint8

const (
	// AskWhatBodiesDo asks for what codex.Member.Body gives.
	AskWhatBodiesDo Ask = iota
	// AskBodies asks for the bodies themselves, or for what is inferred from them.
	AskBodies
)

type fileAsk struct {
	by, of *codex.File
	ask    Ask
}

// asks tells Config.Asked what each file asks another one for, once for each file that
// is analysed.
type asks struct {
	tell func(by, of string, ask Ask)
	told map[fileAsk]struct{}
}

func (a *Analyzer) ask(of *codex.File, ask Ask) {
	if a.asks.tell == nil || of == a.file {
		return
	}
	asked := fileAsk{by: a.file, of: of, ask: ask}
	if _, told := a.asks.told[asked]; told {
		return
	}
	a.asks.told[asked] = struct{}{}
	a.asks.tell(a.file.Path(), of.Path(), ask)
}

// ReadsBodies makes the analyzer a codex.BodyReader.
func (a *Analyzer) ReadsBodies(of *codex.File) { a.ask(of, AskWhatBodiesDo) }
