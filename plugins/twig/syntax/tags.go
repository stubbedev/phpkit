package syntax

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagVerbatim    = "verbatim"
	tagEndVerbatim = "endverbatim"
	tagIf          = "if"
	tagElseIf      = "elseif"
	tagElse        = "else"
	tagEndIf       = "endif"
	tagFor         = "for"
	tagEndFor      = "endfor"
	tagSet         = "set"
	tagDo          = "do"
	tagBlock       = "block"
	tagMacro       = "macro"
	tagEndMacro    = "endmacro"
	tagApply       = "apply"
	tagTypes       = "types"
	tagEndBlock    = "endblock"
	tagEndEmbed    = "endembed"
	tagForeach     = "foreach"
	tagEndForeach  = "endforeach"
	tagBreak       = "break"
	tagContinue    = "continue"
	tagExtends     = "extends"
	tagInclude     = "include"
	tagEmbed       = "embed"
	tagUse         = "use"
	tagImport      = "import"
	tagFrom        = "from"
	tagWith        = "with"
	endPrefix      = "end"

	tagAutoescape    = "autoescape"
	tagDeprecated    = "deprecated"
	tagFlush         = "flush"
	tagGuard         = "guard"
	tagSandbox       = "sandbox"
	tagEndApply      = "endapply"
	tagEndAutoescape = "endautoescape"
	tagEndGuard      = "endguard"
	tagEndSandbox    = "endsandbox"
	tagEndSet        = "endset"
	tagEndWith       = "endwith"

	wordWith   = "with"
	wordFrom   = "from"
	wordInto   = "into"
	wordAs     = "as"
	wordImport = "import"
	wordOnly   = "only"
	wordIgnore = "ignore"
	upperTrue  = "TRUE"
	upperFalse = "FALSE"
	upperNull  = "NULL"
	upperNone  = "NONE"
)

// tagNames are the tags that Twig has, and componentTags those that components add.
var (
	tagNames = [...]string{
		tagApply, tagAutoescape, tagBlock, tagDeprecated, tagDo, tagElse, tagElseIf, tagEmbed, tagEndApply, tagEndAutoescape,
		tagEndBlock, tagEndEmbed, tagEndFor, tagEndGuard, tagEndIf, tagEndMacro, tagEndSandbox, tagEndSet, tagEndVerbatim,
		tagEndWith, tagExtends, tagFlush, tagFor, tagFrom, tagGuard, tagIf, tagImport, tagInclude, tagMacro, tagSandbox, tagSet,
		tagTypes, tagUse, tagVerbatim, tagWith,
	}
	componentTags = [...]string{tagComponent, tagEndComponent, tagProps}
)

// Tags gives the names of the tags that Twig has, with those of components for an application with some.
func Tags(own Additions) []string {
	if own.Components == nil {
		return tagNames[:]
	}
	return slices.Concat(tagNames[:], componentTags[:])
}

// OpensTag tells whether the name of a tag follows a mark.
func OpensTag(mark string) bool { return strings.HasPrefix(mark, tagOpen) }

// fork is an open tag that may have an else.
type fork uint8

const (
	forkIf fork = iota
	forkFor
	// forkForElse is a loop behind its else, which is a condition of its own.
	forkForElse
)

