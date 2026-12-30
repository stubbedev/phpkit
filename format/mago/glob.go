package mago

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	metacharacters = "*?[{"
	globNegations  = "!^"
	pathNegation   = "!"
	posixClass     = "[:"
	anyDepth       = "**"
	recursiveStart = "**/"

	regexStart          = "^(?s:"
	regexStartFolding   = "^(?is:"
	regexEnd            = ")$"
	regexAny            = "."
	regexAnyInDir       = "[^/]"
	regexMany           = "*"
	regexRecursiveStart = "(?:/?|.*/)"
	regexRecursiveEnd   = "/.*"
	regexRecursive      = "(?:/|/.*/)"
	regexNothing        = `[^\s\S]`
	regexDirs           = "(?:[^/]+/)*"
	regexGroup          = "(?:"
	regexGroupEnd       = ")"
	regexOr             = "|"
	regexClass          = "["
	regexClassNegated   = "[^"
	regexClassEnd       = "]"
	regexRange          = `\x{%x}-\x{%x}`

	msgPattern    = "a pattern that cannot be read"
	msgUnclosed   = "a bracket or brace that is not closed"
	msgUnopened   = "a brace that is not opened"
	msgDangling   = "a backslash with nothing behind it"
	msgRange      = "a range that ends before it starts"
	msgPosixClass = "a named class of characters, which is not supported"
	msgDepth      = "** has to be the whole name of a directory"
	errPattern    = "%w: %s: %w"
)

// ErrPattern is given for a path or an exclusion that is no pattern.
var ErrPattern = errors.New(msgPattern)

var (
	errUnclosed   = errors.New(msgUnclosed)
	errUnopened   = errors.New(msgUnopened)
	errDangling   = errors.New(msgDangling)
	errRange      = errors.New(msgRange)
	errPosixClass = errors.New(msgPosixClass)
	errDepth      = errors.New(msgDepth)
)

// excludeRegex gives the expression for a pattern of what is excluded, as the crate globset reads it.
func excludeRegex(pattern string, options Glob) (*regexp.Regexp, error) {
	p := globParser{text: []rune(pattern), options: options, branches: []branch{{}}}
	if err := p.parse(); err != nil {
		return nil, fmt.Errorf(errPattern, ErrPattern, pattern, err)
	}
	start := regexStart
	if options.CaseInsensitive {
		start = regexStartFolding
	}
	expression := p.branches[0].regex()
	if pattern == anyDepth || pattern == recursiveStart {
		expression = regexAny + regexMany
	}
	return compiled(pattern, start+expression+regexEnd)
}

func compiled(pattern, expression string) (*regexp.Regexp, error) {
	re, err := regexp.Compile(expression)
	if err != nil {
		return nil, fmt.Errorf(errPattern, ErrPattern, pattern, err)
	}
	return re, nil
}

// branch has the parts of the expression of one alternative.
type branch []string

func (b branch) regex() string { return strings.Join(b, token.TextNone) }

type globParser struct {
	text     []rune
	at       int
	options  Glob
	branches []branch
	// groups has the first branch of each open brace.
	groups []int
}

func (p *globParser) push(regex string) {
	last := &p.branches[len(p.branches)-1]
	*last = append(*last, regex)
}

func (p *globParser) any() string {
	if p.options.LiteralSeparator {
		return regexAnyInDir
	}
	return regexAny
}

func (p *globParser) parse() error {
	for p.at < len(p.text) {
		c := p.text[p.at]
		p.at++
		switch {
		case c == token.CharQuestion:
			p.push(p.any())
		case c == token.CharAsterisk:
			p.star()
		case c == token.CharLeftBracket:
			class, end, err := readClass(p.text, p.at, globNegations)
			if err != nil {
				return err
			}
			p.at = end
			p.push(class.regex(p.options.LiteralSeparator))
		case c == token.CharLeftBrace:
			p.groups = append(p.groups, len(p.branches))
			p.branches = append(p.branches, branch{})
		case c == token.CharRightBrace:
			if len(p.groups) == 0 {
				return errUnopened
			}
			p.closeGroup()
		case c == token.CharComma && len(p.groups) > 0:
			p.branches = append(p.branches, branch{})
		case c == token.CharBackslash && p.options.BackslashEscape:
			if p.at == len(p.text) {
				return errDangling
			}
			p.push(regexp.QuoteMeta(string(p.text[p.at])))
			p.at++
		default:
			p.push(regexp.QuoteMeta(string(c)))
		}
	}
	if len(p.groups) > 0 {
		return errUnclosed
	}
	return nil
}

func (p *globParser) closeGroup() {
	start := p.groups[len(p.groups)-1]
	p.groups = p.groups[:len(p.groups)-1]
	var alternatives []string
	for _, b := range p.branches[start:] {
		if regex := b.regex(); regex != token.TextNone || p.options.EmptyAlternates {
			alternatives = append(alternatives, regex)
		}
	}
	p.branches = p.branches[:start]
	if len(alternatives) > 0 {
		p.push(regexGroup + strings.Join(alternatives, regexOr) + regexGroupEnd)
	}
}

