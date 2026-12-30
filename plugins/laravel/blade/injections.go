package blade

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	injecting        = at + wordInject
	classSuffix      = token.TextDoubleColon + token.TextClass
	between          = ","
	escapedSeparator = token.TextNamespaceSeparator + token.TextNamespaceSeparator
	parens           = "()"
)

// Injection is a variable that @inject sets to a service, by the name of that in the container.
type Injection struct{ Variable, Service string }

// Injections finds the services that a template asks for with strings or names of classes.
func Injections(src string) (found []Injection) {
	if !strings.Contains(src, injecting) {
		return nil
	}
	r := reader{src: src, version: token.Latest, injections: &found}
	r.read()
	return found
}

func (r *reader) inject(open, end int) {
	variable, service, ok := strings.Cut(strings.Trim(r.src[open:end], parens), between)
	if !ok {
		return
	}
	name, isText := quotedText(strings.TrimSpace(variable))
	of, isClass := strings.CutSuffix(strings.TrimSpace(service), classSuffix)
	if !isClass {
		of, isClass = quotedText(of)
		of = strings.ReplaceAll(of, escapedSeparator, token.TextNamespaceSeparator)
	}
	if of = strings.TrimPrefix(of, token.TextNamespaceSeparator); isText && isClass {
		*r.injections = append(*r.injections, Injection{Variable: name, Service: of})
	}
}

func quotedText(text string) (string, bool) {
	inner := strings.Trim(text, quotes)
	return inner, len(inner)+2 == len(text) && !strings.ContainsAny(inner, quotes+token.TextVariablePrefix)
}
