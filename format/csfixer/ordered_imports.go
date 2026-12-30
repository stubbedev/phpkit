package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type orderedImports struct {
	onKind
	algorithm     string
	kinds         []string
	caseSensitive bool
}

func newOrderedImports(o *options) fixer {
	r := orderedImports{
		onKind:        onKind(token.Use),
		algorithm:     o.choice(optionSortAlgorithm, valueAlpha, valueAlpha, valueLength, valueNone),
		caseSensitive: o.flag(optionCaseSensitive, false),
	}
	if v, given := o.value(optionImportsOrder); !given || v == nil {
		return r
	}
	all := []string{valueClass, valueConst, valueFunction}
	r.kinds = o.texts(optionImportsOrder, nil, all)
	for _, kind := range all {
		if !slices.Contains(r.kinds, kind) {
			o.refuse(optionIsNot, optionImportsOrder, r.kinds, kind)
		}
	}
	return r
}

func (r orderedImports) fix(f *file) {
	for _, uses := range slices.Backward(f.importBlocks()) {
		r.order(f, uses)
	}
}

// importBlocks gives the use statements that follow each other with nothing but white space and
// comments between them, each block within one namespace.
func (f *file) importBlocks() [][]int {
	var blocks [][]int
	next := tokens.None
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.Is(token.Namespace):
			next = tokens.None
		case t.Is(token.Use):
			if i == next {
				blocks[len(blocks)-1] = append(blocks[len(blocks)-1], i)
			} else {
				blocks = append(blocks, []int{i})
			}
			end := f.NextOf(i, statementEnds)
			if f.At(end).Is(token.CloseTag) {
				end = f.NextOf(i, tokens.SetOf(token.OpenTag))
			}
			next = f.Next(end)
		}
	}
	return blocks
}

// importItem is a name that a use statement has, or a group of them, from one place up to and with
// another.
type importItem struct {
	tokens.Span
	text  string
	kind  string
	group bool
	// key is what the item is sorted by.
	key string
}

func (r orderedImports) order(f *file, uses []int) {
	var items []importItem
	for _, use := range uses {
		items = r.appendItems(f, items, use)
	}
	sorted := r.sorted(items)
	for i, place := range slices.Backward(items) {
		f.putImport(place.Span, sorted[i])
	}
}

func (r orderedImports) appendItems(f *file, items []importItem, use int) []importItem {
	start := f.NextNonSpace(use + 1)
	end := f.NextOf(start, statementEnds)
	item := importItem{kind: valueClass, group: f.At(f.Prev(end)).Is(tokens.GroupImportClose)}
	from := start
	switch f.At(start).Kind {
	case tokens.ConstImport:
		item.kind = valueConst
		from = f.NextNonSpace(start)
	case tokens.FunctionImport:
		item.kind = valueFunction
		from = f.NextNonSpace(start)
	}
	for i := from; ; i++ {
		if i < end && (item.group || !f.At(i).Is(token.Comma)) {
			continue
		}
		item.Span = tokens.Span{Start: start, End: i - 1}
		if item.group && r.algorithm != valueNone {
			item.text = f.sortedGroup(from, i-1)
		} else {
			item.text = f.Text(from, i-1)
		}
		item.key = r.key(item)
		items = append(items, item)
		if i == end {
			return items
		}
		i = f.NextNotOf(i, tokens.SetOf(token.Comma, token.Whitespace))
		start, from = i, i
	}
}

