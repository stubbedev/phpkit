package layout

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

// Settings are what the printer goes by.
type Settings struct {
	PrintWidth, TabWidth int
	UseTabs              bool
	Newline              string
}

type indentation struct {
	depth uint32
	// align is one more than the index of the text to start a line with.
	align uint32
}

type command struct {
	doc    Doc
	indent indentation
	broken bool
	// content prints what the document has in place of the document.
	content bool
}

// frame is a part of what fits still has to measure.
type frame struct {
	first, end uint32
	broken     bool
}

type groupMode uint8

const (
	modeUnknown groupMode = iota
	modeFlat
	modeBroken
)

// Printer prints documents. It keeps its memory from one to the next.
type Printer struct {
	*Builder
	settings Settings
	out      []byte
	position int
	commands []command
	suffixes []command
	frames   []frame
	modes    []groupMode
	noTrim   bool
	aligner
}

// Print lays a document of the builder out.
func (p *Printer) Print(b *Builder, d Doc, s Settings) string {
	p.Builder, p.settings = b, s
	p.out, p.suffixes, p.position, p.noTrim = p.out[:0], p.suffixes[:0], 0, false
	p.commands = append(p.commands[:0], command{doc: d, broken: true})
	p.modes = slices.Grow(p.modes[:0], int(b.groups)+1)[:b.groups+1]
	clear(p.modes)
	p.reset()
	p.printCommands()
	return string(p.align(p.out, s))
}

func (p *Printer) printCommands() {
	remeasure := false
	for len(p.commands) > 0 {
		c := p.commands[len(p.commands)-1]
		p.commands = p.commands[:len(p.commands)-1]
		remeasure = p.printCommand(c, remeasure)
		if len(p.commands) == 0 && len(p.suffixes) > 0 {
			p.flushSuffixes()
		}
	}
}

func (p *Printer) printCommand(c command, remeasure bool) bool {
	r := &p.records[c.doc]
	if c.content {
		p.anyBreaks(p.content(c.doc))
		p.push(c, p.content(c.doc))
		return remeasure
	}
	switch r.kind {
	case kindGroup, kindSequence, kindIndent, kindAlign, kindIndentIfBreak, kindIfBreak:
		p.breaks(c.doc)
	default:
	}
	switch r.kind {
	case kindText:
		text := p.texts[r.text]
		p.out = append(p.out, text...)
		if r.flags&plain != 0 {
			p.position += len(text)
		} else {
			p.position = ColumnAfter(text, p.position, p.settings.TabWidth)
		}
	case kindSpace:
		p.space(r.flags)
	case kindColumn:
		p.mark(r, len(p.out), p.position)
	case kindSequence:
		p.push(c, p.content(c.doc))
	case kindIndent:
		c.indent.depth++
		p.push(c, p.content(c.doc))
	case kindAlign:
		c.indent = indentation{align: r.text + 1}
		p.push(c, p.content(c.doc))
	case kindGroup:
		return p.group(c, remeasure)
	case kindIndentIfBreak:
		if p.isBroken(r.id, c.broken) {
			c.indent.depth++
		}
		p.push(c, p.content(c.doc))
	case kindIfBreak:
		c.broken = p.isBroken(r.id, c.broken)
		c.doc = p.branch(c.doc, c.broken)
		p.commands = append(p.commands, c)
	case kindLine:
		return p.line(c, remeasure)
	case kindLineSuffix:
		c.content = true
		p.suffixes = append(p.suffixes, c)
	case kindSuffixBoundary:
		return p.boundary(c, Space, remeasure)
	case kindSuffixBreak:
		return p.boundary(c, HardLine, remeasure)
	case kindTrim:
		p.trim(r.flags&hard != 0)
	case kindDoNotTrim:
		p.noTrim = true
	case kindBreakParent:
	}
	return remeasure
}

// isBroken tells whether a group breaks, or gives what counts for one that has no name or is not
// printed yet.
func (p *Printer) isBroken(id GroupID, otherwise bool) bool {
	if mode := p.modes[id]; id != 0 && mode != modeUnknown {
		return mode == modeBroken
	}
	return otherwise
}

func (b *Builder) branch(d Doc, broken bool) Doc {
	branches := b.content(d)
	if broken {
		return branches[0]
	}
	return branches[1]
}

func (p *Printer) push(c command, docs []Doc) {
	c.content = false
	for _, d := range slices.Backward(docs) {
		c.doc = d
		p.commands = append(p.commands, c)
	}
}

