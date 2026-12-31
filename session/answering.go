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

// answered are the bodies of a file that a new version has otherwise, with what others learn from them.
type answered struct {
	*answering
	both []codex.Rewritten
	was  []analyzer.BodyAnswers
	// asked are what the last answers rest on.
	asked *codex.Asks
	told  []analyzer.Asked
}

// before finds the answers of the version that the session still has, or gives nothing where nobody asked for them.
func (a *answering) before(place uint32, r *codex.Rewriting) *answered {
	if a == nil || !a.s.asked.answers(place) {
		return nil
	}
	both := r.Both()
	if len(both) == 0 || len(both) > mostBodiesAnswered {
		return nil
	}
	of := &answered{answering: a, both: both}
	of.was = of.answers(func(one codex.Rewritten) codex.Member { return one.Was }, func(analyzer.Asked) {})
	return of
}

func (a *answered) answers(version func(codex.Rewritten) codex.Member, asked func(analyzer.Asked)) []analyzer.BodyAnswers {
	a.asked = codex.NewAsks()
	a.in.Asks, a.s.answering = a.asked, asked
	defer func() { a.s.answering = nil }()
	by := a.s.pool.take()
	defer a.s.pool.put(by)
	all := make([]analyzer.BodyAnswers, len(a.both))
	for i, one := range a.both {
		all[i] = by.Answers(a.in, one.Class, version(one))
	}
	return all
}

// alike finds the answers of the new version, and gives what who asks one of them may learn otherwise. That is not known
// where the answers rest on what is inferred from a file that the renewal has.
func (a *answered) alike(r *renewal, rewriting *codex.Rewriting) map[analyzer.Ask]codex.Changed {
	anew := false
	is := a.answers(func(one codex.Rewritten) codex.Member { return one.Is }, func(asked analyzer.Asked) {
		anew = anew || asked.Ask == analyzer.AskInferred && r.infers(a.s, asked.Of) || r.infers(a.s, asked.By)
		if asked.By == token.TextNone {
			a.told = append(a.told, asked)
		}
	})
	if anew {
		return nil
	}
	changed := map[analyzer.Ask]codex.Changed{}
	for _, ask := range analyzer.Answered {
		changed[ask] = a.s.codebase.ChangedBodiesBut(rewriting, func(was, now codex.Member) bool {
			at := slices.IndexFunc(a.both, func(one codex.Rewritten) bool { return one.Was == was && one.Is == now })
			return at >= 0 && a.was[at].SameTo(ask, is[at])
		})
	}
	return changed
}

// restOn has files that are not analysed again rest on what the new answers do.
func (a *answered) restOn(files []uint32) {
	for _, id := range files {
		f := &a.s.files[id]
		f.asks.Add(a.asked)
		for _, asked := range a.told {
			a.s.keepAsk(&a.s.asked.by[asked.Asker][asked.Ask], f.path, asked.Of)
		}
	}
}

// answers tells whether a file asked another one what analyzer.BodyAnswers has.
func (a *askedFor) answers(of uint32) bool {
	for _, question := range analyzer.Answered {
		if asked := &a.by[analyzer.Analysis][question]; asked.next(ask{of: of, by: of}) != of {
			return true
		}
	}
	return false
}
