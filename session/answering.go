package session

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
)

const (
	// mostVersionsAnswered is how many files may change at once for their bodies to be compared by what others learn from
	// them, and mostBodiesAnswered how many bodies of each.
	mostVersionsAnswered = 8
	mostBodiesAnswered   = 8
)

// answering finds what files learn from the bodies of another one, so that those need not be analysed again which learn the
// same from its next version.
type answering struct {
	s  *Session
	in analyzer.Input
}

// newAnswering gives nothing where so many files change that all who asked are better analysed again.
func (s *Session) newAnswering(versions int) (*answering, error) {
	if versions > mostVersionsAnswered || s.config.Load == nil {
		return nil, nil
	}
	in, err := s.templates.read(token.TextNone, token.TextNone)
	return &answering{s, in}, err
}

// answered are the bodies of a file that a new version has otherwise, with what others learn from them by each of the asks that
// any file had.
type answered struct {
	*answering
	both []codex.Rewritten
	asks []learned
}

// learned is what one of the asks gives of each body, and what the last answers rest on.
type learned struct {
	ask   analyzer.Ask
	was   []analyzer.BodyAnswers
	asked *codex.Asks
	told  []analyzer.Asked
}

// before finds the answers of the version that the session still has, or gives nothing where nobody asked for them.
func (a *answering) before(place uint32, r *codex.Rewriting) *answered {
	if a == nil {
		return nil
	}
	asked := a.s.asked.answered(place)
	if len(asked) == 0 {
		return nil
	}
	both := r.Both()
	if len(both) == 0 || len(both) > mostBodiesAnswered {
		return nil
	}
	of := &answered{answering: a, both: both, asks: make([]learned, len(asked))}
	for i, ask := range asked {
		of.asks[i].ask = ask
		of.asks[i].was = of.answers(&of.asks[i], func(one codex.Rewritten) codex.Member { return one.Was }, func(analyzer.Asked) {})
	}
	return of
}

func (a *answered) answers(l *learned, version func(codex.Rewritten) codex.Member, asked func(analyzer.Asked)) []analyzer.BodyAnswers {
	l.asked = codex.NewAsks()
	a.in.Asks, a.s.answering = l.asked, asked
	defer func() { a.s.answering = nil }()
	by := a.s.pool.take()
	defer a.s.pool.put(by)
	all := make([]analyzer.BodyAnswers, len(a.both))
	for i, one := range a.both {
		all[i] = by.Answers(a.in, l.ask, one.Class, version(one))
	}
	return all
}

// alike finds the answers of the new version, and gives what who asks one of them may learn otherwise. That is not known
// where the answers rest on what is inferred from a file that the renewal has.
func (a *answered) alike(r *renewal, rewriting *codex.Rewriting) map[analyzer.Ask]codex.Changed {
	changed := map[analyzer.Ask]codex.Changed{}
	for i := range a.asks {
		l, anew := &a.asks[i], false
		is := a.answers(l, func(one codex.Rewritten) codex.Member { return one.Is }, func(asked analyzer.Asked) {
			anew = anew || asked.Ask == analyzer.AskInferred && r.infers(a.s, asked.Of) || r.infers(a.s, asked.By)
			if asked.By == token.TextNone {
				l.told = append(l.told, asked)
			}
		})
		if anew {
			continue
		}
		changed[l.ask] = a.s.codebase.ChangedBodiesBut(rewriting, func(was, now codex.Member) bool {
			at := slices.IndexFunc(a.both, func(one codex.Rewritten) bool { return one.Was == was && one.Is == now })
			return at >= 0 && l.was[at].SameTo(is[at])
		})
	}
	return changed
}

// restOn has files that are not analysed again rest on what the new answers do to what they asked.
func (a *answered) restOn(files map[analyzer.Ask][]uint32) {
	for i := range a.asks {
		l := &a.asks[i]
		for _, id := range files[l.ask] {
			f := &a.s.files[id]
			f.asks.Add(l.asked)
			for _, asked := range l.told {
				a.s.keepAsk(&a.s.asked.by[asked.Asker][asked.Ask], f.path, asked.Of)
			}
		}
	}
}

// answered gives those of analyzer.Answered that a file was asked.
func (a *askedFor) answered(of uint32) (asks []analyzer.Ask) {
	for _, question := range analyzer.Answered {
		for range a.by[analyzer.Analysis][question].asking(of) {
			asks = append(asks, question)
			break
		}
	}
	return asks
}
