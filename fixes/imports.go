package fixes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	titleImport = "Import %s"
	importEnds  = ";"
)

// imported are the names a kind of issue may lack, and what a use statement calls them.
type imported struct {
	symbol names.Symbol
	among  func(*fixer, func(name string))
	known  func(session.Declarations, names.Resolved) bool
}

var importedBy = map[analyzer.Code]imported{
	analyzer.NonExistentClass:    {names.Class, (*fixer).classes, knownClass},
	analyzer.NonExistentFunction: {names.Function, (*fixer).functions, knownFunction},
	analyzer.NonExistentConstant: {names.Constant, (*fixer).constants, knownConstant},
}

// statement is what a use statement of a kind of names has behind its first word.
type statement struct {
	kind token.Kind
	word string
}

var statements = map[names.Symbol]statement{
	names.Class:    {token.Use, token.TextNone},
	names.Function: {token.Function, token.TextFunction + phpedit.Space},
	names.Constant: {token.Const, token.TextConst + phpedit.Space},
}

func knownClass(in session.Declarations, r names.Resolved) bool {
	_, ok := in.Class(r.Name)
	return ok
}

func knownFunction(in session.Declarations, r names.Resolved) bool {
	_, ok := in.Function(r.Name)
	if !ok {
		_, ok = in.Function(r.Effective())
	}
	return ok
}

func knownConstant(in session.Declarations, r names.Resolved) bool {
	_, ok := in.Constant(r.Name)
	if !ok {
		_, ok = in.Constant(r.Effective())
	}
	return ok
}

func (f *fixer) classes(use func(string)) {
	for file := range f.in.Files() {
		for class := range file.Classes() {
			use(class.Name())
		}
	}
}

func (f *fixer) functions(use func(string)) {
	for file := range f.in.Files() {
		for fn := range file.Functions() {
			use(fn.Name())
		}
	}
}

func (f *fixer) constants(use func(string)) {
	for file := range f.in.Files() {
		for c := range file.Constants() {
			use(c.Name())
		}
	}
}

// imports offers each name of the project that ends in one that was not found.
func (f *fixer) imports() {
	of, message := importedBy[f.issue.Code], f.issue.Message()
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		if n.Span() != f.issue.Span {
			return true
		}
		ast.Walk(n, func(n ast.Node) bool {
			if r, ok := f.seen.Names.Lookup(n.ID()); ok && r.Symbol == of.symbol && f.issue.Span.Covers(n.Span()) && !of.known(f.in, r) && (phpedit.Names(message, r.Name) || phpedit.Names(message, r.Effective())) {
				f.importsOf(of, f.text(n.Span()))
			}
			return true
		})
		return false
	})
}

func (f *fixer) importsOf(of imported, written string) {
	if !lexer.IsLabel(written) {
		return
	}
	if _, taken := f.seen.Names.Imported(of.symbol, written, f.issue.Span.Start); taken {
		return
	}
	same := strings.EqualFold
	if of.symbol == names.Constant {
		same = func(a, b string) bool { return a == b }
	}
	var found []string
	of.among(f, func(name string) {
		if len(name) > len(written) && same(lexer.LastSegment(name), written) {
			found = append(found, name)
		}
	})
	if f.seen.Names.Namespace(f.issue.Span.Start) != token.TextNone {
		of.among(f, func(name string) {
			if len(name) == len(written) && same(name, written) {
				found = append(found, name)
			}
		})
	}
	importer := NewImporter(f.seen, f.issue.Span.Start)
	slices.Sort(found)
	for _, name := range slices.Compact(found) {
		f.found = append(f.found, Fix{Title: fmt.Sprintf(titleImport, name), Path: f.path, Edits: ast.TextEdits{importer.Import(of.symbol, name)}, imports: true})
	}
}

// Importer writes the names of classes, functions and constants for the code around an offset.
type Importer struct {
	seen session.Inspection
	at   uint32
	// stmts are those of the namespace around the offset, which starts at start if it is named.
	stmts []ast.Stmt
	start uint32
	named bool
}

// NewImporter gives that for a place in a file.
func NewImporter(seen session.Inspection, at uint32) Importer {
	m := Importer{seen: seen, at: at}
	m.stmts, m.start, m.named = m.namespace()
	return m
}

// Written gives how the code names something with a full name: in one word where it can, which
// takes the use statement of Import if imported is false, and else in full. A template gets no use
// statements.
func (m Importer) Written(in session.Declarations, of names.Symbol, name string) (written string, imported bool) {
	if alias, ok := m.alias(of, name); ok {
		return alias, true
	}
	last, namespace := lexer.LastSegment(name), m.seen.Names.Namespace(m.at)
	_, taken := m.seen.Names.Imported(of, last, m.at)
	inNamespace := strings.TrimSuffix(name, last)
	if !taken && strings.EqualFold(strings.TrimSuffix(inNamespace, token.TextNamespaceSeparator), namespace) {
		return last, true
	}
	hidden := taken || namespace != token.TextNone && Declared(in, of, namespace+token.TextNamespaceSeparator+last)
	switch {
	case hidden, m.seen.Tree.Template != nil && inNamespace != token.TextNone:
		return token.TextNamespaceSeparator + name, true
	case of != names.Class && inNamespace == token.TextNone:
		return last, true
	}
	return last, false
}