func (p *Printer) flushSuffixes() {
	p.flushedAt(len(p.out))
	for _, c := range slices.Backward(p.suffixes) {
		p.commands = append(p.commands, c)
	}
	p.suffixes = p.suffixes[:0]
}

func (p *Printer) group(c command, remeasure bool) bool {
	r := &p.records[c.doc]
	shouldBreak := r.mode != Auto
	if !c.broken && !remeasure {
		c.broken = shouldBreak
		p.push(c, p.content(c.doc))
		p.setMode(r.id)
		return false
	}
	flat := c
	flat.broken = false
	switch states := p.states(c.doc); {
	case !shouldBreak && p.fits(flat):
		p.commands = append(p.commands, flat)
	case len(states) == 0:
		c.broken, c.content = true, true
		p.commands = append(p.commands, c)
	default:
		c.broken, c.doc = true, states[len(states)-1]
		if !shouldBreak {
			for _, state := range states[:len(states)-1] {
				flat.doc = state
				if p.fits(flat) {
					p.commands = append(p.commands, flat)
					return false
				}
			}
		}
		p.commands = append(p.commands, c)
		if shouldBreak {
			return false
		}
	}
	p.setMode(r.id)
	return false
}

func (p *Printer) setMode(id GroupID) {
	if id == 0 || len(p.commands) == 0 {
		return
	}
	p.modes[id] = modeFlat
	if p.commands[len(p.commands)-1].broken {
		p.modes[id] = modeBroken
	}
}

func (p *Printer) space(flags flag) {
	if flags&soft != 0 && len(p.out) > 0 && IsSpace(p.out[len(p.out)-1]) {
		return
	}
	p.out = append(p.out, token.CharSpace)
	p.position++
}

func (p *Printer) trim(newlines bool) {
	if p.noTrim {
		p.noTrim = false
		return
	}
	end := len(p.out)
	for end > 0 && (IsBlank(p.out[end-1]) || newlines && IsSpace(p.out[end-1])) {
		end--
	}
	p.out = p.out[:end]
}

func (p *Printer) line(c command, remeasure bool) bool {
	flags := p.records[c.doc].flags
	if !c.broken {
		if flags&hard == 0 {
			if flags&soft == 0 {
				p.out = append(p.out, token.CharSpace)
				p.position++
			}
			return remeasure
		}
		remeasure = true
	}
	if len(p.suffixes) > 0 {
		p.commands = append(p.commands, c)
		p.flushSuffixes()
		return remeasure
	}
	if flags&literal != 0 {
		p.out = append(p.out, p.settings.Newline...)
		p.position = 0
		return remeasure
	}
	p.trim(false)
	p.out = append(p.out, p.settings.Newline...)
	p.indent(c.indent)
	return remeasure
}

func (p *Printer) indent(in indentation) {
	width := int(in.depth) * p.settings.TabWidth
	char, count := byte(token.CharSpace), width
	if p.settings.UseTabs {
		char, count = token.CharTab, int(in.depth)
	}
	for range count {
		p.out = append(p.out, char)
	}
	p.position = width
	if in.align > 0 {
		text := p.texts[in.align-1]
		p.out = append(p.out, text...)
		p.position = ColumnAfter(text, width, p.settings.TabWidth)
	}
}

func (p *Printer) boundary(c command, separator Doc, remeasure bool) bool {
	if len(p.suffixes) == 0 {
		return remeasure
	}
	c.doc = separator
	p.commands = append(p.commands, c)
	p.flushSuffixes()
	return true
}

func (p *Printer) anyBreaks(docs []Doc) bool {
	for _, d := range slices.Backward(docs) {
		if p.breaks(d) {
			return true
		}
	}
	return false
}

// breaks tells whether a document breaks the groups that it is in, and forces the groups to break that
// have such a one.
func (p *Printer) breaks(d Doc) bool {
	switch r := &p.records[d]; r.kind {
	case kindBreakParent:
		return true
	case kindGroup:
		return p.groupBreaks(d)
	case kindIfBreak:
		return p.breaks(p.branch(d, true))
	case kindSequence, kindIndent, kindAlign, kindIndentIfBreak:
		return p.anyBreaks(p.content(d))
	default:
		return false
	}
}

func (p *Printer) groupBreaks(d Doc) bool {
	r := &p.records[d]
	if r.mode == Force {
		return true
	}
	if r.flags&settled != 0 {
		return false
	}
	states := p.states(d)
	p.anyBreaks(states)
	if p.anyBreaks(p.content(d)) && len(states) == 0 && r.mode != Preserve {
		r.mode = Force
		return true
	}
	r.flags |= settled
	return false
}
