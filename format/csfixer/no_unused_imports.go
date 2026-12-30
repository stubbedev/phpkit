package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnusedImports struct{ onKind }

func (noUnusedImports) fix(f *file) {
	all := f.Imports()
	if len(all) == 0 {
		return
	}
	for _, n := range f.Namespaces() {
		var imports []tokens.Import
		for _, use := range all {
			if use.Start >= n.Start && use.End <= n.ScopeEnd {
				imports = append(imports, use)
			}
		}
		used := f.usedImports(n, imports)
		for i, use := range imports {
			if !used[i] {
				f.removeImport(use)
			}
		}
		for _, use := range imports {
			if !use.Aliased && isOfNamespace(use.Name, n.Name) {
				f.removeImport(use)
			}
		}
	}
}

// isOfNamespace tells whether what has the name is right in the namespace.
func isOfNamespace(name, namespace string) bool {
	rest, ok := strings.CutPrefix(strings.TrimLeft(name, token.TextNamespaceSeparator), namespace+token.TextNamespaceSeparator)
	return ok && !strings.Contains(rest, token.TextNamespaceSeparator)
}

var (
	memberBefore      = tokens.ObjectOperators.With(token.NamespaceSeparator, token.Function, token.DoubleColon)
	notFunctionBefore = tokens.SetOf(token.New, token.Attribute)
)

// usedImports tells of each import whether something in the namespace may be about it.
func (f *file) usedImports(n tokens.Namespace, imports []tokens.Import) []bool {
	used := make([]bool, len(imports))
	statement := 0
	inAttribute := false
	for i := n.Start; i <= n.ScopeEnd; i++ {
		switch t := f.At(i); {
		case t.Is(token.Attribute):
			inAttribute = true
		case t.Is(tokens.AttributeClose):
			inAttribute = false
		case t.Is(token.Use):
			for statement < len(imports) && imports[statement].Start < i {
				statement++
			}
			if statement < len(imports) && imports[statement].Start == i {
				i = imports[statement].End
			}
		case t.Is(token.Identifier):
			f.useImports(i, inAttribute, imports, used)
		case t.IsComment():
			useDocumented(newWordText(t.Text), imports, used)
		}
	}
	return used
}

// useDocumented marks the imports that a comment names.
func useDocumented(text wordText, imports []tokens.Import, used []bool) {
	for i := range text.nameStarts() {
		for k, use := range imports {
			used[k] = used[k] || text.hasNameAt(i, use.Short)
		}
	}
}

// useImports marks the imports that the name at a place is about.
func (f *file) useImports(i int, inAttribute bool, imports []tokens.Import, used []bool) {
	name := f.At(i).Text
	known := false
	var kind tokens.ImportKind
	for k, use := range imports {
		if used[k] || !token.EqualFoldASCII(use.Short, name) {
			continue
		}
		if !known {
			if !f.mayNameImport(i) {
				return
			}
			known = true
			if !inAttribute {
				if f.IsLabelColon(f.Next(i)) {
					return
				}
				kind = f.usedKind(i)
			}
		}
		used[k] = inAttribute || use.Kind == kind
	}
}

func (f *file) mayNameImport(i int) bool {
	before := f.At(f.Prev(i))
	return !before.Is(token.Namespace) && !before.In(memberBefore) &&
		(!before.Is(token.Const) || !f.At(f.Next(i)).Is(token.Equals))
}

func (f *file) usedKind(i int) tokens.ImportKind {
	switch {
	case f.IsConstant(i):
		return tokens.ImportConst
	case f.At(f.Next(i)).Is(token.LeftParen) && !f.At(f.Prev(i)).In(notFunctionBefore):
		return tokens.ImportFunction
	default:
		return tokens.ImportClass
	}
}

func (f *file) removeImport(use tokens.Import) {
	if use.Multi {
		f.clearImport(use.ChunkStart, use.ChunkEnd)
		f.cleanImportList(use)
		return
	}
	f.clearImport(use.Start, use.End-1)
	f.endRemovedImport(use)
}

func (f *file) removeStatement(use tokens.Import) {
	f.clearImport(use.Start, use.End)
	f.endRemovedImport(use)
}

