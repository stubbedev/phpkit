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
	errTaken     = "%s: %w"
	errEdits     = "changing %s: %w"
)

// ErrNamespace is given for a file that cannot get another namespace, as it declares something and
// has no namespace, or has several.
var ErrNamespace = errors.New(msgNamespace)

// Moving is what becomes of a file whose path changes. Namespace is that of the new directory,
// which composer.Rules.Namespace gives, without a separator at its end.
type Moving struct {
	From, To  string
	Namespace string
}

// Move finds what to change for files to have other paths, all at once: the classes that are named
// after them, their namespaces, and the names of all that they declare wherever the project has
// them. The edits are of the files by the paths that they still have. It changes nothing by itself.
// The error is ErrNamespace, session.ErrNoName, session.ErrNameTaken or that of ctx.
func Move(ctx context.Context, s *session.Session, files []Moving) (session.Renaming, error) {
	out := session.Renaming{Edits: map[string]ast.TextEdits{}, Moves: map[string]string{}}
	v := &moves{from: map[string]*source{}, to: map[names.Symbol]map[string]string{}, taken: map[names.Symbol]map[string]bool{}}
	paths := map[string]bool{}
	for _, m := range files {
		seen, err := s.InspectUses(m.From)
		if err != nil {
			return session.Renaming{}, err
		}
		v.from[m.From] = &source{Moving: m, seen: seen}
		out.Moves[m.From], paths[m.From] = m.To, true
	}
	var err error
	s.Read(func(in session.Declarations) {
		v.in = in
		err = v.plan(files)
	})
	if err != nil {
		return session.Renaming{}, err
	}
	if len(v.of) > 0 {
		found, err := s.References(ctx, v.of...)
		if err != nil {
			return session.Renaming{}, err
		}
		for _, r := range found {
			if r.Kind == session.ReferenceMayName {
				out.Unsure = append(out.Unsure, r)
			} else {
				paths[r.Path] = true
			}
		}
	}
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		seen, err := s.InspectUses(path)
		if err != nil {
			return session.Renaming{}, err
		}
		var edits ast.TextEdits
		s.Read(func(in session.Declarations) {
			v.in = in
			edits, err = v.file(path, seen)
		})
		if err != nil {
			return session.Renaming{}, fmt.Errorf(errEdits, path, err)
		}
		if len(edits) > 0 {
			out.Edits[path] = edits
		}
	}
	return out, ctx.Err()
}

// source is a file that moves.
type source struct {
	Moving
	seen session.Inspection
	// was is the namespace that it is in, and at its name.
	was string
	at  ast.Span
}

type moves struct {
	in   session.Declarations
	from map[string]*source
	of   []session.Symbol
	// to gives the new name of each symbol by the key of the old one, and taken the keys of the new.
	to    map[names.Symbol]map[string]string
	taken map[names.Symbol]map[string]bool
}

func keyOf(of names.Symbol, name string) string {
	if of == names.Constant {
		namespace := name[:len(name)-len(lexer.LastSegment(name))]
		return token.ToLowerASCII(namespace) + lexer.LastSegment(name)
	}
	return token.ToLowerASCII(name)
}

func (v *moves) renamed(of names.Symbol, name string) (string, bool) {
	to, ok := v.to[of][keyOf(of, name)]
	return to, ok
}

// declares tells whether there is something of a name once the files have moved.
func (v *moves) declares(of names.Symbol, name string) bool {
	if v.taken[of][keyOf(of, name)] {
		return true
	}
	_, gone := v.renamed(of, name)
	return !gone && fixes.Declared(v.in, of, name)
}

// inNamespace finds the only namespace statement of the file.
func (f *source) inNamespace() (only bool) {
	for _, stmt := range f.seen.Tree.Program().Stmts().All() {
		if ns, ok := ast.As[ast.Namespace](stmt); ok {
			if only || ns.Name().IsNil() {
				return false
			}
			only, f.at, f.was = true, ns.Name().Span(), ns.Name().Span().Text(f.seen.Src)
		}
	}
	return only
}

