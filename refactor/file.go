package refactor

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	msgNamespace = "the file has no single namespace"
	errMove      = "moving %s to %s: %w"
)

// ErrNamespace is given for a file that cannot get another namespace, as it has none or several.
var ErrNamespace = errors.New(msgNamespace)

// Moving is what becomes of a file whose path changes. Namespace is that of the new directory,
// which composer.Rules.Namespace gives, without a separator at its end.
type Moving struct {
	From, To  string
	Namespace string
}

// Move finds what to change for a file to have another path: the class that is named after it, its
// namespace, and the names of all that it declares wherever the project has them. It changes
// nothing by itself. The error is ErrNamespace, session.ErrNoName, session.ErrNameTaken or that of ctx.
func Move(ctx context.Context, s *session.Session, m Moving) (session.Renaming, error) {
	out := session.Renaming{Edits: map[string]ast.TextEdits{}, Moves: map[string]string{m.From: m.To}}
	seen, err := s.InspectUses(m.From)
	if err != nil {
		return session.Renaming{}, err
	}
	v := &moving{Moving: m, s: s, seen: seen, to: map[names.Symbol]map[string]string{}}
	var of []session.Symbol
	s.Read(func(in session.Declarations) {
		v.in = in
		of, err = v.declared()
	})
	if err != nil {
		return session.Renaming{}, fmt.Errorf(errMove, m.From, m.To, err)
	}
	if len(of) == 0 {
		return out, nil
	}
	found, err := s.References(ctx, of...)
	if err != nil {
		return session.Renaming{}, err
	}
	paths := map[string]bool{m.From: true}
	for _, r := range found {
		if r.Kind == session.ReferenceMayName {
			out.Unsure = append(out.Unsure, r)
		} else {
			paths[r.Path] = true
		}
	}
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		seen, err := s.InspectUses(path)
		if err != nil {
			return session.Renaming{}, err
		}
		s.Read(func(in session.Declarations) {
			v.in = in
			out.Edits[path], err = v.file(path, seen)
		})
		if err != nil {
			return session.Renaming{}, fmt.Errorf(errMove, m.From, m.To, err)
		}
		if len(out.Edits[path]) == 0 {
			delete(out.Edits, path)
		}
	}
	return out, ctx.Err()
}

type moving struct {
	Moving
	s    *session.Session
	in   session.Declarations
	seen session.Inspection
	was  string
	// to gives the new name of each symbol by the old one in lower case, but for constants.
	to map[names.Symbol]map[string]string
}

func keyOf(of names.Symbol, name string) string {
	if of == names.Constant {
		namespace := name[:len(name)-len(lexer.LastSegment(name))]
		return token.ToLowerASCII(namespace) + lexer.LastSegment(name)
	}
	return token.ToLowerASCII(name)
}

func (v *moving) renamed(of names.Symbol, name string) (string, bool) {
	to, ok := v.to[of][keyOf(of, name)]
	return to, ok
}

// namespace gives the only namespace statement of the file.
func (v *moving) namespace() (found ast.Namespace, only bool) {
	for _, stmt := range v.seen.Tree.Program().Stmts().All() {
		if ns, ok := ast.As[ast.Namespace](stmt); ok {
			if !found.IsNil() {
				return found, false
			}
			found = ns
		}
	}
	return found, !found.IsNil() && !found.Name().IsNil()
}

// declared works out the new names of what the file declares.
func (v *moving) declared() (of []session.Symbol, err error) {
	ns, only := v.namespace()
	if only {
		v.was = ns.Name().Span().Text(v.seen.Src)
	}
	if v.was != v.Namespace && (!only || v.Namespace == token.TextNone) {
		return nil, ErrNamespace
	}
	short, next := base(v.From), base(v.To)
	add := func(symbol names.Symbol, kind session.SymbolKind, name string) error {
		last := lexer.LastSegment(name)
		if symbol == names.Class && strings.EqualFold(last, short) && short != next {
			if last = next; !lexer.IsLabel(next) || token.IsReservedClassName(next, v.seen.Tree.Version) {
				return session.ErrNoName
			}
		}
		to := prefixed(v.Namespace, last)
		if to == name {
			return nil
		}
		if keyOf(symbol, to) != keyOf(symbol, name) && fixes.Declared(v.in, symbol, to) {
			return session.ErrNameTaken
		}
		if v.to[symbol] == nil {
			v.to[symbol] = map[string]string{}
		}
		v.to[symbol][keyOf(symbol, name)] = to
		of = append(of, session.Symbol{Kind: kind, Name: name})
		return nil
	}
	for class := range v.seen.Scan.Classes() {
		if _, _, anonymous := codex.ParseAnonymousClassName(class.Name()); !anonymous {
			err = errors.Join(err, add(names.Class, session.SymbolClass, class.Name()))
		}
	}
	for fn := range v.seen.Scan.Functions() {
		err = errors.Join(err, add(names.Function, session.SymbolFunction, fn.Name()))
	}
	for c := range v.seen.Scan.Constants() {
		if strings.EqualFold(namespaceOf(c.Name()), v.was) {
			err = errors.Join(err, add(names.Constant, session.SymbolConstant, c.Name()))
		}
	}
	return of, err
}