// sortedGroup gives the text of a group of names from one place up to and with another, with the names
// in order.
func (f *file) sortedGroup(from, last int) string {
	open := f.NextOf(from-1, tokens.SetOf(tokens.GroupImportOpen))
	var parts []string
	firstIndent, lastIndent, separator := token.TextNone, token.TextNone, separatorComma+oneSpace
	trailing := token.TextNone
	for i := open + 1; i < last; i++ {
		var name, comment strings.Builder
		at := i
		for ; !f.At(at).In(groupItemEnds); at++ {
			t := f.At(at)
			if t.IsComment() {
				comment.WriteString(t.Text)
				continue
			}
			if firstIndent == token.TextNone && t.IsWhitespace() && strings.Contains(t.Text, f.Newline) {
				lastIndent = f.Newline
				firstIndent = f.Newline + f.Indent
				separator = separatorComma + firstIndent
			}
			name.WriteString(t.Text)
		}
		part := strings.Trim(name.String(), tokens.Blanks)
		if part == token.TextNone {
			trailing = separatorComma
			continue
		}
		if c := strings.Trim(comment.String(), tokens.Blanks); c != token.TextNone {
			part += oneSpace + c
		}
		parts = append(parts, part)
		i = at
	}
	if slices.IsSorted(parts) {
		return f.Text(from, last)
	}
	slices.Sort(parts)
	return f.Text(from, open) + firstIndent + strings.Join(parts, separator) + trailing + lastIndent + groupEnd
}

const (
	separatorComma = string(rune(token.CharComma))
	groupStart     = string(rune(token.CharLeftBrace))
	groupEnd       = string(rune(token.CharRightBrace))
)

var groupItemEnds = tokens.SetOf(token.Comma, tokens.GroupImportClose)

func (r orderedImports) key(item importItem) string {
	name := item.text
	if start := strings.Index(name, token.TextBlockCommentStart); start >= 0 {
		if _, after, ok := strings.CutLast(name[start+len(token.TextBlockCommentStart):], token.TextBlockCommentEnd); ok {
			name = name[:start] + after
		}
	}
	name = strings.Trim(name, tokens.Blanks)
	switch r.algorithm {
	case valueAlpha:
		return importOrder.Replace(name)
	case valueLength:
		if item.kind != valueClass {
			return item.kind + oneSpace + name
		}
	}
	return name
}

var importOrder = strings.NewReplacer(token.TextNamespaceSeparator, oneSpace, groupStart, token.TextNone)

func (r orderedImports) sorted(items []importItem) []importItem {
	sorted := slices.Clone(items)
	slices.SortStableFunc(sorted, func(a, b importItem) int {
		if r.kinds != nil && a.kind != b.kind {
			return cmp.Compare(slices.Index(r.kinds, a.kind), slices.Index(r.kinds, b.kind))
		}
		if r.algorithm == valueNone {
			return 0
		}
		if r.algorithm == valueLength && len(a.key) != len(b.key) {
			return cmp.Compare(len(a.key), len(b.key))
		}
		if r.caseSensitive {
			return strings.Compare(a.key, b.key)
		}
		return token.CompareFoldASCII(a.key, b.key)
	})
	return sorted
}

// putImport writes an import where another one is.
func (f *file) putImport(at tokens.Span, item importItem) {
	text := item.text
	if item.kind != valueClass && !f.At(f.Prev(at.Start)).Is(token.Comma) {
		text = item.kind + oneSpace + text
	}
	if text != f.Text(at.Start, at.End) {
		f.Override(at.Start, at.End, f.lexImport(item.kind, text))
	}
	if !item.group {
		return
	}
	f.startStatement(f.Prev(at.Start))
	f.startStatement(f.Next(f.NextOf(at.Start, tokens.SetOf(tokens.GroupImportClose))))
}

func (f *file) lexImport(kind, text string) []tokens.Token {
	lead := token.TextUse + oneSpace
	first := 2
	if kind != valueClass && !strings.HasPrefix(text, kind+oneSpace) {
		lead += kind + oneSpace
		first += 2
	}
	code := f.lexCode(lead + text + statementEnd)
	return code[first : len(code)-1]
}

// startStatement makes the comma at a place the end of a statement and starts another one after it.
func (f *file) startStatement(comma int) {
	if !f.At(comma).Is(token.Comma) {
		return
	}
	f.Set(comma, tokens.Of(token.Semicolon))
	f.Insert(comma+1, tokens.Of(token.Use))
	if !f.At(comma + 2).IsWhitespace() {
		f.Insert(comma+2, tokens.Space(oneSpace))
	}
}
