package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var (
	docsErrType  = docs.ErrType
	docsErrLines = docs.ErrTypeLines
)

var byName = func() map[string]definition {
	all := map[string]definition{}
	for _, group := range [][]definition{basicRules, callsRules, classRules, classlikeRules, controlRules, docblockRules, functionRules, importRules, languageRules, operatorRules, phpdocRules, phpUnitRules, spaceRules, textsRules} {
		for _, d := range group {
			all[d.name] = d
		}
	}
	return all
}()

// plain is a rule without options.
func plain(f fixer) func(*options) fixer {
	return func(*options) fixer { return f }
}

// always, onKind, onAny and onAll are what the rules embed that go by the kinds of a file.
type always struct{}

func (always) candidate(*tokens.List) bool { return true }

type onKind token.Kind

func (k onKind) candidate(l *tokens.List) bool { return l.Found(token.Kind(k)) }

type onAny tokens.Set

func (s onAny) candidate(l *tokens.List) bool { return l.FoundAny(tokens.Set(s)) }

type onAll []token.Kind

func (k onAll) candidate(l *tokens.List) bool { return l.FoundAll(k...) }
