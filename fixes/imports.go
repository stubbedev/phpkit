package fixes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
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
	kind   token.Kind
	word   string
	among  func(*fixer, func(name string))
	known  func(session.Declarations, names.Resolved) bool
}

var importedBy = map[analyzer.Code]imported{
	analyzer.NonExistentClass:    {names.Class, token.Use, token.TextNone, (*fixer).classes, knownClass},
	analyzer.NonExistentFunction: {names.Function, token.Function, token.TextFunction + space, (*fixer).functions, knownFunction},
	analyzer.NonExistentConstant: {names.Constant, token.Const, token.TextConst + space, (*fixer).constants, knownConstant},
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
	of := importedBy[f.issue.Code]
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		if n.Span() != f.issue.Span {
			return true
		}
		ast.Walk(n, func(n ast.Node) bool {
			if r, ok := f.seen.Names.Lookup(n.ID()); ok && r.Symbol == of.symbol && f.issue.Span.Covers(n.Span()) && !of.known(f.in, r) {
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
	slices.Sort(found)
	for _, name := range slices.Compact(found) {
		f.offer(fmt.Sprintf(titleImport, name), f.use(of, name))
	}
}

// use writes a use statement among those of the namespace around the issue, in their order
// if they have one.
func (f *fixer) use(of imported, name string) ast.TextEdit {
	statement := token.TextUse + space + of.word + name + importEnds
	stmts, start, named := f.namespace()
	var last, before, other ast.Use
	previous, sorted := token.TextNone, true
	for _, stmt := range stmts {
		use, ok := ast.As[ast.Use](stmt)
		if !ok {
			continue
		}
		if use.Token() != of.kind {
			other = use
			continue
		}
		first := lexer.TrimLeadingSeparator(f.text(use.Items().At(0).Name().Span()))
		sorted = sorted && strings.Compare(strings.ToLower(previous), strings.ToLower(first)) <= 0
		if before.IsNil() && strings.ToLower(first) > strings.ToLower(name) {
			before = use
		}
		previous, last = first, use
	}
	switch {
	case !before.IsNil() && sorted:
		at := before.Span().Start
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: statement + token.TextNewline + f.indented(at)}
	case !last.IsNil():
		at := last.Span().End
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + f.indented(last.Span().Start) + statement}
	}
	if !other.IsNil() {
		at := other.Span().End
		return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + token.TextNewline + f.indented(other.Span().Start) + statement}
	}
	at := f.head(stmts, start, named)
	indent := token.TextNone
	if len(stmts) > 0 {
		indent = f.indented(stmts[0].Span().Start)
	}
	return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: token.TextNewline + token.TextNewline + indent + statement}
}

// namespace gives the statements of the namespace around the issue, and where it starts if
// the file has one there. Those of one without braces are not in its node.
func (f *fixer) namespace() (stmts []ast.Stmt, start uint32, named bool) {
	for _, stmt := range f.seen.Tree.Program().Stmts().All() {
		ns, opens := ast.As[ast.Namespace](stmt)
		if !opens {
			stmts = append(stmts, stmt)
			continue
		}
		if ns.Span().Start > f.issue.Span.Start {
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
func (f *fixer) head(stmts []ast.Stmt, start uint32, named bool) uint32 {
	at := start
	for _, t := range lexer.Lex(f.seen.Src, f.seen.Tree.Version) {
		if t.Start >= start && (t.Kind == token.OpenTag && !named || named && (t.Kind == token.Semicolon || t.Kind == token.LeftBrace)) {
			at = t.Start + uint32(len(strings.TrimRight(t.Text(f.seen.Src), spaces)))
			break
		}
	}
	for _, stmt := range stmts {
		if stmt.Kind() != ast.KindDeclare {
			break
		}
		at = stmt.Span().End
	}
	return at
}
