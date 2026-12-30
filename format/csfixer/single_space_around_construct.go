package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var constructs = map[string]token.Kind{
	valueAbstract:        token.Abstract,
	valueAs:              token.As,
	valueAttribute:       tokens.AttributeClose,
	valueBreak:           token.Break,
	valueCase:            token.Case,
	valueCatch:           token.Catch,
	valueClass:           token.Class,
	valueClone:           token.Clone,
	valueComment:         token.Comment,
	valueConst:           token.Const,
	valueConstImport:     tokens.ConstImport,
	valueContinue:        token.Continue,
	valueDo:              token.Do,
	valueEcho:            token.Echo,
	valueElse:            token.Else,
	valueElseif:          token.ElseIf,
	valueEnum:            token.Enum,
	valueExtends:         token.Extends,
	valueFinal:           token.Final,
	valueFinally:         token.Finally,
	valueFor:             token.For,
	valueForeach:         token.Foreach,
	valueFunction:        token.Function,
	valueFunctionImport:  tokens.FunctionImport,
	valueGlobal:          token.Global,
	valueGoto:            token.Goto,
	valueIf:              token.If,
	valueImplements:      token.Implements,
	valueInclude:         token.Include,
	valueIncludeOnce:     token.IncludeOnce,
	valueInstanceof:      token.InstanceOf,
	valueInsteadof:       token.InsteadOf,
	valueInterface:       token.Interface,
	valueMatch:           token.Match,
	valueNamedArgument:   tokens.NamedArgumentColon,
	valueNamespace:       token.Namespace,
	valueNew:             token.New,
	valueOpenTagWithEcho: token.OpenTagWithEcho,
	valuePhpDoc:          token.DocComment,
	valuePhpOpen:         token.OpenTag,
	valuePrint:           token.Print,
	valuePrivate:         token.Private,
	valuePrivateSet:      token.PrivateSet,
	valueProtected:       token.Protected,
	valueProtectedSet:    token.ProtectedSet,
	valuePublic:          token.Public,
	valuePublicSet:       token.PublicSet,
	valueReadonly:        token.Readonly,
	valueRequire:         token.Require,
	valueRequireOnce:     token.RequireOnce,
	valueReturn:          token.Return,
	valueStatic:          token.Static,
	valueSwitch:          token.Switch,
	valueThrow:           token.Throw,
	valueTrait:           token.Trait,
	valueTry:             token.Try,
	valueTypeColon:       tokens.TypeColon,
	valueUse:             token.Use,
	valueUseLambda:       tokens.UseLambda,
	valueUseTrait:        tokens.UseTrait,
	valueVar:             token.Var,
	valueWhile:           token.While,
	valueYield:           token.Yield,
	valueYieldFrom:       token.YieldFrom,
}

// promotedKinds are the kinds that the modifiers of properties have for a constructor.
var promotedKinds = [...]struct{ of, promoted token.Kind }{
	{token.Public, tokens.PromotedPublic},
	{token.Protected, tokens.PromotedProtected},
	{token.Private, tokens.PromotedPrivate},
}

type singleSpaceAroundConstruct struct {
	onAny
	contain, preceded, followed tokens.Set
}

func newSingleSpaceAroundConstruct(o *options) fixer {
	every := slices.Sorted(maps.Keys(constructs))
	contain := []string{valueYieldFrom}
	return spacesAroundConstructs(
		o.texts(optionConstructsContainASingleSpace, contain, contain),
		o.texts(optionConstructsPrecededByASingleSpace, []string{valueAs, valueUseLambda},
			[]string{valueAs, valueElse, valueElseif, valueUseLambda}),
		o.texts(optionConstructsFollowedByASingleSpace, every, every),
	)
}

// newSingleSpaceAfterConstruct gives the rule by its older name, which knows no visibility for writing.
func newSingleSpaceAfterConstruct(o *options) fixer {
	allowed := slices.DeleteFunc(slices.Sorted(maps.Keys(constructs)), func(name string) bool {
		return tokens.SetScopes.Has(constructs[name])
	})
	otherwise := slices.DeleteFunc(slices.Clone(allowed), func(name string) bool { return name == valueTypeColon })
	return spacesAroundConstructs([]string{valueYieldFrom}, nil, o.texts(optionConstructs, otherwise, allowed))
}

