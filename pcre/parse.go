package pcre

import (
	"errors"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/token"
)

type nodeKind uint8

const (
	kindConcat nodeKind = iota
	kindAlternation
	kindToken
	kindClass
	kindNegatedClass
	kindRange
	kindQuantified
	kindCapturing
	kindNamed
	kindNonCapturing
	kindReset
	kindAssertion
	kindNegatedAssertion
	kindCondition
	kindOptions
)

type tokenKind uint8

const (
	tokenLiteral tokenKind = iota
	tokenCharacter
	tokenCharType
	tokenPosix
	tokenAnchor
	tokenMatchReset
	tokenBackreference
)

const unbounded = -1

type node struct {
	kind     nodeKind
	token    tokenKind
	value    string
	escaped  bool
	min, max int
	children []int

	lookbehind bool
}

const (
	escapeDigit       = 'd'
	escapeBackref     = 'g'
	escapeNamedRef    = 'k'
	escapeQuote       = 'Q'
	escapeQuoteEnd    = 'E'
	escapeMatchReset  = 'K'
	escapeHex         = 'x'
	escapeOctal       = 'o'
	escapeControl     = 'c'
	escapeProperty    = 'p'
	escapeNotProperty = 'P'
	modifierExtended  = 'x'
	modifierCaseless  = 'i'
	modifierNamedOnly = 'n'
	modifierDupNames  = 'J'
	groupNamedPython  = 'P'
	groupBranchReset  = '|'
	groupAtomic       = '>'
	groupLookahead    = '='
	groupNegLookahead = '!'
	groupComment      = '#'
	verbMark          = "MARK:"
	verbShortMark     = ":"
	charTypes         = "dDwWsShHvVRNXC"
	anchorEscapes     = "bBAzZG"
	characterEscapes  = "aefnrt"
	optionLetters     = "imnsxUXJ-^"
	digitText         = "0"
	escapeCluster     = 'X'
	escapeNewline     = 'R'
	posixKinds        = ":.="
	quantifiers       = "*+?"
	LeadingSpace      = token.TextBlanks + "\n\v\f\r"
	knownModifiers    = "imsxADSUuXJnr \n\r"
)

const (
	msgDelimiter   = "the pattern has no delimiters"
	msgModifier    = "the pattern has an unknown modifier"
	msgUnsupported = "the pattern uses a construct whose captures are not modelled"
	msgSyntax      = "the pattern is not valid"
)

var (
	ErrDelimiter   = errors.New(msgDelimiter)
	ErrModifier    = errors.New(msgModifier)
	ErrUnsupported = errors.New(msgUnsupported)
	ErrSyntax      = errors.New(msgSyntax)
)

type parser struct {
	src      string
	at       int
	extended bool
	nodes    []node
}

var parsers = sync.Pool{New: func() any { return &parser{} }}

func newParser(body, modifiers string) *parser {
	p := parsers.Get().(*parser)
	p.src, p.extended = body, strings.IndexByte(modifiers, modifierExtended) >= 0
	return p
}

func (p *parser) release() {
	clear(p.nodes)
	*p = parser{nodes: p.nodes[:0]}
	parsers.Put(p)
}

func (p *parser) pattern() (int, error) {
	root, err := p.alternation()
	if err == nil && !p.done() {
		err = ErrSyntax
	}
	return root, err
}

func (p *parser) add(n node) int {
	p.nodes = append(p.nodes, n)
	return len(p.nodes) - 1
}

func (p *parser) done() bool { return p.at >= len(p.src) }

func (p *parser) peek() byte { return p.src[p.at] }

func (p *parser) skipIgnored() {
	if !p.extended {
		return
	}
	for !p.done() {
		switch p.peek() {
		case token.CharSpace, token.CharTab, token.CharNewline, token.CharCarriageReturn, token.CharFormFeed, token.CharVerticalTab:
			p.at++
		case token.CharHash:
			end := strings.IndexByte(p.src[p.at:], token.CharNewline)
			if end < 0 {
				p.at = len(p.src)
				return
			}
			p.at += end + 1
		default:
			return
		}
	}
}

