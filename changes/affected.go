package changes

import (
	"cmp"
	"context"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Taking is how a member takes from another.
type Taking uint8

const (
	// Inherits is of a class below one that changed, and of a member that such a class has from it
	// or from a trait.
	Inherits Taking = iota
	// Overrides is of a member that a class declares in place of one that changed, or as an
	// interface asks for.
	Overrides
	// Reads is of code with a constant or a case of an enum in it that changed, or another one that is
	// made of such a one.
	Reads
	// MayRead is of code of which only the name says that it reads one.
	MayRead
	takings
)

const (
	textInherits  = "inherits"
	textOverrides = "overrides"
	textReads     = "reads"
	textMayRead   = "may read"
)

var takingTexts = [takings]string{Inherits: textInherits, Overrides: textOverrides, Reads: textReads, MayRead: textMayRead}

func (t Taking) String() string { return takingTexts[t] }

// Effect is something that may do another thing since the change at the place Of among them,
// though its own code is the same. A member that is inherited has the class that has it as the Class
// of its Symbol, and the file of that as its Path.
type Effect struct {
	session.Code
	Of     int
	Taking Taking
}

// Affected gives what takes from the members that changed, by the project of a session: the classes
// below a class and the members that they have from it, those that override one whose signature
// changed, and what reads a constant. The session has one version of the files, and what took from a
// member only before the change is found by one with the files from then. What calls a member is
// for session.Graph.To. The error is that of ctx, which ends the search.
func Affected(ctx context.Context, s *session.Session, changed []Change) ([]Effect, error) {
	a := affected{s: s, seen: map[Effect]struct{}{}}
	for i, c := range changed {
		a.of = i
		for _, of := range slices.Compact([]session.Symbol{c.Before.Symbol, c.After.Symbol}) {
			s.Read(func(in session.Declarations) { a.below(in, of, c) })
			if err := a.reads(ctx, of); err != nil {
				return nil, err
			}
		}
	}
	changes := func(e Effect) bool {
		return slices.ContainsFunc(changed, func(c Change) bool { return c.After.Code == e.Code })
	}
	a.found = slices.DeleteFunc(a.found, changes)
	slices.SortFunc(a.found, func(x, y Effect) int {
		return cmp.Or(cmp.Compare(x.Of, y.Of), cmp.Compare(x.Path, y.Path), cmp.Compare(x.Symbol.Class, y.Symbol.Class),
			cmp.Compare(x.Symbol.Kind, y.Symbol.Kind), cmp.Compare(x.Symbol.Name, y.Symbol.Name), cmp.Compare(x.Taking, y.Taking))
	})
	return a.found, nil
}

type affected struct {
	s     *session.Session
	of    int
	found []Effect
	seen  map[Effect]struct{}
}

// add tells whether the effect is new.
func (a *affected) add(code session.Code, taking Taking) bool {
	e := Effect{Code: code, Of: a.of, Taking: taking}
	if _, twice := a.seen[e]; twice {
		return false
	}
	a.seen[e] = struct{}{}
	a.found = append(a.found, e)
	return true
}

var memberKinds = map[session.SymbolKind][]symbols.MemberKind{
	session.SymbolMethod: {symbols.Method}, session.SymbolProperty: {symbols.Property}, session.SymbolClassConstant: {symbols.Constant, symbols.Case},
}

// below adds the classes below the one that changed or whose member did.
func (a *affected) below(in session.Declarations, of session.Symbol, c Change) {
	class := of.Class
	if of.Kind == session.SymbolClass {
		class = of.Name
	}
	if class == token.TextNone {
		return
	}
	classes, _ := in.Below(class)
	for _, below := range classes {
		path := below.File().Path()
		if of.Kind == session.SymbolClass {
			a.add(session.Code{Symbol: session.Symbol{Kind: session.SymbolClass, Name: below.Name()}, Path: path}, Inherits)
			continue
		}
		k, ok := in.Class(below.Name())
		if !ok {
			continue
		}
		for _, kind := range memberKinds[of.Kind] {
			look, ok := k.Member(kind, of.Name)
			if !ok {
				continue
			}
			code := session.Code{Symbol: session.Symbol{Kind: of.Kind, Class: k.Name(), Name: look.Name()}, Path: path}
			switch {
			case token.EqualFoldASCII(look.Declaring().Name(), class):
				a.add(code, Inherits)
			case token.EqualFoldASCII(look.Declaring().Name(), k.Name()) && (c.Added() || c.Removed() || c.Parts != Body):
				a.add(code, Overrides)
			}
		}
	}
}

// reads adds what has a constant in it, and what reads those that are made of it.
func (a *affected) reads(ctx context.Context, of session.Symbol) error {
	next := []session.Symbol{of}
	for len(next) > 0 {
		constants := slices.DeleteFunc(next, func(s session.Symbol) bool {
			return s.Kind != session.SymbolConstant && s.Kind != session.SymbolClassConstant
		})
		next = nil
		if len(constants) == 0 {
			break
		}
		uses, err := a.s.References(ctx, session.SearchEvery, constants...)
		if err != nil {
			return err
		}
		a.s.Read(func(in session.Declarations) {
			files := map[string]*codex.File{}
			for f := range in.Files() {
				files[f.Path()] = f
			}
			for _, use := range uses {
				if use.Kind == session.ReferenceDeclares {
					continue
				}
				taking := Reads
				if use.Kind == session.ReferenceMayName {
					taking = MayRead
				}
				code := session.Code{Path: use.Path}
				if f, ok := files[use.Path]; ok {
					code = session.CodeAt(f, use.Span.Start)
				}
				if a.add(code, taking) && taking == Reads {
					next = append(next, code.Symbol)
				}
			}
		})
	}
	return nil
}