func namespaceOf(name string) string {
	return strings.TrimSuffix(name[:len(name)-len(lexer.LastSegment(name))], token.TextNamespaceSeparator)
}

func base(path string) string { return strings.TrimSuffix(filepath.Base(path), phpExtension) }

// movedFile is the change of one file of the project.
type movedFile struct {
	*moving
	path  string
	seen  session.Inspection
	own   bool
	edits ast.TextEdits
	// imports are the use statements that were added, by what they import.
	imports map[string]bool
}

func (v *moving) file(path string, seen session.Inspection) (ast.TextEdits, error) {
	f := &movedFile{moving: v, path: path, seen: seen, own: path == v.From, imports: map[string]bool{}}
	if f.own {
		if ns, only := v.namespace(); only && v.was != v.Namespace {
			f.write(ns.Name().Span(), v.Namespace)
		}
		for class := range seen.Scan.Classes() {
			if to, ok := v.renamed(names.Class, class.Name()); ok {
				if last := lexer.LastSegment(to); last != lexer.LastSegment(class.Name()) {
					f.write(class.NameSpan(), last)
				}
			}
		}
	}
	uses := map[ast.NodeID]bool{}
	for _, use := range useStatements(seen.Tree.Program().Node()) {
		for _, item := range use.Items().All() {
			uses[item.Name().ID()] = true
			f.item(use, item)
		}
	}
	for id, r := range seen.Names.All() {
		if uses[id] || r.Role != names.Reference {
			continue
		}
		at := seen.Tree.Node(id).Span()
		if text := at.Text(seen.Src); !token.IsClassFetchWord(text) {
			f.name(at, text, r.Symbol, r.Name, r.Fallback)
		}
	}
	var doc phpdoc.Doc
	for comment := range seen.Tree.Docs() {
		doc.Parse(seen.Src, comment.Doc)
		for name := range doc.Names() {
			if full := seen.Names.Class(name.Text(), comment.Next); fixes.Declared(f.in, names.Class, full) {
				f.name(name.Span(), name.Text(), names.Class, full, false)
			}
		}
	}
	sorted, err := f.edits.Sorted()
	return sorted, err
}

func useStatements(n ast.Node) (uses []ast.Use) {
	for _, stmt := range statements(n).All() {
		if use, ok := ast.As[ast.Use](stmt); ok {
			uses = append(uses, use)
		} else if stmt.Kind() == ast.KindNamespace {
			uses = append(uses, useStatements(stmt.Node())...)
		}
	}
	return uses
}

func (f *movedFile) write(at ast.Span, text string) {
	edit := ast.TextEdit{Span: at, Text: text}
	if !slices.Contains(f.edits, edit) {
		f.edits = append(f.edits, edit)
	}
}