func (p *parser) alternation() (int, error) {
	var branches []int
	for {
		branch, err := p.concat()
		if err != nil {
			return 0, err
		}
		branches = append(branches, branch)
		p.skipIgnored()
		if p.done() || p.peek() != token.CharVerticalBar {
			break
		}
		p.at++
	}
	if len(branches) == 1 {
		return branches[0], nil
	}
	return p.add(node{kind: kindAlternation, children: branches}), nil
}

func (p *parser) concat() (int, error) {
	var items []int
	for {
		p.skipIgnored()
		if p.done() || p.peek() == token.CharVerticalBar || p.peek() == token.CharRightParen {
			break
		}
		atoms, err := p.atom()
		if err != nil {
			return 0, err
		}
		if len(atoms) == 0 {
			if p.quantified() {
				return 0, ErrUnsupported
			}
			continue
		}
		last, err := p.quantifier(atoms[len(atoms)-1])
		if err != nil {
			return 0, err
		}
		atoms[len(atoms)-1] = last
		items = append(items, atoms...)
	}
	switch len(items) {
	case 0:
		return p.add(node{kind: kindToken, token: tokenLiteral}), nil
	case 1:
		return items[0], nil
	}
	return p.add(node{kind: kindConcat, children: items}), nil
}

func (p *parser) quantified() bool {
	p.skipIgnored()
	return !p.done() && (strings.IndexByte(quantifiers, p.peek()) >= 0 || p.peek() == token.CharLeftBrace)
}

func (p *parser) quantifier(atom int) (int, error) {
	if !p.quantified() {
		return atom, nil
	}
	low, high := 0, unbounded
	switch p.peek() {
	case token.CharQuestion:
		high = 1
		p.at++
	case token.CharAsterisk:
		p.at++
	case token.CharPlus:
		low = 1
		p.at++
	case token.CharLeftBrace:
		n, m, size, ok := braces(p.src[p.at:])
		if !ok {
			return atom, nil
		}
		if n > maxRepeat || m > maxRepeat || m != unbounded && m < n {
			return 0, ErrSyntax
		}
		low, high = n, m
		p.at += size
	}
	p.skipIgnored()
	if !p.done() && (p.peek() == token.CharQuestion || p.peek() == token.CharPlus) {
		p.at++
	}
	return p.add(node{kind: kindQuantified, min: low, max: high, children: []int{atom}}), nil
}

func braces(s string) (low, high, size int, ok bool) {
	end := strings.IndexByte(s, token.CharRightBrace)
	if end < 0 {
		return 0, 0, 0, false
	}
	inner := s[1:end]
	first, second, ranged := strings.Cut(inner, string(rune(token.CharComma)))
	low, okLow := number(first)
	if !okLow {
		return 0, 0, 0, false
	}
	high = low
	if ranged {
		high = unbounded
		if second != token.TextNone {
			m, okHigh := number(second)
			if !okHigh {
				return 0, 0, 0, false
			}
			high = m
		}
	}
	return low, high, end + 1, true
}

func number(s string) (int, bool) {
	if s == token.TextNone {
		return 0, false
	}
	n := 0
	for i := range len(s) {
		if !token.IsDigit(s[i]) {
			return 0, false
		}
		n = min(n*10+int(s[i]-token.CharDigitZero), maxRepeat+1)
	}
	return n, true
}

func (p *parser) atom() ([]int, error) {
	switch c := p.peek(); c {
	case token.CharLeftParen:
		n, err := p.group()
		if err != nil || n < 0 {
			return nil, err
		}
		return []int{n}, nil
	case token.CharLeftBracket:
		n, err := p.class()
		if err != nil {
			return nil, err
		}
		return []int{n}, nil
	case token.CharBackslash:
		return p.escape(false)
	case token.CharAsterisk, token.CharPlus, token.CharQuestion:
		return nil, ErrSyntax
	case token.CharCaret, token.CharDollar:
		p.at++
		return []int{p.add(node{kind: kindToken, token: tokenAnchor})}, nil
	case token.CharDot:
		p.at++
		return []int{p.add(node{kind: kindToken, token: tokenLiteral, value: string(rune(c))})}, nil
	}
	return []int{p.literal()}, nil
}

