package gherkin

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	colon         = ":"
	commentMark   = "#"
	languageWord  = "language"
	tagMark       = "@"
	rowMark       = "|"
	docQuotes     = `"""`
	docBackticks  = "```"
	noRule        = -1
	tagsBeforeEnd = " " + commentMark
)

// Parse reads the text of a file.
func Parse(src string) Document {
	p := parser{src: src, rule: noRule}
	p.dialect, _ = dialectOf(english)
	for p.next() {
		p.read()
	}
	p.close(closesFeature)
	p.found.Language = p.dialect.name
	return p.found
}

// parser reads a line at a time. A line of steps, rows or text belongs to what was opened last.
type parser struct {
	src     string
	found   Document
	dialect dialect
	// line is the one at hand, trimmed, which starts at. The next is at rest.
	line     string
	at, rest uint32
	// last is where the last line ended that says something.
	last uint32
	rule int32
	in   section
	// quoted is what ends the text that is read as part of a step.
	quoted string
	// header is set until the first row of a table of examples was read.
	header   bool
	pending  Range
	examples Range
}

// section is what was opened last.
type section uint8

const (
	outside section = iota
	inFeature
	inBackground
	inScenario
	inExamples
)

func (p *parser) next() bool {
	if int(p.rest) >= len(p.src) {
		return false
	}
	text := p.src[p.rest:]
	end := strings.IndexByte(text, token.CharNewline)
	next := end + 1
	if end < 0 {
		end, next = len(text), len(text)
	}
	p.line = strings.TrimSpace(text[:end])
	p.at = p.rest
	if p.line != token.TextNone {
		p.at += uint32(strings.Index(text, p.line))
	}
	p.rest += uint32(next)
	return true
}

func (p *parser) span() ast.Span { return ast.Span{Start: p.at, End: p.at + uint32(len(p.line))} }

func (p *parser) read() {
	switch {
	case p.quoted != token.TextNone:
		if strings.HasPrefix(p.line, p.quoted) {
			p.quoted = token.TextNone
		}
	case p.line == token.TextNone:
		return
	case strings.HasPrefix(p.line, commentMark):
		p.language()
		return
	case strings.HasPrefix(p.line, tagMark):
		p.tags()
		return
	default:
		if !p.content() && !p.heading() && p.in >= inBackground {
			p.quotes()
		}
	}
	p.last = p.at + uint32(len(p.line))
}

func (p *parser) language() {
	if p.in != outside {
		return
	}
	word, name, ok := strings.Cut(strings.TrimSpace(p.line[len(commentMark):]), colon)
	if !ok || strings.TrimSpace(word) != languageWord {
		return
	}
	if named, known := dialectOf(strings.TrimSpace(name)); known {
		p.dialect = named
	}
}

func (p *parser) tags() {
	line := p.line
	if end := strings.Index(line, tagsBeforeEnd); end >= 0 {
		line = line[:end]
	}
	if p.pending == (Range{}) {
		p.pending = Range{From: uint32(len(p.found.Tags)), To: uint32(len(p.found.Tags))}
	}
	for from := 0; from < len(line); {
		end := len(line)
		if next := strings.Index(line[from+len(tagMark):], tagMark); next >= 0 {
			end = from + len(tagMark) + next
		}
		written := strings.TrimSpace(line[from:end])
		start := p.at + uint32(from)
		p.found.Tags = append(p.found.Tags, Tag{Name: written[len(tagMark):], Span: ast.Span{Start: start, End: start + uint32(len(written))}})
		from = end
	}
	p.pending.To = uint32(len(p.found.Tags))
}

func (p *parser) tagged() Range {
	tags := p.pending
	p.pending = Range{}
	return tags
}

func (p *parser) quotes() {
	for _, quote := range [...]string{docQuotes, docBackticks} {
		if strings.HasPrefix(p.line, quote) {
			p.quoted = quote
		}
	}
}

// content reads a step or a row of examples.
func (p *parser) content() bool {
	if p.in == inExamples && strings.HasPrefix(p.line, rowMark) {
		if p.header {
			p.header = false
			return true
		}
		p.found.Rows = append(p.found.Rows, Row{Span: p.span(), Tags: p.examples})
		p.found.Scenarios[len(p.found.Scenarios)-1].Rows.To++
		return true
	}
	if p.in < inBackground {
		return false
	}
	kind, text, ok := p.dialect.step(p.line)
	if !ok {
		return false
	}
	p.found.Steps = append(p.found.Steps, Step{Text: text, Span: p.span(), Kind: kind})
	if p.in == inBackground {
		p.found.Backgrounds[len(p.found.Backgrounds)-1].Steps.To++
	} else {
		p.found.Scenarios[len(p.found.Scenarios)-1].Steps.To++
	}
	return true
}

func (p *parser) heading() bool {
	if p.in == outside {
		title, ok := p.dialect.heads(p.line, columnFeature)
		if ok {
			p.found.Feature, p.in = p.headed(title), inFeature
		}
		return ok
	}
	for by := columnBackground; by <= columnExamples; by++ {
		if title, ok := p.dialect.heads(p.line, by); ok && (by != columnExamples || p.in >= inScenario) {
			p.open(by, title)
			return true
		}
	}
	return false
}

func (p *parser) headed(title string) Heading {
	return Heading{Title: title, Span: p.span(), Tags: p.tagged()}
}

func (p *parser) open(by column, title string) {
	steps := Range{From: uint32(len(p.found.Steps)), To: uint32(len(p.found.Steps))}
	rows := Range{From: uint32(len(p.found.Rows)), To: uint32(len(p.found.Rows))}
	switch by {
	case columnRule:
		p.close(closesRule)
		p.rule, p.in = int32(len(p.found.Rules)), inFeature
		p.found.Rules = append(p.found.Rules, p.headed(title))
	case columnBackground:
		p.close(closesSection)
		p.in = inBackground
		p.found.Backgrounds = append(p.found.Backgrounds, Background{Heading: p.headed(title), Rule: p.rule, Steps: steps})
	case columnScenario, columnOutline:
		p.close(closesSection)
		p.in = inScenario
		p.found.Scenarios = append(p.found.Scenarios, Scenario{Heading: p.headed(title), Rule: p.rule, Steps: steps, Rows: rows, Outline: by == columnOutline})
	case columnExamples:
		p.in, p.header, p.examples = inExamples, true, p.tagged()
		p.found.Scenarios[len(p.found.Scenarios)-1].Outline = true
	}
}

type closing uint8

const (
	closesSection closing = iota
	closesRule
	closesFeature
)

// close ends what is open at the last line that said something.
func (p *parser) close(what closing) {
	switch p.in {
	case inBackground:
		p.found.Backgrounds[len(p.found.Backgrounds)-1].Span.End = p.last
	case inScenario, inExamples:
		p.found.Scenarios[len(p.found.Scenarios)-1].Span.End = p.last
	case outside:
		return
	case inFeature:
	}
	if what >= closesRule && p.rule != noRule {
		p.found.Rules[p.rule].Span.End = p.last
	}
	if what == closesFeature {
		p.found.Feature.Span.End = p.last
	}
}
