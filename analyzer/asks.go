package analyzer

import "github.com/stubbedev/phpkit/codex"

// Ask is what one file is asked for another one.
type Ask uint8

const (
	// The first asks are those of AskPart. AskBodies asks for any of the bodies themselves, and AskBody for that of a member or function that the codebase was
	// asked for.
	AskBodies = Ask(codex.BodyParts) + iota
	AskBody
	// AskDemands, AskDeepDemands, AskStatics and AskFollowed ask for what BodyAnswers has of the body of a member or function,
	// which a body that does something else may still answer alike. Deep demands are those that are asked for while so many
	// other bodies are walked that some of what the body calls is left out.
	AskDemands
	AskDeepDemands
	AskStatics
	AskFollowed
	// AskClassCalls, AskPropertyReads and AskResultUse ask for the parts of what a body has as methodNaming, which tell only of
	// the body itself.
	AskClassCalls
	AskPropertyReads
	AskResultUse
	// AskSeenWrites, AskOwnWrites, AskDeclaredWrites and AskOnlyReads ask for what a method and those that it calls do to its
	// object, of which BodyAnswers tells too. What the bodies do is all that such an answer rests on.
	AskSeenWrites
	AskOwnWrites
	AskDeclaredWrites
	AskOnlyReads
	// AskSetters asks for the properties that hold an argument of the method after it, and for those that it may write.
	AskSetters
	// AskInferred asks for what is inferred from the bodies.
	AskInferred
)

// AskPart is what asks for a part of what the bodies do.
func AskPart(part codex.BodyPart) Ask { return Ask(part) }

// RestsOnWork tells whether the answer is another one only where codex.BodyEffects of a body is.
func (a Ask) RestsOnWork() bool { return a >= AskSeenWrites && a <= AskSetters }

// names tells whether the answer is a part of methodNaming.
func (a Ask) names() bool { return a >= AskClassCalls && a <= AskResultUse }

// answerReader reads what bodies do for the answer to an ask, where an analysis asks that. What is inferred rests on all that
// the bodies do.
type answerReader struct {
	a   *Analyzer
	ask Ask
}

func (r *answerReader) ReadsBodies(of *codex.File, part codex.BodyPart) {
	if part == codex.BodyEffects && r.a.asks.asker == Analysis {
		r.a.ask(of, r.ask)
		return
	}
	r.a.ReadsBodies(of, part)
}

func newAnswerReaders(a *Analyzer) (readers [AskInferred]answerReader) {
	for ask := range readers {
		readers[ask] = answerReader{a, Ask(ask)}
	}
	return readers
}

// Asker is what of a file rests on what it asks for.
type Asker uint8

const (
	// Analysis is what is found in the file, whichever bodies that follows.
	Analysis Asker = iota
	// Inference is what is inferred from the bodies of the file, for whoever asks for that.
	Inference
)

// FileAsks are where to keep what the code of a file asks the codebase for, if anywhere, apart for each Asker.
type FileAsks [Inference + 1]*codex.Asks

// NewFileAsks gives asks for a file that did not ask for anything.
func NewFileAsks() (asks FileAsks) {
	for asker := range asks {
		asks[asker] = codex.NewAsks()
	}
	return asks
}

// Settle is codex.Asks.Settle for what each asked.
func (f *FileAsks) Settle() {
	for _, asks := range f {
		asks.Settle()
	}
}

// Asked tells that a part of the file By rests on what another file is asked for.
type Asked struct {
	By, Of string
	Asker  Asker
	Ask    Ask
}

type fileAsk struct {
	by, of *codex.File
	asker  Asker
	ask    Ask
}

// asks tells Config.Asked what each file asks another one for, once for each file that
// is analysed. Own are where to keep what that file asks the codebase for, and by is what
// asks, also while it reads the bodies of others.
type asks struct {
	own   FileAsks
	tell  func(Asked)
	told  map[fileAsk]struct{}
	by    *codex.File
	asker Asker
	// resting collects what the result rests on that the analyzer makes, if it makes one.
	resting *resting
}

func (a *Analyzer) ask(of *codex.File, ask Ask) {
	a.cb.TellFile(of)
	if a.asks.tell == nil || of == a.asks.by {
		return
	}
	asked := fileAsk{by: a.asks.by, of: of, asker: a.asks.asker, ask: ask}
	if _, told := a.asks.told[asked]; told {
		return
	}
	a.asks.told[asked] = struct{}{}
	a.asks.tell(Asked{By: a.asks.by.Path(), Of: of.Path(), Asker: a.asks.asker, Ask: ask})
}

// infersFrom has what the analyzer asks for from now on be what an inference from the bodies of
// a file rests on, and the results that it reads what the result does, until the function that it gives is called.
func (a *Analyzer) infersFrom(of *codex.File, result *resting) func() {
	by, asker, outer := a.asks.by, a.asks.asker, a.asks.resting
	a.asks.by, a.asks.asker, a.asks.resting = of, Inference, result
	return func() { a.asks.by, a.asks.asker, a.asks.resting = by, asker, outer }
}

// infers tells whether what the analyzer reads is for an inference that others share.
func (a *Analyzer) infers() bool { return a.inferred.reading != nil || a.following != nil }

// ReadsBodies and ReadsMembers make the analyzer a codex.Reader.
func (a *Analyzer) ReadsBodies(of *codex.File, part codex.BodyPart) { a.ask(of, AskPart(part)) }

func (a *Analyzer) ReadsMembers(of codex.ClassLike, members int) {
	a.siblingsRead += members
	a.cb.ReadsMembers(of, members)
}

// noteIn has what the analyzer asks the codebase for from now on kept in the asks, which are
// those of the file whose code it reads.
func (a *Analyzer) noteIn(asks *codex.Asks) {
	if a.asks.tell != nil {
		a.cb.Keep(asks)
	}
}

// consult has an analyzer that infers for another one share its view of the codebase, as what
// each reads of that notes for whom the view is asked.
func (a *Analyzer) consult(cb *codex.Codebase) {
	if a.cb == cb {
		return
	}
	a.cb, a.cases.cb = cb, cb
	a.extending.NoteAs(cb)
	a.check.Consult(cb)
	a.arena.Consult(cb)
	a.recording.staged.Consult(cb)
}

// notingIn is noteIn until the function that it gives is called.
func (a *Analyzer) notingIn(asks *codex.Asks) func() {
	outer := a.cb.Kept()
	a.noteIn(asks)
	return func() { a.noteIn(outer) }
}