// star reads one asterisk, or two, which stand for directories at any depth when they are a whole name.
func (p *globParser) star() {
	many := p.any() + regexMany
	if p.at == len(p.text) || p.text[p.at] != token.CharAsterisk {
		p.push(many)
		return
	}
	var before rune
	if p.at > 1 {
		before = p.text[p.at-2]
	}
	p.at++
	last := &p.branches[len(p.branches)-1]
	ended := p.at == len(p.text)
	atSeparator := !ended && p.text[p.at] == token.CharSlash
	if len(*last) == 0 {
		if !ended && !atSeparator {
			p.push(many)
			return
		}
		p.push(regexRecursiveStart)
		p.at = min(p.at+1, len(p.text))
		return
	}
	inGroup := len(p.groups) > 0
	startsName := before == token.CharSlash || inGroup && (before == token.CharComma || before == token.CharLeftBrace)
	endsGroup := inGroup && !ended && (p.text[p.at] == token.CharComma || p.text[p.at] == token.CharRightBrace)
	if !startsName || !ended && !atSeparator && !endsGroup {
		p.push(many)
		return
	}
	if atSeparator {
		p.at++
	}
	switch previous := &(*last)[len(*last)-1]; {
	case *previous == regexRecursiveStart || *previous == regexRecursiveEnd:
	case ended || endsGroup:
		*previous = regexRecursiveEnd
	default:
		*previous = regexRecursive
	}
}

// class is a set of characters in brackets.
type class struct {
	negated bool
	ranges  [][2]rune
}

// readClass reads a class from behind its bracket on, and gives where it ends.
func readClass(text []rune, at int, negations string) (class, int, error) {
	var c class
	if at < len(text) && strings.ContainsRune(negations, text[at]) {
		c.negated = true
		at++
	}
	for first := true; at < len(text); first = false {
		start := text[at]
		if start == token.CharRightBracket && !first {
			return c, at + 1, nil
		}
		if strings.HasPrefix(string(text[at:min(at+len(posixClass), len(text))]), posixClass) {
			return c, at, errPosixClass
		}
		at++
		end := start
		if at+1 < len(text) && text[at] == token.CharMinus && text[at+1] != token.CharRightBracket {
			end = text[at+1]
			at += 2
		}
		if end < start {
			return c, at, errRange
		}
		c.ranges = append(c.ranges, [2]rune{start, end})
	}
	return c, at, errUnclosed
}

func (c class) regex(literalSeparator bool) string {
	var b strings.Builder
	b.WriteString(regexClass)
	if c.negated {
		b.Reset()
		b.WriteString(regexClassNegated)
		if literalSeparator {
			b.WriteString(token.TextPathSeparator)
		}
	}
	empty := true
	add := func(start, end rune) {
		if start <= end {
			fmt.Fprintf(&b, regexRange, start, end)
			empty = false
		}
	}
	for _, r := range c.ranges {
		if literalSeparator && !c.negated && r[0] <= token.CharSlash && token.CharSlash <= r[1] {
			add(r[0], token.CharSlash-1)
			add(token.CharSlash+1, r[1])
			continue
		}
		add(r[0], r[1])
	}
	if empty {
		return regexNothing
	}
	b.WriteString(regexClassEnd)
	return b.String()
}

// pathRegex gives the expression for a pattern of where files are, as the crate glob reads it.
func pathRegex(pattern string) (*regexp.Regexp, error) {
	parts := strings.Split(path.Clean(pattern), token.TextPathSeparator)
	var b strings.Builder
	b.WriteString(regexStart)
	for i, part := range parts {
		last := i == len(parts)-1
		if part == anyDepth {
			b.WriteString(regexDirs)
			if last {
				b.WriteString(regexNothing)
			}
			continue
		}
		if strings.Contains(part, anyDepth) {
			return nil, fmt.Errorf(errPattern, ErrPattern, pattern, errDepth)
		}
		if err := writeName(&b, []rune(part)); err != nil {
			return nil, fmt.Errorf(errPattern, ErrPattern, pattern, err)
		}
		if !last {
			b.WriteString(token.TextPathSeparator)
		}
	}
	b.WriteString(regexEnd)
	return compiled(pattern, b.String())
}

func writeName(b *strings.Builder, name []rune) error {
	for at := 0; at < len(name); {
		c := name[at]
		at++
		switch c {
		case token.CharAsterisk:
			b.WriteString(regexAnyInDir + regexMany)
		case token.CharQuestion:
			b.WriteString(regexAnyInDir)
		case token.CharLeftBracket:
			class, end, err := readClass(name, at, pathNegation)
			if err != nil {
				return err
			}
			at = end
			b.WriteString(class.regex(true))
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return nil
}

func matches(all []*regexp.Regexp, texts ...string) bool {
	return slices.ContainsFunc(all, func(re *regexp.Regexp) bool { return slices.ContainsFunc(texts, re.MatchString) })
}
