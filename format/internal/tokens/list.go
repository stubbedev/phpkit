package tokens

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// None is the place that a search gives which found nothing. At gives a cleared token there.
const None = -1

// List is the tokens of a file. A rule that clears a token leaves its place, so that places stay
// valid; ClearEmpty then moves the rest together.
type List struct {
	tokens     []Token
	found      [int(numKinds)]int32
	pairs      []int32
	namespaces []Namespace
	functions  functions
	changed    bool
}

func (l *List) Len() int {
	return len(l.tokens)
}

// At gives the token at a place, or a cleared one where the list has none.
func (l *List) At(i int) Token {
	if uint(i) >= uint(len(l.tokens)) {
		return Token{}
	}
	return l.tokens[i]
}

func (l *List) Has(i int) bool {
	return uint(i) < uint(len(l.tokens))
}

func (l *List) touch() {
	l.changed = true
	l.namespaces = nil
	l.functions.known = false
}

func (l *List) Set(i int, t Token) {
	was := l.tokens[i]
	if t.Text == token.TextNone {
		t = Token{}
	}
	if i < len(l.pairs) && l.pairs[i] != 0 && was.Kind != t.Kind {
		l.pairs[l.pairs[i]-1] = 0
		l.pairs[i] = 0
	}
	if was == t {
		return
	}
	l.found[was.Kind]--
	l.found[t.Kind]++
	l.tokens[i] = t
	l.touch()
}

func (l *List) SetText(i int, text string) {
	l.Set(i, l.tokens[i].WithText(text))
}

func (l *List) Clear(i int) {
	l.Set(i, Token{})
}

// ClearRange clears the tokens from one place up to and with another.
func (l *List) ClearRange(start, end int) {
	for i := start; i <= end; i++ {
		l.Clear(i)
	}
}

// Changed tells whether a rule changed anything since ClearEmpty.
func (l *List) Changed() bool {
	return l.changed
}

// ClearEmpty takes out the places that were cleared.
func (l *List) ClearEmpty() {
	if l.found[token.Invalid] == 0 {
		return
	}
	l.tokens = slices.DeleteFunc(l.tokens, Token.IsEmpty)
	l.found[token.Invalid] = 0
	l.pairs = l.pairs[:0]
	l.touch()
}

// Settle ends the work of a rule and tells whether it changed anything.
func (l *List) Settle() bool {
	if !l.changed {
		return false
	}
	l.ClearEmpty()
	l.changed = false
	return true
}

// Slice is tokens to put in before a place.
type Slice struct {
	Index  int
	Tokens []Token
}

func (l *List) Insert(i int, tokens ...Token) {
	if len(tokens) == 0 {
		return
	}
	for _, t := range tokens {
		l.found[t.Kind]++
	}
	l.tokens = slices.Insert(l.tokens, i, tokens...)
	l.pairs = l.pairs[:0]
	l.touch()
}

// InsertAll puts in several slices together. Their places are those of before any of them, each once.
func (l *List) InsertAll(all []Slice) {
	added := 0
	for _, s := range all {
		added += len(s.Tokens)
	}
	if added == 0 {
		return
	}
	slices.SortFunc(all, func(a, b Slice) int { return b.Index - a.Index })
	end := len(l.tokens)
	l.tokens = slices.Grow(l.tokens, added)[:end+added]
	for _, s := range all {
		copy(l.tokens[s.Index+added:], l.tokens[s.Index:end])
		added -= len(s.Tokens)
		copy(l.tokens[s.Index+added:], s.Tokens)
		end = s.Index
		for _, t := range s.Tokens {
			l.found[t.Kind]++
		}
	}
	l.pairs = l.pairs[:0]
	l.touch()
}

// Override replaces the tokens from one place up to and with another.
func (l *List) Override(start, end int, tokens []Token) {
	room := end - start + 1
	if len(tokens) > room {
		l.Insert(end+1, tokens[room:]...)
		tokens = tokens[:room]
	}
	for i, t := range tokens {
		l.Set(start+i, t)
	}
	l.ClearRange(start+len(tokens), end)
}

func (l *List) Found(kind token.Kind) bool {
	return l.found[kind] > 0
}