// tag reads a tag up to what closes it. One that Twig does not have may have a syntax of its own, which
// is read only if it is one of expressions and words. The loop that has the order of
// PHP, with its break and continue, is of squirrelphp/twig-php-syntax.
func (r *reader) tag() {
	l := r.peek()
	if l.form != formName {
		return
	}
	if r.own.Components != nil && r.ofComponents(l) {
		return
	}
	name := r.own.of(r.textOf(l))
	r.adapted = name != r.textOf(l)
	switch name {
	case tagIf:
		r.forks = append(r.forks, forkIf)
		r.condition(token.If, l)
	case tagElseIf:
		r.condition(token.ElseIf, l)
	case tagElse:
		r.otherwise(l)
	case tagEndIf:
		r.leave()
		r.takeAs(token.EndIf, l)
	case tagFor:
		r.forks = append(r.forks, forkFor)
		r.loop(l)
	case tagEndFor:
		kind := token.EndForeach
		if r.leave() == forkForElse {
			kind = token.EndIf
		}
		r.takeAs(kind, l)
	case tagForeach:
		r.takeAs(token.Foreach, l)
		r.imply(token.LeftParen)
		r.expression(bindsLowest)
		if r.is(wordAs) {
			r.takeAs(token.As, r.peek())
			r.targets(formArrow)
		}
		r.imply(token.RightParen, token.Colon)
	case tagEndForeach:
		r.takeAs(token.EndForeach, l)
	case tagBreak:
		r.takeAs(token.Break, l)
		r.accept(formInteger)
	case tagContinue:
		r.takeAs(token.Continue, l)
		r.accept(formInteger)
	case tagSet:
		r.set(l)
	case tagDo:
		r.pos = l.to
		r.expression(bindsLowest)
	case tagBlock:
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen)
		block := r.peek()
		if block.form == formName {
			r.takeText(block)
			r.gives(naming.Block, block)
		} else {
			r.uses(naming.Block, token.TextNone, r.awaited(l.to), origin{known: true})
		}
		if r.peek().form == formEnd {
			r.enter()
		}
		r.rest(true)
		r.imply(token.RightParen)
	case tagEndBlock:
		r.pos = l.to
		r.closesNamed(naming.Block)
		r.skip()
	case tagEndEmbed:
		r.exit()
		r.skip()
	case tagMacro:
		r.macro(l)
	case tagEndMacro:
		r.takeAs(token.RightBrace, l)
		r.imply(token.RightParen)
		r.closesNamed(naming.Macro)
		r.skip()
	case tagApply:
		text := len(r.tokens)
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen, token.RightParen, token.TemplateFilter)
		o := r.filter(operand{at: text})
		for more := true; more && o.shape != shapeNone; {
			o, more = r.infix(o, bindsLowest)
		}
	case tagTypes:
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen)
		if mapping := r.peek(); mapping.form == formLeftBrace {
			r.mapping(mapping)
		} else {
			r.imply(token.LeftBracket)
			r.pairs(formEnd)
			r.imply(token.RightBracket)
		}
		r.imply(token.RightParen)
	case tagImport, tagFrom, tagUse:
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen)
		switch name {
		case tagImport:
			r.importing()
		case tagFrom:
			r.importingMacros()
		case tagUse:
			r.using()
		}
		r.imply(token.RightParen)
	default:
		if strings.HasPrefix(name, endPrefix) {
			r.skip()
			return
		}
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen)
		begun := len(r.tokens)
		r.missing = false
		r.rest(false)
		switch name {
		case tagExtends:
			r.inheritsAny(r.tokens[begun:])
		case tagEmbed:
			r.embed(r.tokens[begun:])
		case tagInclude, tagWith:
		default:
			if r.missing {
				r.tokens = r.tokens[:begun]
			}
			r.skip()
		}
		r.imply(token.RightParen)
	}
}

// skip passes over the rest of a tag, which says nothing.
func (r *reader) skip() {
	for l := r.peek(); l.form != formEnd; l = r.peek() {
		r.pos = l.to
	}
}

// leave closes the last fork.
func (r *reader) leave() fork {
	last := len(r.forks) - 1
	if last < 0 {
		return forkIf
	}
	f := r.forks[last]
	r.forks = r.forks[:last]
	return f
}

func (r *reader) condition(kind token.Kind, l lexeme) {
	r.takeAs(kind, l)
	r.imply(token.LeftParen)
	r.expression(bindsLowest)
	r.imply(token.RightParen, token.Colon)
}

// otherwise reads an else. That of a loop runs if there was no item, which the tag tells.
func (r *reader) otherwise(l lexeme) {
	last := len(r.forks) - 1
	if last < 0 || r.forks[last] != forkFor {
		r.takeAs(token.Else, l)
		r.imply(token.Colon)
		return
	}
	r.forks[last] = forkForElse
	r.imply(token.EndForeach, token.Semicolon, token.If, token.LeftParen)
	r.use(token.TemplateTag, l)
	r.imply(token.LeftParen, token.RightParen, token.RightParen, token.Colon)
}