// plan works out the new names of what the files declare.
func (v *moves) plan(files []Moving) error {
	for _, m := range files {
		if err := v.declared(v.from[m.From]); err != nil {
			return fmt.Errorf(errMove, m.From, m.To, err)
		}
	}
	for of, renamed := range v.to {
		for was, to := range renamed {
			key := keyOf(of, to)
			if _, moves := renamed[key]; v.taken[of][key] || key != was && !moves && fixes.Declared(v.in, of, to) {
				return fmt.Errorf(errTaken, to, session.ErrNameTaken)
			}
			if v.taken[of] == nil {
				v.taken[of] = map[string]bool{}
			}
			v.taken[of][key] = true
		}
	}
	return nil
}

func (v *moves) declared(f *source) error {
	found := slices.DeleteFunc(declarationsOf(f.seen.Scan), func(d declaration) bool {
		// define() gives a constant any name, whatever the namespace of its file.
		return d.symbol == names.Constant && !strings.EqualFold(namespaceOf(d.Name), f.seen.Names.Namespace(d.at.Start))
	})
	only := f.inNamespace()
	if !only && f.at == (ast.Span{}) && len(found) == 0 {
		f.Namespace = f.was
		return nil
	}
	if f.was != f.Namespace && (!only || f.Namespace == token.TextNone) {
		return ErrNamespace
	}
	short, next := base(f.From), base(f.To)
	for _, d := range found {
		last := lexer.LastSegment(d.Name)
		if d.symbol == names.Class && strings.EqualFold(last, short) && short != next {
			if last = next; !lexer.IsLabel(next) || token.IsReservedClassName(next, f.seen.Tree.Version) {
				return session.ErrNoName
			}
		}
		to := prefixed(f.Namespace, last)
		if to == d.Name {
			continue
		}
		if v.to[d.symbol] == nil {
			v.to[d.symbol] = map[string]string{}
		}
		v.to[d.symbol][keyOf(d.symbol, d.Name)] = to
		v.of = append(v.of, d.Symbol)
	}
	return nil
}

type declaration struct {
	session.Symbol
	symbol names.Symbol
	at     ast.Span
}

func declarationsOf(file *codex.File) (found []declaration) {
	for class := range file.Classes() {
		if _, _, anonymous := codex.ParseAnonymousClassName(class.Name()); !anonymous {
			found = append(found, declaration{session.Symbol{Kind: session.SymbolClass, Name: class.Name()}, names.Class, class.Span()})
		}
	}
	for fn := range file.Functions() {
		found = append(found, declaration{session.Symbol{Kind: session.SymbolFunction, Name: fn.Name()}, names.Function, fn.Span()})
	}
	for c := range file.Constants() {
		found = append(found, declaration{session.Symbol{Kind: session.SymbolConstant, Name: c.Name()}, names.Constant, c.Span()})
	}
	return found
}

func namespaceOf(name string) string {
	return strings.TrimSuffix(name[:len(name)-len(lexer.LastSegment(name))], token.TextNamespaceSeparator)
}

func base(path string) string { return strings.TrimSuffix(filepath.Base(path), phpExtension) }

// changed is the change of one file of the project.
type changed struct {
	*moves
	seen session.Inspection
	// own is the file if it moves itself.
	own   *source
	edits ast.TextEdits
	// imports are the use statements that were added, by what they import.
	imports map[string]bool
}