func spacesAroundConstructs(contain, preceded, followed []string) singleSpaceAroundConstruct {
	r := singleSpaceAroundConstruct{
		contain:  constructKinds(contain),
		preceded: constructKinds(preceded),
		followed: constructKinds(followed),
	}
	for _, p := range promotedKinds {
		if r.followed.Has(p.of) {
			r.followed = r.followed.With(p.promoted)
		}
	}
	r.onAny = onAny(r.contain.Or(r.preceded).Or(r.followed))
	return r
}

func constructKinds(names []string) tokens.Set {
	var kinds tokens.Set
	for _, name := range names {
		kinds = kinds.With(constructs[name])
	}
	return kinds
}

func (r singleSpaceAroundConstruct) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if t := f.At(i); t.In(r.contain) {
			f.SetText(i, strings.Join(strings.Fields(t.Text), oneSpace))
		}
	}
	for i := f.Len() - 1; i > 0; i-- {
		if f.At(i).In(r.preceded) && !f.isAfterLineComment(i) {
			f.EnsureSpaceAt(i-1, 1, oneSpace)
		}
	}
	for i := f.Len() - 2; i >= 0; i-- {
		if f.At(i).In(r.followed) {
			f.spaceAfterConstruct(i)
		}
	}
}

func (f *file) isAfterLineComment(i int) bool {
	before := f.At(f.PrevNonSpace(i))
	return before.Is(token.Comment) && before.CommentStyle() != tokens.CommentBlock
}

var (
	closeUpAfterConstruct = tokens.SetOf(token.Comma, token.Colon, token.Semicolon, token.RightParen, tokens.ArrayBracketClose,
		tokens.DestructuringClose)
	afterStaticModifier = tokens.SetOf(token.Fn, token.Function, token.NamespaceSeparator, token.Identifier,
		token.Variable, tokens.ArrayTypeHint, tokens.NullableType)
)

func (f *file) spaceAfterConstruct(i int) {
	t, after := f.At(i), f.At(i+1)
	if after.In(closeUpAfterConstruct) {
		return
	}
	breaks := after.IsWhitespace() && after.HasNewline()
	switch t.Kind {
	case token.OpenTag:
		if after.Is(token.Whitespace) && !after.HasNewline() && !t.HasNewline() {
			f.Clear(i + 1)
		}
		return
	case token.Static:
		if !f.At(f.Next(i)).In(afterStaticModifier) {
			return
		}
	case token.Class:
		if f.At(f.Next(i)).Is(token.LeftParen) {
			return
		}
	case token.Clone:
		if after.Is(token.LeftParen) {
			return
		}
	case token.Extends, token.Implements:
		if f.hasAncestorsOnLines(i) {
			return
		}
	case token.Return:
		if breaks && f.returnsOverLines(i) {
			return
		}
	case token.Const:
		if f.hasConstantsOnLines(i) {
			return
		}
	case token.Comment, token.DocComment, tokens.AttributeClose:
		if breaks {
			return
		}
	}
	if breaks {
		beyond := f.At(i + 2)
		if beyond.In(annotationStarts) || beyond.IsComment() && strings.HasPrefix(beyond.Text, token.TextAttribute) {
			return
		}
	}
	f.EnsureSpaceAt(i+1, 0, oneSpace)
}

var annotationStarts = tokens.SetOf(token.Attribute, token.DocComment)

// returnsOverLines tells whether what is returned goes over a line after the one that it starts on.
func (f *file) returnsOverLines(i int) bool {
	level := 0
	for i += 2; i < f.Len()-1; i++ {
		t := f.At(i)
		switch {
		case t.HasNewline():
			return true
		case t.Is(token.LeftBrace):
			level++
		case t.Is(token.RightBrace):
			level--
		case level == 0 && t.In(statementEnds):
			return false
		}
	}
	return false
}

func (f *file) hasAncestorsOnLines(i int) bool {
	several := false
	for i++; f.Has(i) && !f.At(i).Is(token.LeftBrace); i++ {
		if f.At(i).Is(token.Comma) {
			several = true
		} else if several && f.At(i).HasNewline() {
			return true
		}
	}
	return false
}

func (f *file) hasConstantsOnLines(i int) bool {
	several, breaks := false, false
	for f.Has(i) && !f.At(i).In(statementEnds) {
		i++
		t := f.At(i)
		breaks = breaks || t.HasNewline()
		several = several || t.Is(token.Comma)
		if t.OpensBlock() {
			i = f.BlockEnd(i)
		}
	}
	return several && breaks
}
