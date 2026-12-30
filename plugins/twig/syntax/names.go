package syntax

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	variableSelf  = "_self"
	functionBlock = "block"
	paramName     = "name"
	paramTemplate = "template"
)

// Parts reads a template for its macros and blocks, and for those that it uses: the template first, and
// then the bodies of its embeds.
func Parts(src string, own Additions) []naming.Part {
	r := reader{src: src, own: own, parts: make([]naming.Part, 1)}
	r.read()
	return r.parts
}

// imported is a name for a macro, or for the template that has some.
type imported struct {
	alias string
	from  origin
	// macro is the one that the name is of, or none for a template.
	macro string
}

// origin is the template that macros are of, or none for the one that is read. It is not known if that
// is computed.
type origin struct {
	template string
	known    bool
}

// scope tells which part is read, and which of the imports are seen there: those from local on, and in a
// block or a macro those of its part too, from outer to inner.
type scope struct {
	part, outer, inner, local int
	nested                    bool
}

// enter begins a block or a macro.
func (r *reader) enter() {
	r.around = append(r.around, r.scope)
	if !r.scope.nested {
		r.scope.inner, r.scope.nested = len(r.imports), true
	}
	r.scope.local = len(r.imports)
}

// embed begins a part that sees no import from around it.
func (r *reader) embed(tag []lexer.Token) {
	var parent string
	if len(tag) > 0 {
		first, _ := single(tag)
		parent, _, _ = r.textIn(first)
	}
	r.partOf(parent)
}

// partOf begins one that extends any of some templates.
func (r *reader) partOf(templates ...string) {
	r.around = append(r.around, r.scope)
	at := len(r.imports)
	r.scope = scope{part: r.scope.part, outer: at, inner: at, local: at}
	if r.parts != nil {
		r.scope.part = len(r.parts)
		r.parts = append(r.parts, naming.Part{})
	}
	for _, template := range templates {
		r.inherits(template)
	}
}

func (r *reader) exit() {
	last := len(r.around) - 1
	if last < 0 {
		return
	}
	r.imports = r.imports[:r.scope.local]
	r.scope, r.around = r.around[last], r.around[:last]
}

func (r *reader) importedAs(alias string, macro bool) (imported, bool) {
	for _, seen := range [...][]imported{r.imports[r.scope.local:], r.imports[r.scope.outer:r.scope.inner]} {
		for _, one := range slices.Backward(seen) {
			if one.alias == alias && (one.macro != token.TextNone) == macro {
				return one, true
			}
		}
	}
	return imported{}, false
}

func (r *reader) gives(kind naming.Kind, l lexeme) {
	if r.parts != nil {
		part := &r.parts[r.scope.part]
		part.Given = append(part.Given, naming.GivenWithin{Kind: kind, Text: r.textOf(l), At: l.span()})
	}
}

func (r *reader) uses(kind naming.Kind, text string, at ast.Span, of origin) {
	if r.parts != nil && of.known {
		part := &r.parts[r.scope.part]
		part.Used = append(part.Used, naming.UsedWithin{Kind: kind, Text: text, At: at, Template: of.template})
	}
}

func (r *reader) inherits(template string) {
	if r.parts != nil && template != token.TextNone {
		part := &r.parts[r.scope.part]
		part.Inherits = append(part.Inherits, naming.Inherited{Kind: naming.Block, Template: template}, naming.Inherited{Kind: naming.Macro, Template: template})
	}
}

func (l lexeme) span() ast.Span { return ast.Span{Start: uint32(l.from), End: uint32(l.to)} }

// awaited is where a name would be written that is missing behind a word or a mark.
func (r *reader) awaited(behind int) ast.Span {
	if behind < len(r.src) && r.src[behind] == token.CharSpace {
		behind++
	}
	return ast.Span{Start: uint32(behind), End: uint32(behind)}
}

// textIn gives the string that a token without expressions in it is, and where its text is.
func (r *reader) textIn(t lexer.Token) (string, ast.Span, bool) {
	if t.Kind != token.ConstantString {
		return token.TextNone, ast.Span{}, false
	}
	text, ok := lexer.Unquote(r.src[t.Start:t.End])
	return text, ast.Span{Start: t.Start + 1, End: t.End - 1}, ok
}

// templateNamed reads the expression that names a template.
func (r *reader) templateNamed() origin {
	begin := len(r.tokens)
	r.expression(bindsLowest)
	if len(r.tokens) != begin+1 {
		return origin{}
	}
	only := r.tokens[begin]
	if only.Kind == token.Variable && r.src[only.Start:only.End] == variableSelf {
		return origin{known: true}
	}
	name, _, known := r.textIn(only)
	return origin{name, known && name != token.TextNone}
}

// inheritsAny takes each string of an expression for a template that it may give.
func (r *reader) inheritsAny(expression []lexer.Token) {
	if r.parts == nil {
		return
	}
	for _, t := range expression {
		if name, _, ok := r.textIn(t); ok {
			r.inherits(name)
		}
	}
}

// importing reads the arguments of a tag that gives a template with macros a name.
func (r *reader) importing() {
	from := r.templateNamed()
	if !r.is(wordAs) {
		return
	}
	r.pos = r.peek().to
	if alias := r.peek(); alias.form == formName {
		r.imply(token.Comma)
		r.takeText(alias)
		r.imports = append(r.imports, imported{alias: r.textOf(alias), from: from})
	}
}

