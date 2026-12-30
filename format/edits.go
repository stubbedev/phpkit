// Package format gives what a formatter does to a file as small edits.
package format

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/internal/syntax"
	"github.com/stubbedev/phpkit/token"
)

const msgBroken = "the edits in the range would break the syntax without the others"

// ErrBroken is given for a range that cannot be formatted by itself.
var ErrBroken = errors.New(msgBroken)

// Edits gives the edits that make one source of another. They go by whole lines, of which each edit
// leaves out what both sources have at its start and end.
func Edits(before, after string) ast.TextEdits {
	if before == after {
		return nil
	}
	d := differing(before, after)
	edits := make(ast.TextEdits, len(d.chunks))
	for i, c := range d.chunks {
		edits[i] = d.edit(c)
	}
	return edits
}

// Moved gives for each line of a source the one that it is in another, counted from 1, and 0 for a line that the other
// does not have. It is how what is known of the lines of a file is kept while the file is edited.
func Moved(before, after string) []uint32 {
	d := differing(before, after)
	moved := make([]uint32, d.before.count())
	line, now := 0, 0
	for _, c := range append(d.chunks, chunk{before: d.before.count(), endBefore: d.before.count()}) {
		for ; line < c.before; line++ {
			now++
			moved[line] = uint32(now)
		}
		line, now = c.endBefore, c.endAfter
	}
	return moved
}

// EditsIn gives those of the edits that touch a span of the source before, or ErrBroken when PHP can
// not parse the file with only these.
func EditsIn(path, before, after string, span ast.Span, version token.Version) (ast.TextEdits, error) {
	in := slices.DeleteFunc(Edits(before, after), func(e ast.TextEdit) bool {
		return e.Span.End < span.Start || e.Span.Start > span.End
	})
	made, err := in.Apply(before)
	if err != nil {
		return nil, err
	}
	if err := syntax.Check(path, made, version); err != nil {
		return nil, errors.Join(ErrBroken, err)
	}
	return in, nil
}

// lines is a source with the place that each line starts at, and the end of the source as the last one.
type lines struct {
	src    string
	starts []uint32
}

func linesOf(src string) lines {
	starts := make([]uint32, 1, strings.Count(src, token.TextNewline)+2)
	for at := 0; at < len(src); {
		next := strings.IndexByte(src[at:], token.CharNewline)
		if next < 0 {
			at = len(src)
		} else {
			at += next + 1
		}
		starts = append(starts, uint32(at))
	}
	return lines{src: src, starts: starts}
}

func (l lines) count() int { return len(l.starts) - 1 }

func (l lines) line(i int) string {
	return l.src[l.starts[i]:l.starts[i+1]]
}

// chunk is lines of both sources that take each other's place.
type chunk struct {
	before, endBefore int
	after, endAfter   int
}

func (c chunk) isEmpty() bool {
	return c.before == c.endBefore && c.after == c.endAfter
}

type differ struct {
	before, after lines
	chunks        []chunk
}

// differing gives the chunks that differ, in the order of the sources.
func differing(before, after string) differ {
	d := differ{before: linesOf(before), after: linesOf(after)}
	d.compare(chunk{endBefore: d.before.count(), endAfter: d.after.count()})
	return d
}

// compare splits a chunk at the lines that both sources have once in it, in the same order, and keeps
// what has none.
func (d *differ) compare(c chunk) {
	for c.before < c.endBefore && c.after < c.endAfter && d.before.line(c.before) == d.after.line(c.after) {
		c.before++
		c.after++
	}
	for c.before < c.endBefore && c.after < c.endAfter && d.before.line(c.endBefore-1) == d.after.line(c.endAfter-1) {
		c.endBefore--
		c.endAfter--
	}
	if c.isEmpty() {
		return
	}
	common := d.common(c)
	if len(common) == 0 {
		d.chunks = append(d.chunks, c)
		return
	}
	for _, at := range common {
		if at.before < c.before || at.after < c.after {
			continue
		}
		d.compare(chunk{before: c.before, endBefore: at.before, after: c.after, endAfter: at.after})
		c.before, c.after = at.before+1, at.after+1
	}
	d.compare(c)
}

// pair is a line of each source.
type pair struct{ before, after int }

const repeated = -1

// common gives the longest run of lines that are in both sources once, in the order of both.
func (d *differ) common(c chunk) []pair {
	if c.before == c.endBefore || c.after == c.endAfter {
		return nil
	}
	places := make(map[string]pair, c.endBefore-c.before)
	for i := c.before; i < c.endBefore; i++ {
		text := d.before.line(i)
		at := pair{before: i, after: repeated}
		if _, seen := places[text]; seen {
			at.before = repeated
		}
		places[text] = at
	}
	for i := c.after; i < c.endAfter; i++ {
		text := d.after.line(i)
		at, ok := places[text]
		if !ok || at.before == repeated {
			continue
		}
		if at.after != repeated {
			at.before = repeated
		}
		at.after = i
		places[text] = at
	}
	var once []pair
	for i := c.before; i < c.endBefore; i++ {
		if at := places[d.before.line(i)]; at.before == i && at.after != repeated {
			once = append(once, at)
		}
	}
	return longestAscending(once)
}

// longestAscending gives the most pairs that also have their second lines in order.
func longestAscending(all []pair) []pair {
	ends := make([]int, 0, len(all))
	previous := make([]int, len(all))
	for i, p := range all {
		at, _ := slices.BinarySearchFunc(ends, p.after, func(end, after int) int { return all[end].after - after })
		previous[i] = repeated
		if at > 0 {
			previous[i] = ends[at-1]
		}
		if at == len(ends) {
			ends = append(ends, i)
		} else {
			ends[at] = i
		}
	}
	if len(ends) == 0 {
		return nil
	}
	longest := make([]pair, len(ends))
	for i, at := len(ends)-1, ends[len(ends)-1]; i >= 0; i, at = i-1, previous[at] {
		longest[i] = all[at]
	}
	return longest
}

func (d *differ) edit(c chunk) ast.TextEdit {
	start, end := d.before.starts[c.before], d.before.starts[c.endBefore]
	old := d.before.src[start:end]
	made := d.after.src[d.after.starts[c.after]:d.after.starts[c.endAfter]]
	same := sharedStart(old, made)
	old, made = old[same:], made[same:]
	start += uint32(same)
	same = sharedEnd(old, made)
	return ast.TextEdit{
		Span: ast.Span{Start: start, End: end - uint32(same)},
		Text: made[:len(made)-same],
	}
}

// sharedStart gives how many bytes both texts start with, up to the end of a character.
func sharedStart(a, b string) int {
	n := 0
	for n < min(len(a), len(b)) && a[n] == b[n] {
		n++
	}
	for n > 0 && !startsRune(a, n) {
		n--
	}
	return n
}

func sharedEnd(a, b string) int {
	n := 0
	for n < min(len(a), len(b)) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	for n > 0 && !startsRune(a, len(a)-n) {
		n--
	}
	return n
}

func startsRune(text string, at int) bool {
	return at == len(text) || utf8.RuneStart(text[at])
}
