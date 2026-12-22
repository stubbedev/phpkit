package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgRedundantFilterFlag = "%s ignores %s: %s"
	filterExtraFlags       = "some of the flags"
	filterUnsupported      = "the filter does not support it"
	filterUnreadKey        = "only the keys flags and options are read"
	filterDefaultReturned  = "a failure returns the option default"
	filterOutranked        = "another flag outranks it"

	paramFilter  = "filter"
	paramOptions = "options"
	paramValue   = "value"
)

type redundantSetting struct{ ignored, because string }

type filterConflict struct{ ignored, by string }

var filterConflicts = [...]filterConflict{
	{filterEncodeLow, filterStripLow},
	{filterEncodeHigh, filterStripHigh},
	{filterRequireScalar, filterRequireArray},
}

func (a *Analyzer) redundantFilter(c callee, matched []pairing) {
	if c.subject.name != functionFilterVar || !a.reports(codes(RedundantFilterFlag)) || !a.builtin(c) {
		return
	}
	filter := argumentFor(matched, paramFilter)
	options := slices.IndexFunc(matched, func(m pairing) bool { return m.param.name == paramOptions })
	if options < 0 || filter.IsNil() || filter.Kind() != types.KindIntLit {
		return
	}
	f := filtering{call: Call{from: a, Arena: a.arena}, filter: filter.IntValue()}
	if value := argumentFor(matched, paramValue); !value.IsNil() {
		f.call.Args = []types.Type{value}
	}
	if s, ok := f.redundant(matched[options].arg.typ); ok {
		a.breach(RedundantFilterFlag, matched[options].arg.span, msgRedundantFilterFlag, c.subject, s.ignored, s.because)
	}
}

func (f filtering) redundant(options types.Type) (redundantSetting, bool) {
	known, ok := f.known()
	if !ok {
		return redundantSetting{}, false
	}
	flags, hasDefault := options, false
	if options.Kind() == types.KindShape {
		flags = types.Type{}
		for item := range options.Elems() {
			switch key := item.Key(); key.Literal() {
			case filterFlagsKey:
				flags = item.Value()
			case paramOptions:
				if name, ok := f.unsupportedOption(known, item.Value()); ok {
					return redundantSetting{name, filterUnsupported}, true
				}
				_, hasDefault = shapeItem(item.Value(), f.call.Arena.StringLit(token.TextDefault))
			default:
				return redundantSetting{key.Literal(), filterUnreadKey}, true
			}
		}
	}
	if flags.Kind() != types.KindIntLit {
		return redundantSetting{}, false
	}
	f.flags = flags.IntValue()
	return f.redundantFlag(known, hasDefault)
}

func (f filtering) redundantFlag(known filterResult, hasDefault bool) (redundantSetting, bool) {
	if f.flags&^f.bits(filterCommonFlags)&^f.bits(known.flags)&^f.validationFlags() != 0 {
		return redundantSetting{filterExtraFlags, filterUnsupported}, true
	}
	if hasDefault && f.has(filterNullOnFailure) && f.readsScalar() {
		return redundantSetting{filterNullOnFailure, filterDefaultReturned}, true
	}
	for _, c := range filterConflicts {
		if f.has(c.ignored) && f.has(c.by) {
			return redundantSetting{c.ignored, filterOutranked}, true
		}
	}
	return redundantSetting{}, false
}

func (f filtering) readsScalar() bool {
	return len(f.call.Args) > 0 && !f.has(filterRequireArray) && !f.has(filterForceArray) &&
		f.call.from.allOf(f.call.Args[0], func(t types.Type) bool { return isString(t) || isNumber(t) || isBoolean(t) || isNull(t) })
}

func (f filtering) validationFlags() int64 {
	if !f.validates() {
		return 0
	}
	return f.bits([]string{filterNullOnFailure})
}

func (f filtering) bits(flags []string) int64 {
	bits := int64(0)
	for _, name := range flags {
		if v, ok := f.call.from.intConstant(name); ok {
			bits |= v
		}
	}
	return bits
}

func (f filtering) unsupportedOption(known filterResult, options types.Type) (string, bool) {
	if options.Kind() != types.KindShape {
		return token.TextNone, false
	}
	for item := range options.Elems() {
		name := item.Key().Literal()
		if !slices.Contains(known.options, name) && (!f.validates() || name != token.TextDefault) {
			return name, true
		}
	}
	return token.TextNone, false
}