// renamed reads names of a kind with those that they get, between which there are commas.
func (r *reader) renamed(kind naming.Kind, from origin, renamed func(name, as lexeme)) {
	behind := r.peek()
	r.pos = behind.to
	r.imply(token.Comma)
	for {
		name := r.peek()
		if name.form != formName {
			r.uses(kind, token.TextNone, r.awaited(behind.to), from)
			return
		}
		r.takeText(name)
		r.uses(kind, r.textOf(name), name.span(), from)
		as := name
		if r.is(wordAs) {
			r.pos = r.peek().to
			if as = r.peek(); as.form != formName {
				return
			}
			r.imply(token.Comma)
			r.takeText(as)
		}
		renamed(name, as)
		if behind = r.peek(); !r.accept(formComma) {
			return
		}
	}
}

func (r *reader) importingMacros() {
	from := r.templateNamed()
	if !r.is(wordImport) {
		return
	}
	r.renamed(naming.Macro, from, func(name, as lexeme) {
		if name != as {
			r.uses(naming.Macro, r.textOf(name), as.span(), from)
		}
		r.imports = append(r.imports, imported{alias: r.textOf(as), from: from, macro: r.textOf(name)})
	})
}

// using reads the arguments of a tag that takes over the blocks of a template, some by other names.
func (r *reader) using() {
	from := r.templateNamed()
	var except []string
	if r.is(wordWith) {
		r.renamed(naming.Block, from, func(name, as lexeme) {
			if name != as {
				except = append(except, r.textOf(name))
				r.gives(naming.Block, as)
			}
		})
	}
	if r.parts != nil && from.template != token.TextNone {
		part := &r.parts[r.scope.part]
		part.Inherits = append(part.Inherits, naming.Inherited{Kind: naming.Block, Template: from.template, Except: except})
	}
}

// closesNamed reads the name that the end of a macro or a block may repeat.
func (r *reader) closesNamed(kind naming.Kind) {
	r.exit()
	if name := r.peek(); name.form == formName {
		r.uses(kind, r.textOf(name), name.span(), origin{known: true})
	}
}

// ofMacros tells whether an operand is a name for a template with macros.
func (r *reader) ofMacros(o operand) (origin, bool) {
	if o.shape != shapeName {
		return origin{}, false
	}
	at := r.tokens[o.at]
	alias := r.src[at.Start:at.End]
	if one, ok := r.importedAs(alias, false); ok {
		return one.from, true
	}
	return origin{known: true}, alias == variableSelf
}

// macroOf reads the call of a macro of a template that has a name, which is a function without one. It
// is one without parentheses too.
func (r *reader) macroOf(dot lexeme, o operand, from origin) operand {
	name := r.behind(dot)
	r.tokens = r.tokens[:o.at+1]
	called := &r.tokens[o.at]
	called.Kind = token.TemplateFunction
	if name.form != formName {
		called.End, r.pos = uint32(dot.to), dot.to
		r.uses(naming.Macro, token.TextNone, ast.Span{Start: called.End, End: called.End}, from)
	} else {
		called.End, r.pos = uint32(name.to), name.to
		r.uses(naming.Macro, r.textOf(name), name.span(), from)
	}
	r.imply(token.Identifier)
	r.arguments()
	return operand{at: o.at, shape: shapePlace}
}

// importedMacro reads the call of a macro that has a name here.
func (r *reader) importedMacro(l lexeme, one imported) {
	r.word(token.TemplateFunction, l.from, l.to)
	r.pos = l.to
	r.uses(naming.Macro, one.macro, l.span(), one.from)
	r.imply(token.Identifier)
	r.arguments()
}

// usesBlock notes the block that the function of that name is called for, by its tokens.
func (r *reader) usesBlock(call []lexer.Token) {
	if r.parts == nil {
		return
	}
	name, named := r.argument(call, paramName, 0)
	if !named {
		return
	}
	of := origin{known: true}
	if template, given := r.argument(call, paramTemplate, 1); given {
		of.template, _, of.known = r.textIn(template)
	}
	if text, at, ok := r.textIn(name); ok {
		r.uses(naming.Block, text, at, of)
	}
}

// argument gives the first token of an argument of a call, by its name or its place.
func (r *reader) argument(call []lexer.Token, name string, index int) (first lexer.Token, given bool) {
	depth, at := 0, 0
	for i, t := range call {
		switch t.Kind {
		case token.LeftParen, token.LeftBracket, token.LeftBrace:
			depth++
		case token.RightParen, token.RightBracket, token.RightBrace:
			depth--
		case token.Comma:
			if depth == 1 {
				at++
			}
		}
		if depth != 1 || t.Kind != token.LeftParen && t.Kind != token.Comma || i+1 == len(call) {
			continue
		}
		next := call[i+1:]
		if len(next) > 2 && next[0].Kind == token.Identifier && next[1].Kind == token.Colon {
			if r.src[next[0].Start:next[0].End] == name {
				return single(next[2:])
			}
		} else if at == index && next[0].Kind != token.RightParen {
			return single(next)
		}
	}
	return lexer.Token{}, false
}

// single gives the only token of an argument, or one that is no text if there are more.
func single(argument []lexer.Token) (lexer.Token, bool) {
	if len(argument) > 1 && argument[1].Kind != token.Comma && argument[1].Kind != token.RightParen {
		return lexer.Token{}, true
	}
	return argument[0], true
}
