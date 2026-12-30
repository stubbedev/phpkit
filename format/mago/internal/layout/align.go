package layout

import (
	"bytes"
	"cmp"
	"math"
	"slices"

	"github.com/stubbedev/phpkit/token"
)

const (
	maxCells   = 2
	shapeBits  = 8
	leastAlign = 2
)

type mark struct {
	Column
	offset, position, line int
}

type cell struct {
	offset, position, width, gutter int
}

type row struct {
	line     int
	adjacent bool
	aligned  bool
	shape    uint8
	used     int
	cells    [maxCells]cell
	limit    int
}

func (r *row) anchor() int {
	sum := 0
	for _, c := range r.cells[:r.used] {
		sum += c.width
	}
	return sum
}

// run is what rows one after another take when they are aligned.
type run struct {
	widths           [maxCells]int
	total            int
	padded, unpadded int
	rows             int
}

func newRun() run { return run{padded: math.MaxInt, unpadded: math.MaxInt} }

// with adds a row, and tells whether each padded row is still within the width.
func (r run) with(next *row) (run, bool) {
	total := 0
	for i, c := range next.cells[:next.used] {
		r.widths[i] = max(r.widths[i], c.width+c.gutter)
		total += r.widths[i]
	}
	if total > r.total {
		r.padded, r.unpadded, r.total = min(r.padded, r.unpadded), math.MaxInt, total
	}
	if next.anchor() == total {
		r.unpadded = min(r.unpadded, next.limit)
	} else {
		r.padded = min(r.padded, next.limit)
	}
	r.rows++
	return r, total <= r.padded
}

type insertion struct{ offset, count int }

// aligner pads the points of columns once all lines are laid out, so that it never changes where a line
// breaks.
type aligner struct {
	marks      []mark
	flushes    []int
	rows       []row
	insertions []insertion
}

func (a *aligner) reset() {
	a.marks, a.flushes, a.insertions = a.marks[:0], a.flushes[:0], a.insertions[:0]
}

func (a *aligner) mark(r *record, offset, position int) {
	a.marks = append(a.marks, mark{
		offset: offset, position: position,
		Table: r.id, Index: r.index, Shift: r.shift, Gutter: r.gutter, Adjacent: r.flags&adjacent != 0,
	})
}

func (a *aligner) flushedAt(offset int) {
	if len(a.marks) > 0 {
		a.flushes = append(a.flushes, offset)
	}
}

func (a *aligner) align(out []byte, s Settings) []byte {
	if len(a.marks) == 0 {
		return out
	}
	newline := s.Newline[len(s.Newline)-1:]
	line, scanned := 0, 0
	for i := range a.marks {
		m := &a.marks[i]
		m.offset = min(m.offset, len(out))
		line += bytes.Count(out[scanned:m.offset], []byte(newline))
		m.line, scanned = line, m.offset
	}
	slices.SortStableFunc(a.marks, func(x, y mark) int { return cmp.Compare(x.Table, y.Table) })
	for from := 0; from < len(a.marks); {
		to := from + 1
		for to < len(a.marks) && a.marks[to].Table == a.marks[from].Table {
			to++
		}
		a.readRows(a.marks[from:to])
		a.limitRows(out, s, newline[0])
		a.padRuns()
		from = to
	}
	if len(a.insertions) == 0 {
		return out
	}
	return a.pad(out)
}

func (a *aligner) readRows(marks []mark) {
	a.rows = a.rows[:0]
	for _, m := range marks {
		if m.Index == 0 {
			a.rows = append(a.rows, row{line: m.line, adjacent: m.Adjacent, aligned: true})
			continue
		}
		if len(a.rows) == 0 {
			continue
		}
		r := &a.rows[len(a.rows)-1]
		r.aligned = r.aligned && m.line == r.line && (r.used < maxCells || m.Index == AnchorIndex)
		if !r.aligned || m.Index == AnchorIndex {
			continue
		}
		r.cells[r.used] = cell{
			offset: m.offset, position: m.position, gutter: int(m.Gutter),
			width: max(0, m.position+int(m.Shift)-r.anchor()),
		}
		r.shape |= 1 << min(m.Index, shapeBits-1)
		r.used++
	}
}

func (a *aligner) limitRows(out []byte, s Settings, newline byte) {
	for i := range a.rows {
		r := &a.rows[i]
		r.aligned = r.aligned && r.used > 0 && (i == 0 || a.rows[i-1].line != r.line) &&
			(i+1 == len(a.rows) || a.rows[i+1].line != r.line)
		if !r.aligned {
			continue
		}
		r.limit = math.MaxInt
		if width := a.codeWidth(out, r.cells[r.used-1], newline); width <= s.PrintWidth {
			r.limit = s.PrintWidth + r.anchor() - width
		}
	}
}

// codeWidth gives the width of the line of a cell without the comments that end it.
func (a *aligner) codeWidth(out []byte, c cell, newline byte) int {
	end := len(out)
	if at := bytes.IndexByte(out[c.offset:], newline); at >= 0 {
		end = c.offset + at
	}
	if at, _ := slices.BinarySearch(a.flushes, c.offset); at < len(a.flushes) {
		end = min(end, a.flushes[at])
	}
	return c.position + Width(string(bytes.TrimRight(out[c.offset:end], token.TextSpaces)))
}

func (a *aligner) padRuns() {
	current, start, last := newRun(), 0, -1
	for i := range a.rows {
		r := &a.rows[i]
		if !r.aligned {
			continue
		}
		if last >= 0 {
			previous := &a.rows[last]
			extended, fits := current.with(r)
			if r.shape == previous.shape && (!r.adjacent || r.line == previous.line+1) && fits {
				current, last = extended, i
				continue
			}
			a.padRun(start, last, current)
		}
		current, _ = newRun().with(r)
		start, last = i, i
	}
	if last >= 0 {
		a.padRun(start, last, current)
	}
}

func (a *aligner) padRun(start, last int, of run) {
	if of.rows < leastAlign {
		return
	}
	for i := start; i <= last; i++ {
		r := &a.rows[i]
		if !r.aligned {
			continue
		}
		for n, c := range r.cells[:r.used] {
			if of.widths[n] > c.width {
				a.insertions = append(a.insertions, insertion{offset: c.offset, count: of.widths[n] - c.width})
			}
		}
	}
}

func (a *aligner) pad(out []byte) []byte {
	slices.SortFunc(a.insertions, func(x, y insertion) int { return cmp.Compare(x.offset, y.offset) })
	size := len(out)
	for _, in := range a.insertions {
		size += in.count
	}
	padded, copied := make([]byte, 0, size), 0
	for _, in := range a.insertions {
		padded = append(padded, out[copied:in.offset]...)
		for range in.count {
			padded = append(padded, token.CharSpace)
		}
		copied = in.offset
	}
	return append(padded, out[copied:]...)
}
