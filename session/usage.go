package session

import (
	"cmp"
	"context"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// usage answers what uses what, from edges that are all there.
type usage struct {
	graphEdges
	// into are the edges the other way around.
	into *inwardEdges
	// below are the members of the classes that were asked for with all below them.
	below map[string]map[Symbol]bool
	// declaring lends the declarations of the project.
	declaring func(use func(Declarations))
}

// callers gives what uses some code, as far as the limit lets it.
func (u *usage) callers(ctx context.Context, limit Limit, of []Code) (Callers, error) {
	w, err := u.toward(ctx, limit, of)
	if err != nil {
		return Callers{}, err
	}
	return Callers{Steps: w.steps, at: w.at, u: u}, nil
}

// mayHold tells whether an object of the class that a computed name is of, or of one that extends
// it, may have a member.
func (u *usage) mayHold(use analyzer.Use, of Symbol) bool {
	if use.Why != analyzer.UnknownName || use.Class == token.TextNone {
		return true
	}
	if of.Class == token.TextNone {
		return !u.declares(use.Class)
	}
	if members, read := u.below[use.Class]; read {
		return members == nil || members[of]
	}
	var has, known bool
	u.declaring(func(in Declarations) {
		if has, known = mayHave(in, use.Class, of); known {
			return
		}
		members := membersBelow(in, use.Class)
		u.below[use.Class], has = members, members == nil || members[of]
	})
	return has
}

func (u *usage) declares(class string) (is bool) {
	u.declaring(func(in Declarations) { _, is = in.Class(class) })
	return is
}

// fewHeirs are so few classes below the one that declares a member that each is looked at.
const fewHeirs = 64

// mayHave tells whether a class or one below it has a member as it is declared, or that finding that out takes to go
// through all that is below the class.
func mayHave(in Declarations, class string, of Symbol) (may, known bool) {
	has := func(k codex.Class) bool {
		look, ok := declares(k, of)
		return ok && SymbolOf(look.Declaring(), look.Member()) == of
	}
	k, ok := in.Class(class)
	if !ok || has(k) {
		return true, true
	}
	declaring, ok := in.Class(of.Class)
	if !ok || !has(declaring) {
		return false, true
	}
	if declaring.Extends(k.Name()) {
		return true, true
	}
	if declaring.Decl().Kind() == symbols.Trait {
		return false, false
	}
	heirs, _ := in.Subtypes(of.Class)
	if len(heirs) > fewHeirs {
		return false, false
	}
	return slices.ContainsFunc(heirs, func(heir codex.Class) bool { return heir.Extends(k.Name()) && has(heir) }), true
}

// mayUse gives the uses of what is not all known that may be of a symbol, by file and in the order of its code.
func (u *usage) mayUse(of Symbol) []edgeID {
	open := slices.Collect(u.into.openTo(func(use analyzer.Use) bool { return u.mayBe(use, of) }))
	for _, name := range namesFor(of) {
		open = slices.AppendSeq(open, u.namedUses(name, of))
	}
	slices.SortFunc(open, func(x, y edgeID) int {
		return cmp.Or(cmp.Compare(u.codes.path(u.edges.at(x).from), u.codes.path(u.edges.at(y).from)), cmp.Compare(x, y))
	})
	return open
}

func (u *usage) namedUses(name string, of Symbol) iter.Seq[edgeID] {
	return func(yield func(edgeID) bool) {
		for id := range u.into.openOf(name) {
			if u.mayBe(u.uses.all[u.edges.at(id).to], of) && !yield(id) {
				return
			}
		}
	}
}

func (u *usage) mayBe(use analyzer.Use, of Symbol) bool {
	return mayLeadTo(use, of) && u.mayHold(use, of)
}

// declared gives code as the project declares it, with its file, or as it is where nothing does.
func (u *usage) declared(code Code) Code {
	if code.Symbol == (Symbol{}) {
		return code
	}
	u.declaring(func(in Declarations) {
		if code.Symbol.Class != token.TextNone {
			if k, ok := in.Class(code.Symbol.Class); ok {
				if look, ok := declares(k, code.Symbol); ok {
					code = codeOfMember(look.Declaring(), look.Member())
				}
			}
			return
		}
		switch code.Symbol.Kind {
		case SymbolClass:
			if k, ok := in.Class(code.Symbol.Name); ok {
				code = Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()}
			}
		case SymbolFunction:
			if fn, ok := in.Function(code.Symbol.Name); ok {
				code = codeOfMember(codex.ClassLike{}, fn)
			}
		case SymbolConstant:
			if constant, ok := in.Constant(code.Symbol.Name); ok {
				code = Code{Symbol: Symbol{Kind: SymbolConstant, Name: constant.Name()}, Path: constant.File().Path()}
			}
		}
	})
	return code
}

func (u *usage) toward(ctx context.Context, limit Limit, of []Code) (toward, error) {
	w := toward{u: u, limit: limit, at: map[Code]int{}, fans: map[uint32]Certainty{}}
	for _, code := range of {
		w.reach(u.declared(code), 0, Certain)
	}
	w.asked = len(w.steps)
	var round []int
	for len(w.next) > 0 {
		round, w.next = w.next, round[:0]
		slices.SortFunc(round, func(x, y int) int { return w.steps[x].compare(w.steps[y]) })
		for _, i := range round {
			if ctx.Err() != nil {
				return w, ctx.Err()
			}
			w.follow(i)
		}
	}
	w.arrange()
	return w, nil
}

// In gives all code that a file declares, the code of the file first.
func (u *usage) In(path string) (code []Code) {
	u.declaring(func(in Declarations) {
		var file *codex.File
		for f := range in.Files() {
			if f.Path() == path {
				file = f
			}
		}
		code = codeIn(path, file)
	})
	return code
}