func (v *moves) file(path string, seen session.Inspection) (ast.TextEdits, error) {
	f := &changed{moves: v, seen: seen, own: v.from[path], imports: map[string]bool{}}
	if f.own != nil {
		if f.own.was != f.own.Namespace {
			f.write(f.own.at, f.own.Namespace)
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
	return f.edits.Sorted()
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

func (f *changed) write(at ast.Span, text string) {
	edit := ast.TextEdit{Span: at, Text: text}
	if !slices.Contains(f.edits, edit) {
		f.edits = append(f.edits, edit)
	}
}

// item changes a name that a use statement imports.
func (f *changed) item(use ast.Use, item ast.UseItem) {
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
			if item.Alias().IsNil() && f.keeps(of, written, to, item.Span().Start) {
				to += phpedit.Space + token.TextAs + phpedit.Space + lexer.LastSegment(written)
			}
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
	if item.Alias().IsNil() {
		if f.keeps(of, full, to, item.Span().Start) {
			alias = phpedit.Space + token.TextAs + phpedit.Space + lexer.LastSegment(full)
		}
	} else {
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

// keeps tells whether a use statement has to keep the word that it had for what is renamed, as
// the new one stands for something else there. Through are the words that ask, of which one that
// is asked again is free: they pass theirs on in a circle.
func (f *changed) keeps(of names.Symbol, was, to string, at uint32, through ...string) bool {
	last := lexer.LastSegment(to)
	if names.SameName(of, last, lexer.LastSegment(was)) {
		return false
	}
	if other, imported := f.seen.Names.Imported(of, last, at); imported {
		next, moved := f.renamed(of, other)
		if !moved || names.SameName(of, lexer.LastSegment(next), last) || f.aliased(of, last, other) {
			return true
		}
		if key := keyOf(of, other); !slices.Contains(through, key) {
			return f.keeps(of, other, next, at, append(through, key)...)
		}
		return false
	}
	local := prefixed(f.namespace(at), last)
	return !names.SameName(of, local, to) && f.declares(of, local)
}

// namespace gives that of a place once the files have moved.
func (f *changed) namespace(at uint32) string {
	if f.own != nil {
		return f.own.Namespace
	}
	return f.seen.Names.Namespace(at)
}

// name changes a name in the code or in a docblock that would no longer stand for the same.
func (f *changed) name(at ast.Span, text string, of names.Symbol, full string, fallback bool) {
	to, moved := f.renamed(of, full)
	namespace := f.namespace(at.Start)
	if !moved {
		if to = full; namespace == f.seen.Names.Namespace(at.Start) {
			return
		}
	}
	first, _, qualified := strings.Cut(text, token.TextNamespaceSeparator)
	if first == token.TextNone {
		if moved {
			f.write(at, token.TextNamespaceSeparator+to)
		}
		return
	}
	kind := of
	if qualified {
		kind = names.Class
	}
	_, imported := f.seen.Names.Imported(kind, first, at.Start)
	last := lexer.LastSegment(to)
	switch {
	case imported && qualified:
		if moved {
			f.write(at, token.TextNamespaceSeparator+to)
		}
	case imported:
		if moved && last != lexer.LastSegment(full) && names.SameName(of, first, lexer.LastSegment(full)) && !f.aliased(of, first, full) && !f.keeps(of, full, to, at.Start) {
			f.write(at, last)
		}
	case fallback && !fixes.Declared(f.in, of, full):
		if f.declares(of, prefixed(namespace, text)) {
			f.write(at, token.TextNamespaceSeparator+text)
		}
	case !moved && !fixes.Declared(f.in, of, full):
	case qualified:
		if !names.SameName(of, prefixed(namespace, text), to) {
			f.write(at, token.TextNamespaceSeparator+to)
		}
	case strings.EqualFold(namespaceOf(to), namespace):
		if text != last {
			f.write(at, last)
		}
	default:
		f.reach(at, of, to, namespace)
	}
}

// aliased tells whether a use statement gives a name another word that only looks the same.
func (f *changed) aliased(of names.Symbol, word, full string) bool {
	for _, use := range useStatements(f.seen.Tree.Program().Node()) {
		for _, item := range use.Items().All() {
			if !item.Alias().IsNil() && names.SameName(of, item.Alias().Span().Text(f.seen.Src), word) && names.SameName(of, lexer.LastSegment(item.Name().Span().Text(f.seen.Src)), lexer.LastSegment(full)) {
				return true
			}
		}
	}
	return false
}

// reach names something that is in another namespace than the code.
func (f *changed) reach(at ast.Span, of names.Symbol, full, namespace string) {
	last := lexer.LastSegment(full)
	if _, taken := f.seen.Names.Imported(of, last, at.Start); taken || f.declares(of, prefixed(namespace, last)) {
		f.write(at, token.TextNamespaceSeparator+full)
		return
	}
	if at.Text(f.seen.Src) != last {
		f.write(at, last)
	}
	if !f.imports[full] {
		f.imports[full] = true
		f.edits = append(f.edits, fixes.NewImporter(f.seen, at.Start).Import(of, full))
	}
}