func (p *parser) literal() int {
	r, size := utf8.DecodeRuneInString(p.src[p.at:])
	if r == utf8.RuneError {
		size = 1
	}
	text := p.src[p.at : p.at+size]
	p.at += size
	return p.add(node{kind: kindToken, token: tokenLiteral, value: text})
}

func (p *parser) escape(inClass bool) ([]int, error) {
	start := p.at
	p.at++
	if p.done() {
		return nil, ErrUnsupported
	}
	c := p.peek()
	p.at++
	raw := func() []int {
		return []int{p.add(node{kind: kindToken, token: tokenCharacter, value: p.src[start:p.at]})}
	}
	switch {
	case c == escapeQuote && inClass:
		return nil, ErrUnsupported
	case c == escapeQuote:
		end := strings.Index(p.src[p.at:], string([]byte{token.CharBackslash, escapeQuoteEnd}))
		quoted := p.src[p.at:]
		if end >= 0 {
			quoted = p.src[p.at : p.at+end]
			p.at += end + 2
		} else {
			p.at = len(p.src)
		}
		var out []int
		for _, r := range quoted {
			out = append(out, p.add(node{kind: kindToken, token: tokenLiteral, value: string(r), escaped: true}))
		}
		return out, nil
	case strings.IndexByte(charTypes, c) >= 0:
		return []int{p.add(node{kind: kindToken, token: tokenCharType, value: p.src[start:p.at]})}, nil
	case c == escapeProperty || c == escapeNotProperty:
		if !p.done() && p.peek() == token.CharLeftBrace {
			end := strings.IndexByte(p.src[p.at:], token.CharRightBrace)
			if end < 0 {
				return nil, ErrUnsupported
			}
			p.at += end + 1
		} else if !p.done() {
			p.at++
		}
		return []int{p.add(node{kind: kindToken, token: tokenCharType, value: p.src[start:p.at]})}, nil
	case !inClass && strings.IndexByte(anchorEscapes, c) >= 0:
		return []int{p.add(node{kind: kindToken, token: tokenAnchor})}, nil
	case !inClass && c == escapeMatchReset:
		return []int{p.add(node{kind: kindToken, token: tokenMatchReset})}, nil
	case !inClass && c >= token.CharDigitOne && c <= token.CharDigitNine:
		for !p.done() && token.IsDigit(p.peek()) {
			p.at++
		}
		return []int{p.add(node{kind: kindToken, token: tokenBackreference, value: p.src[start+1 : p.at]})}, nil
	case !inClass && (c == escapeBackref || c == escapeNamedRef):
		if p.done() {
			return nil, ErrUnsupported
		}
		switch open := p.peek(); {
		case c == escapeBackref && (open == token.CharLessThan || open == token.CharSingleQuote):
			return nil, ErrUnsupported
		case open == token.CharLeftBrace || open == token.CharLessThan || open == token.CharSingleQuote:
			end := strings.IndexByte(p.src[p.at+1:], closing(open))
			if end < 0 {
				return nil, ErrUnsupported
			}
			p.at += end + 2
		default:
			if open == token.CharMinus {
				p.at++
			}
			for !p.done() && token.IsDigit(p.peek()) {
				p.at++
			}
		}
		return []int{p.add(node{kind: kindToken, token: tokenBackreference})}, nil
	case c == escapeHex || c == escapeOctal:
		if !p.done() && p.peek() == token.CharLeftBrace {
			end := strings.IndexByte(p.src[p.at:], token.CharRightBrace)
			if end < 0 {
				return nil, ErrUnsupported
			}
			p.at += end + 1
		} else if c == escapeHex {
			for i := 0; i < 2 && !p.done() && isHex(p.peek()); i++ {
				p.at++
			}
		}
		return raw(), nil
	case c == escapeControl:
		if !p.done() {
			p.at++
		}
		return raw(), nil
	case c == token.CharDigitZero:
		for i := 0; i < 2 && !p.done() && p.peek() >= token.CharDigitZero && p.peek() <= token.CharDigitSeven; i++ {
			p.at++
		}
		return raw(), nil
	case strings.IndexByte(characterEscapes, c) >= 0:
		return raw(), nil
	}
	p.at = start + 1
	r, size := utf8.DecodeRuneInString(p.src[p.at:])
	if r == utf8.RuneError {
		size = 1
	}
	text := p.src[p.at : p.at+size]
	p.at += size
	return []int{p.add(node{kind: kindToken, token: tokenLiteral, value: text, escaped: true})}, nil
}

