package soundness

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	thrownBefore = ": "
	stopClass    = `Phpkit\Soundness\Stop`
	errThrown    = "%s: %s throws %s, and is said to throw nothing but %v"
	errNoThrows  = "%s: no function is known to throw nothing else"
	notDeclared  = "Error: Call to undefined function %s()"
	callPattern  = `\\([\w\\]+)\(`
	logThrows    = "%s: %d functions are known to throw nothing else"
)

var calledFunction = regexp.MustCompile(callPattern)

// checkThrows compares what left the functions that were called with what the analyzer says
// may leave them, where it says that it is all. What is not called is left out: a function
// that only another version of PHP declares, one of a name that PHP itself has, and what a
// function calls that the test disables.
func (p *program) checkThrows() {
	complete := 0
	for i, f := range p.files {
		name := codextest.Base(f)
		stated := map[string][]string{}
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			if fn, ok := ast.As[ast.FunctionDecl](n); ok {
				if classes, extent := p.results[i].Throws(fn.Body().ID()); extent == analyzer.ThrowsAll {
					stated[fn.Name().Span().Text(f.Src)] = append(classes, stopClass)
				}
			}
			return true
		})
		complete += len(stated)
		calls := strings.Split(p.read(name+callsSuffix), callStart)
		called, absent := token.TextNone, token.TextNone
		for line := range strings.Lines(p.read(name + seenSuffix)) {
			mark, rest, _ := strings.Cut(strings.TrimSuffix(line, token.TextNewline), fieldEnd)
			switch mark {
			case callMark:
				at, err := strconv.Atoi(rest)
				if err != nil {
					p.t.Fatal(err)
				}
				called = token.TextNone
				if at+1 == len(calls) {
					continue
				}
				if found := calledFunction.FindStringSubmatch(calls[at+1]); found != nil && !builtins.PermanentFunction(found[1]) {
					called = found[1][strings.LastIndex(found[1], token.TextNamespaceSeparator)+1:]
					absent = fmt.Sprintf(notDeclared, found[1])
				}
			case stopMark:
				message, err := base64.StdEncoding.DecodeString(rest)
				if err != nil {
					p.t.Fatal(err)
				}
				if string(message) == absent || p.callsDisabled(string(message)) {
					continue
				}
				class, _, _ := strings.Cut(string(message), thrownBefore)
				classes, all := stated[called]
				if all && !slices.ContainsFunc(classes, func(by string) bool { return by == class || p.cb.Extends(class, by) }) {
					p.t.Errorf(errThrown, name, called, message, classes[:len(classes)-1])
				}
			}
		}
	}
	p.t.Logf(logThrows, p.project, complete)
	if complete == 0 && p.project == builtinsName {
		p.t.Errorf(errNoThrows, p.project)
	}
}