func (l *List) FoundAny(kinds Set) bool {
	for k, n := range l.found {
		if n > 0 && kinds.Has(token.Kind(k)) {
			return true
		}
	}
	return false
}

func (l *List) FoundAll(kinds ...token.Kind) bool {
	for _, k := range kinds {
		if l.found[k] == 0 {
			return false
		}
	}
	return true
}

func (l *List) Count(kind token.Kind) int {
	return int(l.found[kind])
}

// Text gives the source from one place up to and with another.
func (l *List) Text(start, end int) string {
	if start > end {
		return token.TextNone
	}
	if start == end {
		return l.tokens[start].Text
	}
	size := 0
	for _, t := range l.tokens[start : end+1] {
		size += len(t.Text)
	}
	var b strings.Builder
	b.Grow(size)
	for _, t := range l.tokens[start : end+1] {
		b.WriteString(t.Text)
	}
	return b.String()
}

func (l *List) Source() string {
	return l.Text(0, len(l.tokens)-1)
}

// Copy gives the tokens from one place up to and with another, for inserting them elsewhere.
func (l *List) Copy(start, end int) []Token {
	return slices.Clone(l.tokens[start : end+1])
}

// HasNewline tells whether the source from one place up to and with another goes over a line.
func (l *List) HasNewline(start, end int) bool {
	return slices.ContainsFunc(l.tokens[start:end+1], Token.HasNewline)
}

func (l *List) next(i int, skip Set) int {
	for i++; i < len(l.tokens); i++ {
		if !skip.Has(l.tokens[i].Kind) {
			return i
		}
	}
	return None
}

func (l *List) prev(i int, skip Set) int {
	for i--; i >= 0; i-- {
		if !skip.Has(l.tokens[i].Kind) {
			return i
		}
	}
	return None
}

var (
	cleared = SetOf(token.Invalid)
	blank   = SetOf(token.Invalid, token.Whitespace)
	trivia  = blank.Or(Comments)
)

// Next gives the place of the next token that is neither white space nor a comment.
func (l *List) Next(i int) int {
	return l.next(i, trivia)
}

// Prev gives the place of the previous token that is neither white space nor a comment.
func (l *List) Prev(i int) int {
	return l.prev(i, trivia)
}

func (l *List) NextNonSpace(i int) int {
	return l.next(i, blank)
}

func (l *List) PrevNonSpace(i int) int {
	return l.prev(i, blank)
}

// NextNonEmpty gives the place of the next token that is not cleared.
func (l *List) NextNonEmpty(i int) int {
	return l.next(i, cleared)
}

func (l *List) PrevNonEmpty(i int) int {
	return l.prev(i, cleared)
}

// NextNotOf gives the place of the next token of none of the kinds.
func (l *List) NextNotOf(i int, kinds Set) int {
	return l.next(i, kinds.With(token.Invalid))
}

func (l *List) PrevNotOf(i int, kinds Set) int {
	return l.prev(i, kinds.With(token.Invalid))
}

// NextOf gives the place of the next token of one of the kinds.
func (l *List) NextOf(i int, kinds Set) int {
	for i++; i < len(l.tokens); i++ {
		if kinds.Has(l.tokens[i].Kind) {
			return i
		}
	}
	return None
}

func (l *List) PrevOf(i int, kinds Set) int {
	for i--; i >= 0; i-- {
		if kinds.Has(l.tokens[i].Kind) {
			return i
		}
	}
	return None
}

// EnsureSpaceAt makes the white space at a place, or beside it, what is given: with offset 0 before
// the token there and with offset 1 after it. It tells whether it put in a token.
func (l *List) EnsureSpaceAt(i, offset int, space string) bool {
	if l.At(i).IsWhitespace() {
		space = l.afterOpenTag(i-1, offset, space)
		if space == token.TextNone {
			l.Clear(i)
		} else {
			l.Set(i, Space(space))
		}
		return false
	}
	space = l.afterOpenTag(i, offset, space)
	if space == token.TextNone {
		return false
	}
	l.Insert(i+offset, Space(space))
	return true
}