// loop reads a loop, whose targets are before what it goes through.
func (r *reader) loop(l lexeme) {
	r.takeAs(token.Foreach, l)
	r.imply(token.LeftParen)
	r.targets(formComma)
	if r.is(wordIn) {
		r.takeAs(token.In, r.peek())
		r.expression(bindsLowest)
	}
	r.imply(token.RightParen, token.Colon)
}

// targets reads the variables of a loop: the item, or its key and the item.
func (r *reader) targets(between form) {
	for target := r.peek(); target.form == formName; target = r.peek() {
		r.takeAs(token.Variable, target)
		separator := r.peek()
		if separator.form != between {
			return
		}
		r.takeAs(token.DoubleArrow, separator)
	}
}

// set reads the assignment of one or more variables. That of the text up to {% endset %} is a tag
// without a name.
func (r *reader) set(l lexeme) {
	r.pos = l.to
	first := r.peek()
	next := formInvalid
	if first.form == formName {
		next = r.behind(first).form
	}
	switch next {
	case formComma:
	case formEnd:
		r.takeAs(token.Variable, first)
		r.imply(token.Equals, token.TemplateTag, token.Identifier, token.LeftParen, token.RightParen)
		return
	default:
		r.expression(bindsLowest)
		return
	}
	r.word(token.LeftBracket, first.from, first.from)
	for target := first; target.form == formName; target = r.peek() {
		r.takeAs(token.Variable, target)
		if !r.accept(formComma) {
			break
		}
	}
	r.imply(token.RightBracket)
	if !r.accept(formAssign) {
		return
	}
	r.imply(token.LeftBracket)
	r.expression(bindsLowest)
	for r.accept(formComma) {
		r.expression(bindsLowest)
	}
	r.imply(token.RightBracket)
}

// macro reads a macro as a function that is given to one of the name of the tag.
func (r *reader) macro(l lexeme) {
	r.use(token.TemplateTag, l)
	r.imply(token.LeftParen)
	name := r.peek()
	if name.form != formName {
		return
	}
	r.takeText(name)
	r.gives(naming.Macro, name)
	r.imply(token.Comma, token.Function)
	if !r.accept(formLeftParen) {
		r.imply(token.LeftParen)
	}
	for {
		r.accept(formSpread)
		l := r.peek()
		if l.form != formName {
			break
		}
		r.takeAs(token.Variable, l)
		if r.accept(formAssign) {
			r.expression(bindsLowest)
		}
		if !r.accept(formComma) {
			break
		}
	}
	if !r.accept(formRightParen) {
		r.imply(token.RightParen)
	}
	r.imply(token.LeftBrace)
	r.enter()
}

// rest reads what a tag takes as the arguments of a call, between which there are commas or words.
// Two operands never follow each other, so a word before one is of the tag and no variable.
func (r *reader) rest(given bool) {
	names := false
	comma := !given
	separate := func() {
		if !comma {
			r.imply(token.Comma)
		}
		comma = false
	}
	for {
		l := r.peek()
		switch l.form {
		case formEnd:
			return
		case formComma:
			if !comma {
				r.take(l)
				comma = true
			} else {
				r.pos = l.to
			}
			continue
		case formName:
			word := r.textOf(l)
			switch {
			case word == wordAs || word == wordImport:
				names = true
				r.pos = l.to
				continue
			case word == wordOnly || word == wordIgnore || word == WordMissing || names:
				separate()
				r.takeText(l)
				continue
			case r.leads(l):
				if !comma {
					r.takeAs(token.Comma, l)
					comma = true
				}
				r.pos = l.to
				continue
			}
		}
		separate()
		if r.expression(bindsLowest).shape == shapeNone {
			return
		}
	}
}

// leads tells whether a word is before an operand that it is not part of.
func (r *reader) leads(l lexeme) bool {
	next := r.behind(l)
	switch next.form {
	case formString, formTemplate, formInteger, formFloat, formLeftBrace:
		return true
	case formName:
		switch r.textOf(next) {
		case wordWith, wordFrom, wordInto, wordAs, wordImport, wordOnly, wordIgnore, WordMissing, wordIs:
			return false
		}
		for _, op := range worded {
			if phrase(r.src[next.from:], op.text) > 0 {
				return false
			}
		}
		return true
	}
	return false
}