// Continued is Written where a part of the name is typed already. A use statement has names in full.
// Behind a namespace the name goes on from what is there, if its first part leads to it by a use
// statement or the namespace of the code.
func (m Importer) Continued(in session.Declarations, of names.Symbol, name, typed string) (written string, imported bool) {
	if strings.HasPrefix(typed, token.TextNamespaceSeparator) {
		return token.TextNamespaceSeparator + name, true
	}
	if slot, ok := cursor.NameSlotAt(m.seen.Tree, m.seen.Src, m.at+uint32(len(typed))); ok && slot.Kind == cursor.NameUse {
		return name, true
	}
	first, _, qualified := strings.Cut(typed, token.TextNamespaceSeparator)
	if !qualified {
		return m.Written(in, of, name)
	}
	if full := m.seen.Names.Class(first, m.at); token.HasPrefixFold(name, full+token.TextNamespaceSeparator) {
		return first + name[len(full):], true
	}
	return token.TextNamespaceSeparator + name, true
}

// Reads is Written for code that goes without another use statement.
func (m Importer) Reads(in session.Declarations, of names.Symbol, name string) string {
	written, imported := m.Written(in, of, name)
	if !imported {
		return token.TextNamespaceSeparator + name
	}
	return written
}

// Declared tells whether there is something of a kind with a full name.
func Declared(in session.Declarations, of names.Symbol, name string) (ok bool) {
	switch of {
	case names.Class:
		_, ok = in.Class(name)
	case names.Function:
		_, ok = in.Function(name)
	case names.Constant:
		_, ok = in.Constant(name)
	}
	return ok
}

// alias gives the word that a use statement has for a name.
func (m Importer) alias(of names.Symbol, name string) (string, bool) {
	for _, stmt := range m.stmts {
		use, ok := ast.As[ast.Use](stmt)
		if !ok {
			continue
		}
		for _, item := range use.Items().All() {
			word := lexer.LastSegment(m.text(item.Name().Span()))
			if alias := item.Alias(); !alias.IsNil() {
				word = m.text(alias.Span())
			}
			if full, ok := m.seen.Names.Imported(of, word, m.at); ok && names.SameName(of, full, name) {
				return word, true
			}
		}
	}
	return token.TextNone, false
}

func (m Importer) text(at ast.Span) string { return at.Text(m.seen.Src) }

func (m Importer) indented(at uint32) string { return phpedit.Indentation(m.seen.Src, at) }

// UseStatement imports something with a full name.
func UseStatement(of names.Symbol, name string) string {
	return token.TextUse + phpedit.Space + statements[of].word + name + importEnds
}

// Import writes a use statement among those of the namespace, in their order if they have one.
func (m Importer) Import(symbol names.Symbol, name string) ast.TextEdit {
	of := statements[symbol]
	written := UseStatement(symbol, name)
	var last, before, other ast.Use
	previous, sorted := token.TextNone, true
	for _, stmt := range m.stmts {
		use, ok := ast.As[ast.Use](stmt)
		if !ok {
			continue
		}
		if use.Token() != of.kind {
			other = use
			continue
		}
		first := lexer.TrimLeadingSeparator(m.text(use.Items().At(0).Name().Span()))
		sorted = sorted && strings.Compare(strings.ToLower(previous), strings.ToLower(first)) <= 0
		if before.IsNil() && strings.ToLower(first) > strings.ToLower(name) {
			before = use
		}
		previous, last = first, use
	}
	switch {
	case !before.IsNil() && sorted:
		at := before.Span().Start
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: written + token.TextNewline + m.indented(at)}
	case !last.IsNil():
		at := last.Span().End
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + m.indented(last.Span().Start) + written}
	}
	if !other.IsNil() {
		at := other.Span().End
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + token.TextNewline + m.indented(other.Span().Start) + written}
	}
	at := m.head()
	indent := token.TextNone
	if len(m.stmts) > 0 {
		indent = m.indented(m.stmts[0].Span().Start)
	}
	return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + token.TextNewline + indent + written}
}

// namespace gives the statements of the namespace around the offset, and where it starts if
// the file has one there. Those of one without braces are not in its node.
func (m Importer) namespace() (stmts []ast.Stmt, start uint32, named bool) {
	for _, stmt := range m.seen.Tree.Program().Stmts().All() {
		ns, opens := ast.As[ast.Namespace](stmt)
		if !opens {
			stmts = append(stmts, stmt)
			continue
		}
		if ns.Span().Start > m.at {
			break
		}
		stmts, start, named = stmts[:0], ns.Span().Start, true
		for _, inner := range ns.Stmts().All() {
			stmts = append(stmts, inner)
		}
	}
	return stmts, start, named
}

// head gives where the first use statement goes: after the declare or namespace statement, or
// the opening tag.
func (m Importer) head() uint32 {
	at := m.start
	for _, t := range lexer.Lex(m.seen.Src, m.seen.Tree.Version) {
		if t.Start >= m.start && (t.Kind == token.OpenTag && !m.named || m.named && (t.Kind == token.Semicolon || t.Kind == token.LeftBrace)) {
			at = t.Start + uint32(len(strings.TrimRight(t.Text(m.seen.Src), phpedit.Spaces)))
			break
		}
	}
	for _, stmt := range m.stmts {
		if stmt.Kind() != ast.KindDeclare {
			break
		}
		at = stmt.Span().End
	}
	return at
}