func (l *List) afterOpenTag(i, offset int, space string) string {
	t := l.At(i)
	if offset != 1 || !t.Is(token.OpenTag) {
		return space
	}
	size := 1
	if strings.HasPrefix(space, token.TextCRLF) {
		size = len(token.TextCRLF)
	}
	l.Set(i, t.WithText(strings.TrimRight(t.Text, Blanks)+space[:size]))
	return space[size:]
}

// ClearMerging clears a token and makes the white space on both sides of it one.
func (l *List) ClearMerging(i int) {
	l.Clear(i)
	if i == len(l.tokens)-1 {
		return
	}
	next := l.NextNonEmpty(i)
	if next == None || !l.tokens[next].IsWhitespace() {
		return
	}
	prev := l.PrevNonEmpty(i)
	if l.At(prev).Is(token.Whitespace) {
		l.SetText(prev, l.tokens[prev].Text+l.tokens[next].Text)
	} else if l.tokens[prev+1].IsEmpty() {
		l.Set(prev+1, l.tokens[next])
	}
	l.Clear(next)
}

// RemoveSpaceBefore clears the white space before a place, but for the end of a line comment, when it
// has none but the characters given.
func (l *List) RemoveSpaceBefore(i int, characters string) {
	l.removeSpace(l.PrevNonEmpty(i), characters)
}

func (l *List) RemoveSpaceAfter(i int, characters string) {
	l.removeSpace(l.NextNonEmpty(i), characters)
}

func (l *List) removeSpace(i int, characters string) {
	space := l.At(i)
	if !space.Is(token.Whitespace) {
		return
	}
	end := 0
	if before := l.At(i - 1); before.IsComment() && !strings.HasPrefix(before.Text, token.TextBlockCommentStart) {
		end = NewlineSize(space.Text)
		if end == 0 || end == len(space.Text) {
			return
		}
	}
	if strings.Trim(space.Text[end:], characters) != token.TextNone {
		return
	}
	l.SetText(i, space.Text[:end])
}

// NewlineSize gives how long the end of a line is that the text starts with.
func NewlineSize(text string) int {
	switch {
	case strings.HasPrefix(text, token.TextCRLF):
		return len(token.TextCRLF)
	case text != token.TextNone && text[0] >= token.CharNewline && text[0] <= token.CharCarriageReturn:
		return 1
	default:
		return 0
	}
}

// IsOnlyPHP tells whether the file is PHP from its start to its end, but for a #! line.
func (l *List) IsOnlyPHP() bool {
	if l.Count(token.OpenTag)+l.Count(token.OpenTagWithEcho) != 1 {
		return false
	}
	switch l.Count(token.InlineHTML) {
	case 0:
		return true
	case 1:
		first := l.tokens[0].Text
		line, rest, _ := strings.Cut(first, token.TextNewline)
		return rest == token.TextNone && len(line) > len(token.TextShebang) && strings.HasPrefix(line, token.TextShebang)
	default:
		return false
	}
}

var alternativeEnds = SetOf(token.EndDeclare, token.EndFor, token.EndForeach, token.EndIf, token.EndSwitch, token.EndWhile)

func (l *List) HasAlternativeSyntax() bool {
	return l.FoundAny(alternativeEnds)
}

// Match is a token that FindSequence looks for: of a kind and, unless it is empty, with a text. The case
// of the text counts when it is exact.
type Match struct {
	Kind  token.Kind
	Text  string
	Exact bool
}

func (m Match) matches(t Token) bool {
	switch {
	case t.Kind != m.Kind:
		return false
	case m.Exact:
		return t.Text == m.Text
	default:
		return m.Text == token.TextNone || token.EqualFoldASCII(t.Text, m.Text)
	}
}

// FindSequence gives the places of the first tokens from start up to and with end that are those
// looked for, with only white space and comments between them, or nil.
func (l *List) FindSequence(start, end int, sequence ...Match) []int {
	end = min(end, len(l.tokens)-1)
	for ; start <= end; start++ {
		if !sequence[0].matches(l.tokens[start]) {
			continue
		}
		places := make([]int, 1, len(sequence))
		places[0] = start
		at := start
		for _, m := range sequence[1:] {
			at = l.Next(at)
			if at == None || at > end || !m.matches(l.tokens[at]) {
				break
			}
			places = append(places, at)
		}
		if len(places) == len(sequence) {
			return places
		}
	}
	return nil
}