func isHex(c byte) bool {
	return token.IsDigit(c) || c >= token.CharLowerA && c <= token.CharLowerF || c >= token.CharUpperA && c <= token.CharUpperF
}

func closing(open byte) byte {
	switch open {
	case token.CharLeftBrace:
		return token.CharRightBrace
	case token.CharLessThan:
		return token.CharGreaterThan
	case token.CharLeftParen:
		return token.CharRightParen
	case token.CharLeftBracket:
		return token.CharRightBracket
	}
	return open
}

func (p *parser) class() (int, error) {
	p.at++
	kind := kindClass
	if !p.done() && p.peek() == token.CharCaret {
		kind = kindNegatedClass
		p.at++
	}
	var items []int
	first := true
	for {
		if p.done() {
			return 0, ErrSyntax
		}
		c := p.peek()
		if c == token.CharRightBracket && !first {
			p.at++
			break
		}
		first = false
		if c == token.CharLeftBracket && p.at+1 < len(p.src) && strings.IndexByte(posixKinds, p.src[p.at+1]) >= 0 {
			if end := p.posixEnd(); end >= 0 {
				items = append(items, p.add(node{kind: kindToken, token: tokenPosix, value: p.src[p.at:end]}))
				p.at = end
				continue
			}
		}
		var item int
		if c == token.CharBackslash {
			escaped, err := p.escape(true)
			if err != nil {
				return 0, err
			}
			items = append(items, escaped...)
			item = items[len(items)-1]
		} else {
			item = p.literal()
			items = append(items, item)
		}
		if p.at+1 < len(p.src) && p.peek() == token.CharMinus && p.src[p.at+1] != token.CharRightBracket {
			p.at++
			var upper int
			if p.peek() == token.CharBackslash {
				escaped, err := p.escape(true)
				if err != nil {
					return 0, err
				}
				upper = escaped[len(escaped)-1]
			} else {
				upper = p.literal()
			}
			if p.descending(item, upper) {
				return 0, ErrSyntax
			}
			items[len(items)-1] = p.add(node{kind: kindRange, children: []int{item, upper}})
		}
	}
	return p.add(node{kind: kind, children: items}), nil
}

func (p *parser) descending(lower, upper int) bool {
	from, to := p.nodes[lower], p.nodes[upper]
	return from.token == tokenLiteral && to.token == tokenLiteral && len(from.value) == 1 && len(to.value) == 1 && from.value > to.value
}

