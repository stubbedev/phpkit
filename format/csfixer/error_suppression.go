package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionTriggerError   = "trigger_error"
	constantUserDeprecated = "E_USER_DEPRECATED"
)

type errorSuppression struct {
	onKind
	mute, noise bool
	silent      []string
}

func newErrorSuppression(o *options) fixer {
	silent := slices.Clone(o.texts(optionNoiseRemainingUsagesExclude, nil, nil))
	for i, function := range silent {
		silent[i] = token.ToLowerASCII(function)
	}
	return errorSuppression{
		onKind: onKind(token.Identifier),
		mute:   o.flag(optionMuteDeprecationError, true),
		noise:  o.flag(optionNoiseRemainingUsages, false),
		silent: silent,
	}
}

func (r errorSuppression) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if r.noise && f.At(i).Is(token.At) {
			f.Clear(i)
			continue
		}
		if !f.IsGlobalCall(i) {
			continue
		}
		name, start := i, i
		i = f.Prev(i)
		if f.At(i).Is(token.NamespaceSeparator) {
			i, start = f.Prev(i), i
		}
		silenced := f.At(i).Is(token.At)
		switch {
		case f.isDeprecationNotice(name):
			if r.mute && !silenced {
				f.Insert(start, tokens.Of(token.At))
			}
		case silenced && r.noise && !slices.Contains(r.silent, f.At(name).Text):
			f.Clear(i)
		}
	}
}

func (f *file) isDeprecationNotice(name int) bool {
	if !f.At(name).IsWord(token.Identifier, functionTriggerError) {
		return false
	}
	last := f.Prev(f.BlockEnd(f.Next(name)))
	if f.At(last).Is(token.Comma) {
		last = f.Prev(last)
	}
	return f.At(last) == tokens.Name(constantUserDeprecated)
}
