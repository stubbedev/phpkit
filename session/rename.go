package session

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Renaming is what gives symbols another name. Edits are by the path of the file. Moves
// gives the new path of each file that is named after a class. Unsure are the uses that do
// not write the name or may be of something else, for somebody to look at, and those that
// make it a key of an array, as compact() does, which others may read.
type Renaming struct {
	Edits  map[string]ast.TextEdits
	Moves  map[string]string
	Unsure []Reference
}

const (
	declaresClass         = "<?php class %s {}"
	declaresFunction      = "<?php function %s() {}"
	declaresConstant      = "<?php const %s = 1;"
	declaresMethod        = "<?php trait A { function %s() {} }"
	declaresProperty      = "<?php class A { public $%s; }"
	declaresClassConstant = "<?php class A { const %s = 1; }"
	declaresVariable      = "<?php function a($%s) {}"
)

var declarationTexts = [symbolKinds]string{
	SymbolClass: declaresClass, SymbolFunction: declaresFunction, SymbolConstant: declaresConstant, SymbolMethod: declaresMethod,
	SymbolProperty: declaresProperty, SymbolClassConstant: declaresClassConstant, SymbolVariable: declaresVariable,
}

// allows tells whether PHP takes the name in a declaration of the kind.
func (k SymbolKind) allows(name string, version token.Version) bool {
	if !lexer.IsLabel(name) || k == SymbolVariable && (name == token.TextThis || token.IsSuperglobal(name)) {
		return false
	}
	src := fmt.Sprintf(declarationTexts[k], name)
	clean := false
	err := parser.Inspect(src, version, func(tree *ast.File) { clean = tree.Err(token.TextNone, src) == nil })
	return err == nil && clean
}

// magic tells of the names that PHP keeps for the methods it calls by itself.
func magic(method string) bool { return strings.HasPrefix(method, token.TextMagicPrefix) }

// Rename finds what to change for symbols to have another name, which is without $ and
// namespace. It changes nothing by itself. Search tells where it looks: all Edits are found by
// SearchNaming, and Unsure is of the files looked into. The error is ErrNoName, ErrNameTaken,
// ErrNotOurs or that of ctx.
func (s *Session) Rename(ctx context.Context, in Search, name string, of ...Symbol) (Renaming, error) {
	for _, sym := range of {
		if !sym.Kind.allows(name, s.version) || sym.Kind == SymbolMethod && (magic(sym.Name) || magic(name)) {
			return Renaming{}, fmt.Errorf(errRename, sym.Name, name, ErrNoName)
		}
	}
	search, found, err := s.search(ctx, in, of)
	if err != nil {
		return Renaming{}, err
	}
	out := Renaming{Edits: map[string]ast.TextEdits{}, Moves: map[string]string{}}
	for _, r := range found {
		if r.Kind == ReferenceDeclares || r.Kind == ReferenceNames {
			out.Edits[r.Path] = append(out.Edits[r.Path], ast.TextEdit{Span: r.Span, Text: r.writing(name)})
		}
		if r.Kind != ReferenceDeclares && (r.Kind != ReferenceNames || r.Key) {
			out.Unsure = append(out.Unsure, r)
		}
	}
	for _, sym := range search.of {
		if err := s.renames(sym, name, search, out); err != nil {
			return Renaming{}, fmt.Errorf(errRename, sym.Name, name, err)
		}
	}
	return out, nil
}

// RenameAt is Rename for what the name at an offset of a file stands for, which gets the name written
// there instead: where a template writes title for getTitle(), "heading" makes that getHeading(). A name
// of a kind that is known only within templates gets another one in all of them, and where one has
// another name for it, that gets the new one.
func (s *Session) RenameAt(ctx context.Context, in Search, path string, offset uint32, name string) (Renaming, error) {
	if within, ok, err := s.renameWithinAt(ctx, path, offset, name); ok || err != nil {
		return within, err
	}
	of, err := s.SymbolsAt(path, offset)
	if err != nil {
		return Renaming{}, err
	}
	seen, err := s.Inspect(path)
	if err != nil {
		return Renaming{}, err
	}
	if seen.Tree.Template != nil {
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			if at, written := writtenName(n, seen.Src); at.Start <= offset && offset < at.End && len(of) > 0 {
				if prefix := leftOut(n, of[0].Name, written); prefix != token.TextNone {
					name = analyzer.Reading{Kind: analyzer.ReadMethod, Prefix: prefix}.Full(name)
					return false
				}
			}
			return true
		})
	}
	return s.Rename(ctx, in, name, of...)
}

