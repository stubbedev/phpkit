package session

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// SymbolOf names a member of a class, or a function if the class is the zero one.
func SymbolOf(class codex.ClassLike, m codex.Member) Symbol {
	if class == (codex.ClassLike{}) {
		return Symbol{Kind: SymbolFunction, Name: m.Name()}
	}
	return Symbol{Kind: memberSymbols[m.Kind()], Class: class.Name(), Name: m.Name()}
}

// SymbolCalled names what a call runs.
func SymbolCalled(by analyzer.Callee) Symbol {
	if by.Class == token.TextNone {
		return Symbol{Kind: SymbolFunction, Name: by.Name}
	}
	return Symbol{Kind: SymbolMethod, Class: by.Class, Name: by.Name}
}

// SymbolAround names the function or member whose declaration holds an offset of a file. There is
// none for code outside of them.
func SymbolAround(file *codex.File, offset uint32) (Symbol, bool) {
	class, m := file.Around(offset)
	if m == (codex.Member{}) {
		return Symbol{}, false
	}
	return SymbolOf(class, m), true
}

// Lookup finds the member that a symbol is, as an object of its class has it.
func (s Symbol) Lookup(in Declarations) (codex.Lookup, bool) {
	k, ok := in.Class(s.Class)
	if !ok || s.Class == token.TextNone {
		return codex.Lookup{}, false
	}
	return declares(k, s)
}

// Member finds the function or member that a symbol is.
func (s Symbol) Member(in Declarations) (codex.Member, bool) {
	if s.Kind == SymbolFunction {
		return in.Function(s.Name)
	}
	look, ok := s.Lookup(in)
	if !ok {
		return codex.Member{}, false
	}
	return look.Member(), true
}

// Whole gives the whole declaration of a symbol, of which Declaration gives the name. For a constant
// and a variable that is the name.
func (s *Session) Whole(of Symbol) (at Location, ok bool) {
	if at, ok = s.Declaration(of); ok {
		s.Read(func(in Declarations) { at = wholeOf(of, at, in) })
	}
	return at, ok
}

func wholeOf(of Symbol, at Location, in Declarations) Location {
	var whole ast.Span
	if of.Kind == SymbolClass {
		k, _ := in.Class(of.Name)
		whole = k.Decl().Span()
	} else if m, found := of.Member(in); found {
		whole = m.Span()
	}
	if whole.Covers(at.Span) && !at.Builtin() {
		at.Span = whole
	}
	return at
}

// Implementations gives the classes below one, or the methods with a body that run in place of one.
// There are none of anything else.
func (s Symbol) Implementations(in Declarations) (by []Symbol) {
	switch s.Kind {
	case SymbolClass:
		below, _ := in.Below(s.Name)
		for _, k := range below {
			by = append(by, Symbol{Kind: SymbolClass, Name: k.Name()})
		}
	case SymbolMethod:
		overrides, _ := in.Overrides(s.Class, symbols.Method, s.Name)
		for _, look := range overrides {
			if !look.Abstract() {
				by = append(by, SymbolOf(look.Declaring(), look.Member()))
			}
		}
	}
	return by
}

// Promised gives the declaration that a method is the last to override: that of the interface or
// class which asks for it first. Anything else is its own.
func (s Symbol) Promised(in Declarations) Symbol {
	look, ok := s.Lookup(in)
	if !ok || s.Kind != SymbolMethod {
		return s
	}
	for above := range look.Overridden() {
		s.Class = above.Declaring().Name()
	}
	return s
}