// item changes a name that a use statement imports.
func (f *movedFile) item(use ast.Use, item ast.UseItem) {
	kind := use.Token()
	if item.Token() != token.Invalid && !use.Prefix().IsNil() && item.Token() != token.Use {
		kind = item.Token()
	}
	of := names.Class
	switch kind {
	case token.Function:
		of = names.Function
	case token.Const:
		of = names.Constant
	}
	written := lexer.TrimLeadingSeparator(item.Name().Span().Text(f.seen.Src))
	if use.Prefix().IsNil() {
		if to, ok := f.renamed(of, written); ok {
			f.write(item.Name().Span(), to)
		}
		return
	}
	full := lexer.TrimLeadingSeparator(use.Prefix().Span().Text(f.seen.Src)) + token.TextNamespaceSeparator + written
	to, ok := f.renamed(of, full)
	if !ok {
		return
	}
	alias := token.TextNone
	if !item.Alias().IsNil() {
		alias = phpedit.Space + token.TextAs + phpedit.Space + item.Alias().Span().Text(f.seen.Src)
	}
	statement := fixes.UseStatement(of, to+alias)
	items := use.Items()
	if items.Len() == 1 {
		f.write(use.Span(), statement)
		return
	}
	at := item.Span()
	for i, other := range items.All() {
		if other.ID() != item.ID() {
			continue
		}
		if i+1 < items.Len() {
			at.End = items.At(i + 1).Span().Start
		} else {
			at.Start = items.At(i - 1).Span().End
		}
	}
	f.write(at, token.TextNone)
	f.edits = append(f.edits, phpedit.Insertion(use.Span().Start, statement+token.TextNewline+phpedit.Indentation(f.seen.Src, use.Span().Start)))
}

// name changes a name in the code or in a docblock that would no longer stand for the same.
func (f *movedFile) name(at ast.Span, text string, of names.Symbol, full string, fallback bool) {
	to, moved := f.renamed(of, full)
	first, _, qualified := strings.Cut(text, token.TextNamespaceSeparator)
	absolute := strings.HasPrefix(text, token.TextNamespaceSeparator)
	kind := of
	if qualified {
		kind = names.Class
	}
	imported := token.TextNone
	if !absolute {
		if target, ok := f.seen.Names.Imported(kind, first, at.Start); ok {
			imported = target
		}
	}
	switch {
	case moved && absolute:
		f.write(at, token.TextNamespaceSeparator+to)
	case moved && imported != token.TextNone && !qualified:
		if names.SameName(of, first, lexer.LastSegment(full)) && lexer.LastSegment(to) != lexer.LastSegment(full) && !f.aliased(of, first, full) {
			f.write(at, lexer.LastSegment(to))
		}
	case moved && qualified:
		f.write(at, token.TextNamespaceSeparator+to)
	case moved && f.own:
		if last := lexer.LastSegment(to); last != text {
			f.write(at, last)
		}
	case moved:
		if fallback && !fixes.Declared(f.in, of, full) {
			return
		}
		f.reach(at, of, to)
	case !f.own || f.was == f.Namespace || absolute || imported != token.TextNone:
	case qualified:
		f.write(at, token.TextNamespaceSeparator+full)
	case fixes.Declared(f.in, of, full):
		f.reach(at, of, full)
	case fixes.Declared(f.in, of, prefixed(f.Namespace, text)):
		f.write(at, token.TextNamespaceSeparator+text)
	}
}

// aliased tells whether a use statement gives a name another word that only looks the same.
func (f *movedFile) aliased(of names.Symbol, word, full string) bool {
	for _, use := range useStatements(f.seen.Tree.Program().Node()) {
		for _, item := range use.Items().All() {
			if !item.Alias().IsNil() && names.SameName(of, item.Alias().Span().Text(f.seen.Src), word) && names.SameName(of, lexer.LastSegment(item.Name().Span().Text(f.seen.Src)), lexer.LastSegment(full)) {
				return true
			}
		}
	}
	return false
}

// reach names something that was in the namespace of the file and no longer is.
func (f *movedFile) reach(at ast.Span, of names.Symbol, full string) {
	last := lexer.LastSegment(full)
	namespace := f.seen.Names.Namespace(at.Start)
	if f.own {
		namespace = f.Namespace
	}
	_, taken := f.seen.Names.Imported(of, last, at.Start)
	if taken || fixes.Declared(f.in, of, prefixed(namespace, last)) && !names.SameName(of, prefixed(namespace, last), f.old(of, full)) {
		f.write(at, token.TextNamespaceSeparator+full)
		return
	}
	if text := at.Text(f.seen.Src); text != last {
		f.write(at, last)
	}
	if f.imports[full] || strings.EqualFold(namespaceOf(full), namespace) {
		return
	}
	f.imports[full] = true
	f.edits = append(f.edits, fixes.NewImporter(f.seen, at.Start).Import(of, full))
}

// old gives the name that something had before it moved.
func (v *moving) old(of names.Symbol, to string) string {
	for was, now := range v.to[of] {
		if now == to {
			return was
		}
	}
	return token.TextNone
}