func (p *parser) group() (int, error) {
	outer := p.extended
	p.at++
	if p.done() {
		return 0, ErrSyntax
	}
	if p.peek() == token.CharAsterisk {
		end := strings.IndexByte(p.src[p.at:], token.CharRightParen)
		if end < 0 {
			return 0, ErrSyntax
		}
		verb := p.src[p.at+1 : p.at+end]
		if verb != token.TextNone && token.IsLowerASCII(verb[0]) {
			return 0, ErrUnsupported
		}
		p.at += end + 1
		if strings.HasPrefix(verb, verbMark) || strings.HasPrefix(verb, verbShortMark) {
			return 0, ErrUnsupported
		}
		return p.add(node{kind: kindOptions}), nil
	}
	kind := kindCapturing
	name, lookbehind := token.TextNone, false
	if p.peek() == token.CharQuestion {
		p.at++
		if p.done() {
			return 0, ErrSyntax
		}
		switch c := p.peek(); {
		case c == token.CharColon:
			kind = kindNonCapturing
			p.at++
		case c == groupBranchReset:
			kind = kindReset
			p.at++
		case c == groupAtomic:
			kind = kindNonCapturing
			p.at++
		case c == groupLookahead:
			kind = kindAssertion
			p.at++
		case c == groupNegLookahead:
			kind = kindNegatedAssertion
			p.at++
		case c == groupComment:
			end := strings.IndexByte(p.src[p.at:], token.CharRightParen)
			if end < 0 {
				return 0, ErrSyntax
			}
			p.at += end + 1
			return -1, nil
		case c == token.CharLessThan && p.at+1 < len(p.src) && (p.src[p.at+1] == groupLookahead || p.src[p.at+1] == groupNegLookahead):
			kind = kindAssertion
			if p.src[p.at+1] == groupNegLookahead {
				kind = kindNegatedAssertion
			}
			lookbehind = true
			p.at += 2
		case c == token.CharLessThan || c == token.CharSingleQuote || c == groupNamedPython && p.at+1 < len(p.src) && p.src[p.at+1] == token.CharLessThan:
			if c == groupNamedPython {
				p.at++
				c = p.peek()
			}
			end := strings.IndexByte(p.src[p.at+1:], closing(c))
			if end < 0 {
				return 0, ErrSyntax
			}
			name = p.src[p.at+1 : p.at+1+end]
			kind = kindNamed
			p.at += end + 2
		case c == token.CharLeftParen:
			kind = kindCondition
			if p.at+1 < len(p.src) && p.src[p.at+1] == token.CharQuestion {
				return 0, ErrUnsupported
			}
			end := strings.IndexByte(p.src[p.at:], token.CharRightParen)
			if end < 0 {
				return 0, ErrSyntax
			}
			p.at += end + 1
		case strings.IndexByte(optionLetters, c) >= 0:
			enabled := true
			for ; !p.done() && strings.IndexByte(optionLetters, p.peek()) >= 0; p.at++ {
				switch p.peek() {
				case modifierExtended:
					p.extended = enabled
				case token.CharMinus:
					enabled = false
				case token.CharCaret:
					p.extended = false
				}
			}
			if p.done() {
				return 0, ErrSyntax
			}
			if p.peek() == token.CharRightParen {
				p.at++
				return p.add(node{kind: kindOptions}), nil
			}
			if p.peek() != token.CharColon {
				return 0, ErrSyntax
			}
			kind = kindNonCapturing
			p.at++
		default:
			return 0, ErrUnsupported
		}
	}
	content, err := p.alternation()
	if err != nil {
		return 0, err
	}
	if p.done() || p.peek() != token.CharRightParen {
		return 0, ErrSyntax
	}
	p.at++
	p.extended = outer
	return p.add(node{kind: kind, value: name, children: []int{content}, lookbehind: lookbehind}), nil
}

func split(pattern string) (body, modifiers string, err error) {
	pattern = strings.TrimLeft(pattern, LeadingSpace)
	if pattern == token.TextNone {
		return token.TextNone, token.TextNone, ErrDelimiter
	}
	open := pattern[0]
	if token.IsDigit(open) || token.IsLetterASCII(open) || open == token.CharBackslash || open == 0 {
		return token.TextNone, token.TextNone, ErrDelimiter
	}
	end := delimiterEnd(pattern[1:], open, closing(open))
	if end < 0 {
		return token.TextNone, token.TextNone, ErrDelimiter
	}
	body, modifiers = pattern[1:end+1], pattern[end+2:]
	if strings.Trim(modifiers, knownModifiers) != token.TextNone {
		return token.TextNone, token.TextNone, ErrModifier
	}
	return body, modifiers, nil
}

func delimiterEnd(s string, open, closed byte) int {
	depth := 1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case token.CharBackslash:
			i++
		case closed:
			if depth--; depth == 0 {
				return i
			}
		case open:
			depth++
		}
	}
	return -1
}