func (s *Session) renames(of Symbol, name string, search *referenceSearch, out Renaming) (err error) {
	if of.Kind == SymbolVariable {
		return s.variableRenames(of, name)
	}
	s.Read(func(in Declarations) {
		if of.Class != token.TextNone || of.Kind == SymbolFunction {
			for at := range search.members {
				if !s.analysed(at.Path) {
					err = ErrNotOurs
					return
				}
			}
		}
		if of.Class != token.TextNone {
			err = memberRenames(of, name, search, in)
			return
		}
		renamed := of
		renamed.Name = strings.TrimSuffix(of.Name, lexer.LastSegment(of.Name)) + name
		at, _ := declaredIn(of, in)
		if !s.analysed(at.Path) {
			err = ErrNotOurs
			return
		}
		if other, taken := declaredIn(renamed, in); taken && other != at {
			err = takenAt(other.Path)
			return
		}
		if err = s.meansElse(renamed, of, out); err != nil || of.Kind != SymbolClass {
			return
		}
		dir, file := filepath.Split(at.Path)
		if ext := filepath.Ext(file); strings.TrimSuffix(file, ext) == lexer.LastSegment(of.Name) {
			out.Moves[at.Path] = dir + name + ext
		}
	})
	return err
}

func takenAt(where string) error { return fmt.Errorf(errRenameAt, ErrNameTaken, where) }

// memberRenames looks for the name among the members of all classes that have the one to
// rename.
func memberRenames(of Symbol, name string, search *referenceSearch, in Declarations) error {
	other := of
	other.Name = name
	for _, class := range slices.Sorted(maps.Keys(search.families)) {
		k, _ := in.Class(class)
		look, taken := declares(k, other)
		if taken && !search.members[memberAt(look.Member())] && !hidden(look, k) {
			return takenAt(class + token.TextDoubleColon + look.Member().Name())
		}
	}
	return nil
}

// hidden tells of a private member of a parent, beside which the class can have its own.
func hidden(look codex.Lookup, in codex.Class) bool {
	declaring := look.Declaring()
	return look.Visibility() == symbols.Private && declaring != in.Decl() && declaring.Kind() != symbols.Trait
}

// meansElse looks for a file in which the new name stands for something else: where the file
// is changed under an import or as the name of another symbol, and in any where PHP takes the
// global function or constant only as long as the namespace has none, which writes the new name.
func (s *Session) meansElse(renamed, was Symbol, out Renaming) error {
	short := Symbol{Kind: renamed.Kind, Name: lexer.LastSegment(renamed.Name)}
	paths := slices.Sorted(maps.Keys(out.Edits))
	if renamed.Kind != SymbolClass {
		var written nameWritten
		written.add(short.Kind, short.Name)
		paths = s.having(s.sorted(), func(f *file, text string) bool { return len(out.Edits[f.path]) > 0 || written.in(text) })
	}
	taken := make([]bool, len(paths))
	parallel.For(len(paths), 1, func(int) func(int) {
		return func(i int) {
			f, err := s.file(paths[i])
			taken[i] = err == nil && f.meansElse(renamed, was, short, out.Edits[paths[i]])
		}
	})
	if at := slices.Index(taken, true); at >= 0 {
		return takenAt(paths[at])
	}
	return nil
}

func (f *file) meansElse(renamed, was, short Symbol, edits ast.TextEdits) bool {
	tree, resolved := f.read()
	src := f.body.text()
	for id, r := range resolved.All() {
		if namedSymbols[r.Symbol] != renamed.Kind || r.Role != names.Reference {
			continue
		}
		if r.Fallback && renamed.sameName(r.Name) {
			return true
		}
		first, _, _ := strings.Cut(tree.Node(id).Span().Text(src), token.TextNamespaceSeparator)
		if len(edits) > 0 && !was.sameName(r.Name) && short.sameName(first) {
			return true
		}
	}
	return slices.ContainsFunc(edits, func(edit ast.TextEdit) bool {
		target, ok := resolved.Imported(resolvedSymbols[renamed.Kind], short.Name, edit.Span.Start)
		return ok && !was.sameName(target)
	})
}

var resolvedSymbols = map[SymbolKind]names.Symbol{SymbolClass: names.Class, SymbolFunction: names.Function, SymbolConstant: names.Constant}

// variableRenames looks for a variable of the new name in the code that has the one to rename,
// and among those of closures in it and around it that would then be the same.
func (s *Session) variableRenames(of Symbol, name string) error {
	seen, err := s.InspectUses(of.Scope.Path)
	if err != nil {
		return err
	}
	places := variablesOf(seen)
	for _, p := range places {
		if p.name != name {
			continue
		}
		meets := p.scope == of.Scope.Span || p.scope.Covers(of.Scope.Span) && of.Scope.Span.Covers(p.at) ||
			slices.ContainsFunc(places, func(own variablePlace) bool {
				return own.symbol(of.Scope.Path) == of && of.Scope.Span.Covers(p.scope) && p.scope.Covers(own.at)
			})
		if meets {
			return takenAt(of.Scope.Path)
		}
	}
	return nil
}
