// Package search finds what a project declares by a part of its name, as somebody types it.
package search

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/signature"
	"github.com/stubbedev/phpkit/token"
)

// Fit tells how a name fits what is typed, the best first. Case is no matter.
type Fit uint8

const (
	// FitWhole is of a name without its namespace that is what is typed, and of any if that is nothing.
	FitWhole Fit = iota
	FitStart
	FitPart
	// FitNamespace is of what only the name with its namespace has.
	FitNamespace
	// FitLetters is of a name that has the letters in their order, with others between them.
	FitLetters
	fits
)

const (
	textFitWhole     = "whole"
	textFitStart     = "start"
	textFitPart      = "part"
	textFitNamespace = "namespace"
	textFitLetters   = "letters"
)

var fitTexts = [fits]string{FitWhole: textFitWhole, FitStart: textFitStart, FitPart: textFitPart, FitNamespace: textFitNamespace, FitLetters: textFitLetters}

func (f Fit) String() string { return fitTexts[f] }

// Query is what is typed.
type Query struct{ lower string }

func For(typed string) Query { return Query{strings.ToLower(typed)} }

// Fits tells whether a full name is one that is looked for, and how well it fits.
func (q Query) Fits(name string) (Fit, bool) {
	name = strings.ToLower(name)
	short := lexer.LastSegment(name)
	switch {
	case q.lower == token.TextNone || short == q.lower:
		return FitWhole, true
	case strings.HasPrefix(short, q.lower):
		return FitStart, true
	case strings.Contains(short, q.lower):
		return FitPart, true
	case strings.Contains(name, q.lower):
		return FitNamespace, true
	}
	at := 0
	for i := 0; i < len(short) && at < len(q.lower); i++ {
		if short[i] == q.lower[at] {
			at++
		}
	}
	return FitLetters, at == len(q.lower)
}

// Found is a declaration that fits, with the file that it is in.
type Found struct {
	session.Symbol
	Path string
	Kind signature.Kind
	Fit  Fit
}

// Compare orders the best first: by how they fit, then the shorter names, and else by name and place.
func (f Found) Compare(other Found) int {
	return cmp.Or(
		cmp.Compare(f.Fit, other.Fit), cmp.Compare(len(f.Name), len(other.Name)), cmp.Compare(f.Name, other.Name),
		cmp.Compare(f.Class, other.Class), cmp.Compare(f.Path, other.Path),
	)
}

// Declarations gives what the files of a project declare that fits, the best first. The members of
// classes are looked at in the files that members is true for, and only when something is typed.
// What PHP itself declares is left out. It ends early with ctx.
func Declarations(ctx context.Context, in session.Declarations, q Query, members func(path string) bool) (found []Found) {
	for file := range in.Files() {
		path := file.Path()
		if ctx.Err() != nil {
			break
		}
		if (session.Location{Path: path}).Builtin() {
			continue
		}
		add := func(of session.Symbol, kind signature.Kind) {
			if fit, ok := q.Fits(of.Name); ok {
				found = append(found, Found{Symbol: of, Path: path, Kind: kind, Fit: fit})
			}
		}
		within := q.lower != token.TextNone && members(path)
		for k := range file.Classes() {
			if _, _, anonymous := codex.ParseAnonymousClassName(k.Name()); anonymous {
				continue
			}
			add(session.Symbol{Kind: session.SymbolClass, Name: k.Name()}, signature.OfClass(k.Kind()))
			if !within {
				continue
			}
			for m := range k.Members(codex.Unnoted{}) {
				add(session.SymbolOf(k, m), signature.OfMember(m.Kind(), m.Name()))
			}
		}
		for f := range file.Functions() {
			add(session.SymbolOf(codex.ClassLike{}, f), signature.Function)
		}
		for c := range file.Constants() {
			add(session.Symbol{Kind: session.SymbolConstant, Name: c.Name()}, signature.Constant)
		}
	}
	slices.SortStableFunc(found, Found.Compare)
	return found
}
