package layout

// measure is what is left of a line while fits goes over what comes next.
type measure struct {
	left   int
	suffix bool
	done   bool
	fits   bool
}

// fits tells whether a command, with what follows it up to the end of the line, is within the width.
func (p *Printer) fits(next command) bool {
	m := measure{left: p.settings.PrintWidth - p.position}
	if m.left < 0 {
		return false
	}
	p.frames = p.frames[:0]
	at := len(p.commands)
	for c := next; ; c = p.commands[at] {
		if c.content {
			p.pushContent(c.doc, c.broken)
		} else {
			p.measure(&m, c.doc, c.broken)
		}
		for !m.done && len(p.frames) > 0 {
			f := &p.frames[len(p.frames)-1]
			d, broken := p.contents[f.first], f.broken
			if f.first++; f.first == f.end {
				p.frames = p.frames[:len(p.frames)-1]
			}
			p.measure(&m, d, broken)
		}
		if m.done {
			return m.fits
		}
		if m.suffix || at == 0 {
			return true
		}
		at--
	}
}

func (p *Printer) pushContent(d Doc, broken bool) {
	r := &p.records[d]
	p.pushFrame(r.first, r.count, broken)
}

func (p *Printer) pushFrame(first, count uint32, broken bool) {
	if count > 0 {
		p.frames = append(p.frames, frame{first: first, end: first + count, broken: broken})
	}
}

func (m *measure) end(fits bool) {
	m.done, m.fits = true, fits
}

func (p *Printer) measure(m *measure, d Doc, broken bool) {
	switch r := &p.records[d]; r.kind {
	case kindText:
		m.left = p.leftAfter(r, m.left)
	case kindSpace:
		if last := len(p.out) - 1; r.flags&soft == 0 || last < 0 || !IsBlank(p.out[last]) {
			m.left--
		}
	case kindIndentIfBreak, kindIndent, kindAlign, kindSequence:
		p.pushContent(d, broken)
	case kindGroup:
		if r.mode == Preserve && !broken {
			m.end(false)
			return
		}
		broken = broken || r.mode == Force
		if r.states > 0 && broken {
			p.pushFrame(r.first+r.count+r.states-1, 1, broken)
		} else {
			p.pushContent(d, broken)
		}
	case kindIfBreak:
		at := r.first
		if r.id == 0 && !broken || r.id != 0 && p.modes[r.id] != modeBroken {
			at++
		}
		p.pushFrame(at, 1, broken)
	case kindLine:
		if broken || r.flags&hard != 0 {
			m.end(true)
			return
		}
		if r.flags&soft == 0 {
			m.left--
		}
	case kindLineSuffix:
		m.suffix = true
	case kindSuffixBoundary, kindSuffixBreak:
		if m.suffix || len(p.suffixes) > 0 {
			m.end(false)
			return
		}
	case kindBreakParent, kindTrim, kindDoNotTrim, kindColumn:
	}
	if m.left < 0 {
		m.end(false)
	}
}

func (p *Printer) leftAfter(r *record, left int) int {
	text := p.texts[r.text]
	switch {
	case r.flags&plain != 0:
		return left - len(text)
	case hasLineBreak(text):
		return left - Width(text)
	default:
		return p.settings.PrintWidth - ColumnAfter(text, p.settings.PrintWidth-left, p.settings.TabWidth)
	}
}
