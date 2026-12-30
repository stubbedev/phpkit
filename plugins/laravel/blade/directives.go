package blade

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// form is how a directive is read as PHP.
type form uint8

const (
	// formCall is a call of a function that has the name of the directive with its @, which PHP
	// cannot declare.
	formCall form = iota + 1
	// formControl is the statement of PHP of that name, with a colon.
	formControl
	formUnless
	formIsset
	formEmpty
	formForelse
	// formCondition is an if of a call as that of formCall, and formElse an elseif of one.
	formCondition
	formElse
	formEnd
	formSwitch
	formJump
	formUnset
	formPHP
	formUse
	formVerbatim
	// formInject is a call that is gathered too, as it sets a variable.
	formInject
)

type directive struct {
	form form
	kind token.Kind
}

// declaredDirectives has the directives that are read as calls of functions, those that decide
// something with the type bool.
//
//go:embed directives.php.stub
var declaredDirectives string

const (
	// Path is where the directives are declared.
	Path = "blade://directives.php"

	declaring    = token.TextFunction + " " + at
	declaresCall = declaring + "%s(mixed ...$arguments): void {}\n"
	declaresTest = declaring + "%s(mixed ...$arguments): bool {}\n"
	answers      = ": bool {}"

	endPrefix    = "end"
	elsePrefix   = "else"
	unlessPrefix = "unless"

	forelse      = "forelse"
	elsePush     = "elsepush"
	wordPHP      = "php"
	wordVerbatim = "verbatim"
	wordInject   = "inject"

	endIfNames = "endauth endcan endcanany endcannot endcontext endempty endenv enderror endforelse endguest endif endisset endonce endprependonce endproduction endpushif endpushonce endsession endunless"
)

var directives = func() map[string]directive {
	all := map[string]directive{
		token.TextIf: {formControl, token.If}, token.TextElseIf: {formControl, token.ElseIf}, token.TextElse: {formControl, token.Else}, elsePush: {formControl, token.Else},
		token.TextFor: {formControl, token.For}, token.TextForeach: {formControl, token.Foreach}, token.TextWhile: {formControl, token.While},
		token.TextCase: {formControl, token.Case}, token.TextDefault: {formControl, token.Default},
		token.TextSwitch: {formSwitch, token.Switch},
		token.TextEndFor: {formEnd, token.EndFor}, token.TextEndForeach: {formEnd, token.EndForeach}, token.TextEndWhile: {formEnd, token.EndWhile}, token.TextEndSwitch: {formEnd, token.EndSwitch},
		token.TextBreak: {formJump, token.Break}, token.TextContinue: {formJump, token.Continue},
		unlessPrefix: {form: formUnless}, token.TextIsset: {form: formIsset}, token.TextEmpty: {form: formEmpty}, forelse: {form: formForelse},
		token.TextUnset: {formUnset, token.Unset}, wordPHP: {form: formPHP}, token.TextUse: {formUse, token.Use}, wordVerbatim: {form: formVerbatim}, wordInject: {form: formInject},
	}
	for name := range strings.FieldsSeq(endIfNames) {
		all[name] = directive{formEnd, token.EndIf}
	}
	for line := range strings.Lines(declaredDirectives) {
		line, directs := strings.CutPrefix(line, declaring)
		if !directs {
			continue
		}
		name, rest, _ := strings.Cut(line, token.TextLeftParen)
		name = strings.ToLower(name)
		if _, known := all[name]; known {
			continue
		}
		all[name] = directive{form: formCall}
		if strings.HasSuffix(strings.TrimRight(rest, spaces), answers) {
			all[name] = directive{form: formCondition}
			if strings.HasPrefix(name, elsePrefix) {
				all[name] = directive{form: formElse}
			}
		}
	}
	return all
}()

// Custom are the directives that an application adds, by Blade::directive() and Blade::if().
type Custom struct{ Calls, Conditions []string }

// Add adds those of others that are not among them yet.
func (c *Custom) Add(other Custom) {
	c.Calls = addNew(c.Calls, other.Calls)
	c.Conditions = addNew(c.Conditions, other.Conditions)
}

func addNew(names, more []string) []string {
	for _, name := range more {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func (c Custom) directives() map[string]directive {
	if len(c.Calls)+len(c.Conditions) == 0 {
		return nil
	}
	own := map[string]directive{}
	for _, name := range c.Calls {
		own[name] = directive{form: formCall}
	}
	for _, name := range c.Conditions {
		own[name], own[unlessPrefix+name] = directive{form: formCondition}, directive{form: formCondition}
		own[elsePrefix+name], own[endPrefix+name] = directive{form: formElse}, directive{formEnd, token.EndIf}
	}
	return own
}

// Declarations is a source that declares the directives, for DeclarationLexer to read.
func (c Custom) Declarations() string {
	var out strings.Builder
	out.WriteString(declaredDirectives)
	for _, name := range c.Calls {
		fmt.Fprintf(&out, declaresCall, name)
	}
	for _, name := range c.Conditions {
		for _, prefix := range [...]string{token.TextNone, unlessPrefix, elsePrefix} {
			fmt.Fprintf(&out, declaresTest, prefix+name)
		}
	}
	return out.String()
}

// DeclarationLexer reads PHP whose functions have names that begin with an @ or are braces.
func DeclarationLexer(dst []lexer.Token, src string, version token.Version) []lexer.Token {
	begun := len(dst)
	read := lexer.AppendSyntax(dst, src, version)
	out := read[:begun]
	for _, t := range read[begun:] {
		if last := len(out) - 1; last > begun && out[last-1].Kind == token.Function && out[last].End == t.Start && t.Kind != token.LeftParen {
			out[last] = lexer.Token{Kind: token.Identifier, Start: out[last].Start, End: t.End}
			continue
		}
		out = append(out, t)
	}
	return out
}
