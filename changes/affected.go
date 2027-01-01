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
	var readers []readersOf
	s.Read(func(in session.Declarations) {
		for i, c := range changed {
			for _, of := range slices.Compact([]session.Symbol{c.Before.Symbol, c.After.Symbol}) {
				a.below(in, of, i, c)
				if constant(of) {
					readers = append(readers, readersOf{i, []session.Symbol{of}})
				}
			}
		}
	})
	if err := a.reads(ctx, readers); err != nil {
		return nil, err
	}
	now := make(map[session.Code]struct{}, len(changed))
	for _, c := range changed {
		now[c.After.Code] = struct{}{}
	}
	a.found = slices.DeleteFunc(a.found, func(e Effect) bool {
		_, changes := now[e.Code]
		return changes
	})
	slices.SortFunc(a.found, func(x, y Effect) int {
		return cmp.Or(cmp.Compare(x.Of, y.Of), cmp.Compare(x.Path, y.Path), cmp.Compare(x.Symbol.Class, y.Symbol.Class),
			cmp.Compare(x.Symbol.Kind, y.Symbol.Kind), cmp.Compare(x.Symbol.Name, y.Symbol.Name), cmp.Compare(x.Taking, y.Taking))
	})
	return a.found, nil
}

type affected struct {
	s     *session.Session
	found []Effect
	seen  map[Effect]struct{}
}

// add tells whether the effect is new.
func (a *affected) add(of int, code session.Code, taking Taking) bool {
	e := Effect{Code: code, Of: of, Taking: taking}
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
func (a *affected) below(in session.Declarations, of session.Symbol, change int, c Change) {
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
			a.add(change, session.Code{Symbol: session.Symbol{Kind: session.SymbolClass, Name: below.Name()}, Path: path}, Inherits)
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
				a.add(change, code, Inherits)
			case token.EqualFoldASCII(look.Declaring().Name(), k.Name()) && (c.Added() || c.Removed() || c.Parts != Body):
				a.add(change, code, Overrides)
			}
		}
	}
}

func constant(of session.Symbol) bool {
	return of.Kind == session.SymbolConstant || of.Kind == session.SymbolClassConstant
}

// readersOf is what has to be looked for of a change next: what reads any of the constants.
type readersOf struct {
	change    int
	constants []session.Symbol
}

// reads adds what has a constant in it, and what reads those that are made of it. Each round of it searches once for the
// constants of all changes that were not searched for before.
func (a *affected) reads(ctx context.Context, next []readersOf) error {
	known := map[session.Symbol][]session.Reference{}
	for len(next) > 0 {
		var asked []session.Symbol
		for _, r := range next {
			for _, of := range r.constants {
				if _, before := known[of]; !before {
					known[of] = nil
					asked = append(asked, of)
				}
			}
		}
		if len(asked) > 0 {
			found, err := a.s.ReferencesEach(ctx, session.SearchEvery, asked...)
			if err != nil {
				return err
			}
			for i, of := range asked {
				known[of] = found[i]
			}
		}
		next = a.readBy(next, known)
	}
	return nil
}

// readBy adds what reads the constants, and gives what is to be looked for in turn.
func (a *affected) readBy(readers []readersOf, known map[session.Symbol][]session.Reference) (next []readersOf) {
	a.s.Read(func(in session.Declarations) {
		files := map[string]*codex.File{}
		for f := range in.Files() {
			files[f.Path()] = f
		}
		for _, r := range readers {
			var made []session.Symbol
			for _, use := range usesOf(r.constants, known) {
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
				if a.add(r.change, code, taking) && taking == Reads && constant(code.Symbol) {
					made = append(made, code.Symbol)
				}
			}
			if len(made) > 0 {
				next = append(next, readersOf{r.change, made})
			}
		}
	})
	return next
}

// usesOf gives the references to any of some constants, each place once: as the one that is surest there.
func usesOf(constants []session.Symbol, known map[session.Symbol][]session.Reference) (uses []session.Reference) {
	for _, of := range constants {
		uses = append(uses, known[of]...)
	}
	slices.SortStableFunc(uses, func(x, y session.Reference) int {
		return cmp.Or(cmp.Compare(x.Path, y.Path), cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(x.Span.End, y.Span.End), cmp.Compare(x.Kind, y.Kind))
	})
	return slices.CompactFunc(uses, func(x, y session.Reference) bool { return x.Path == y.Path && x.Span == y.Span })
}