func (f *file) endRemovedImport(use tokens.Import) {
	if f.At(use.End).Is(token.Semicolon) {
		f.Clear(use.End)
	}
	f.joinLinesAround(use)
}

// clearImport clears the tokens between two places but for comments and the lines that these are on.
func (f *file) clearImport(start, end int) {
	for i := end; i >= start; i-- {
		t := f.At(i)
		switch {
		case t.IsComment():
		case !t.IsWhitespace(), !t.HasNewline():
			f.Clear(i)
		case f.At(f.PrevNonSpace(i)).IsComment():
			f.SetText(i, t.Text[strings.LastIndexByte(t.Text, token.CharNewline):])
		default:
			f.ClearMerging(i)
		}
	}
}

func (f *file) joinLinesAround(use tokens.Import) {
	before := use.Start - 1
	if t := f.At(before); t.IsWhitespace() {
		f.EnsureSpaceAt(before, 0, strings.TrimRight(t.Text, token.TextBlanks))
	}
	after := f.NextNonEmpty(use.End)
	if after == tokens.None || !f.At(after).IsWhitespace() {
		return
	}
	text := strings.TrimLeft(f.At(after).Text, token.TextBlanks)
	if rest, ok := strings.CutPrefix(text, token.TextCRLF); ok {
		text = rest
	} else {
		text = strings.TrimPrefix(text, token.TextNewline)
	}
	f.EnsureSpaceAt(after, 0, text)
	if t := f.At(before); t.IsWhitespace() {
		f.EnsureSpaceAt(after, 0, t.Text+text)
		f.Clear(before)
	}
}

var chunkEnds = tokens.SetOf(token.Comma, token.Semicolon, tokens.GroupImportClose)

// cleanImportList puts in order what is left around a name that was taken out of a list.
func (f *file) cleanImportList(use tokens.Import) {
	before, after := f.Prev(use.ChunkStart), f.Next(use.ChunkEnd)
	_, textBefore := f.lineBreakBeside(after, f.PrevNonEmpty)
	_, textAfter := f.lineBreakBeside(after, f.NextNonEmpty)
	comma := after
	if !f.At(comma).Is(token.Comma) {
		comma = before
	}
	switch {
	case !f.At(comma).Is(token.Comma):
	case textBefore || textAfter:
		f.ClearMerging(comma)
	default:
		f.Clear(comma)
	}
	for i := before; i <= after; i++ {
		if t := f.At(i); !t.Is(token.Whitespace) || !t.IsWhitespaceOf(oneSpace) {
			continue
		}
		if f.At(f.Next(i)).In(chunkEnds) || f.At(f.Prev(i)).Is(tokens.GroupImportOpen) {
			f.Clear(i)
		} else {
			f.Set(i, tokens.Space(oneSpace))
		}
	}
	f.removeEmptyLine(use)
	f.removeEmptyStatement(use)
}

// lineBreakBeside gives the place of the next white space in a direction that starts with the end of a
// line, or None, and whether there is something else before that.
func (f *file) lineBreakBeside(i int, beside func(int) int) (at int, text bool) {
	for i = beside(i); i != tokens.None; i = beside(i) {
		t := f.At(i)
		if !t.IsWhitespace() {
			text = true
		} else if strings.HasPrefix(t.Text, token.TextNewline) {
			return i, text
		}
	}
	return tokens.None, text
}

func (f *file) removeEmptyLine(use tokens.Import) {
	start, textBefore := f.lineBreakBeside(use.ChunkStart, f.PrevNonEmpty)
	end, textAfter := f.lineBreakBeside(use.ChunkEnd, f.NextNonEmpty)
	if start != tokens.None && end != tokens.None && !textBefore && !textAfter {
		f.ClearRange(start, end-1)
	}
}

func (f *file) removeEmptyStatement(use tokens.Import) {
	closing := f.PrevOf(use.End, tokens.SetOf(tokens.GroupImportClose))
	if closing > use.Start && f.At(f.Prev(closing)).Is(tokens.GroupImportOpen) {
		f.removeStatement(use)
	}
	last := f.At(f.Prev(use.End))
	if last.Is(token.Use) || last.Text == token.TextFunction || last.Text == token.TextConst {
		f.removeStatement(use)
	}
}
