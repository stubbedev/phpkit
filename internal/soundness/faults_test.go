package soundness

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	missedLine = "%s/%s:%d %s%s\n"
	propertyOf = "::$"
	messageGap = " "
	missedFile = "%s/%s %s\n"
	ownWarning = `^\w+(::\w+)?\(([^)]*)\): `
	lacking    = `^Error: (?:Call to undefined function (\w+)\(\)|Undefined constant (\w+)::\w+|Class "(\w+)" not found)$`
	elsewhere  = ", and that function has other reports"
	errFault   = "%s: fault %q: %v"
)

const (
	lackingFunction = iota + 1
	lackingConstantOf
	lackingClass
)

var (
	builtinWarning = regexp.MustCompile(ownWarning)
	lackingSymbol  = regexp.MustCompile(lacking)
)

// fault is a warning or an error PHP raised itself while it ran a file.
type fault struct {
	file    string
	line    int
	message string
}

// faults leaves out the warnings a builtin names itself in: what it returns
// then is part of its type.
func (p *program) faults(f codextest.File) []fault {
	var out []fault
	for line := range strings.Lines(p.read(codextest.Base(f) + seenSuffix)) {
		recorded, ok := strings.CutPrefix(strings.TrimSuffix(line, token.TextNewline), faultMark+fieldEnd)
		if !ok {
			continue
		}
		if at := p.fault(recorded); at.file == codextest.Base(f) && !builtinWarning.MatchString(at.message) && !p.lacks(at.message) {
			out = append(out, at)
		}
	}
	slices.SortFunc(out, func(x, y fault) int {
		return cmp.Or(cmp.Compare(x.line, y.line), strings.Compare(x.message, y.message))
	})
	return out
}

// lacks tells whether the message is about a builtin this PHP is built without.
func (p *program) lacks(message string) bool {
	symbol := lackingSymbol.FindStringSubmatch(message)
	if symbol == nil {
		return false
	}
	if fn, ok := p.cb.Function(symbol[lackingFunction]); ok {
		return p.cb.Builtin(fn.File())
	}
	k, ok := p.cb.Class(symbol[lackingConstantOf] + symbol[lackingClass])
	return ok && p.cb.Builtin(k.Decl().File())
}

func (p *program) fault(recorded string) fault {
	file, rest, _ := strings.Cut(recorded, fieldEnd)
	digits, encoded, _ := strings.Cut(rest, fieldEnd)
	line, err := strconv.Atoi(digits)
	if err != nil {
		p.t.Fatalf(errFault, file, recorded, err)
	}
	message, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		p.t.Fatalf(errFault, file, recorded, err)
	}
	return fault{file: file, line: line, message: strings.ReplaceAll(string(message), p.dir, token.TextNone)}
}

func (p *program) missed() string {
	var out strings.Builder
	for i, f := range p.files {
		name, lines := codextest.Base(f), ast.NewLines(f.Src)
		proven := reportedBodies(f, p.proven[i])
		for _, at := range p.unreported(i) {
			other := token.TextNone
			if slices.ContainsFunc(proven, func(body ast.Span) bool { return coversLine(lines, body, at.line) }) {
				other = elsewhere
			}
			fmt.Fprintf(&out, missedLine, p.project, name, at.line, at.message, other)
		}
	}
	return out.String()
}

func (p *program) missedOnce() string {
	var out strings.Builder
	for i, f := range p.files {
		if missed := p.unreported(i); len(missed) > 0 {
			fmt.Fprintf(&out, missedFile, p.project, codextest.Base(f), missed[0].message)
		}
	}
	return out.String()
}

func (p *program) unreported(file int) []fault {
	f, proven := p.files[file], p.proven[file]
	lines := ast.NewLines(f.Src)
	known := reportedLines(lines, proven)
	unsetReads(f, lines, proven, known)
	thrownLines(f, lines, known)
	var out []fault
	for _, at := range p.faults(f) {
		if !known[at.line] {
			known[at.line] = true
			out = append(out, at)
		}
	}
	return out
}

func coversLine(lines ast.Lines, s ast.Span, line int) bool {
	first, _ := lines.Position(s.Start)
	last, _ := lines.Position(s.End)
	return first < line && line <= last+1
}

func reportedLines(lines ast.Lines, r analyzer.Result) map[int]bool {
	out := map[int]bool{}
	for _, i := range r.Issues() {
		if !ignored(i.Code) {
			mark(out, lines, i.Span)
		}
	}
	return out
}

var unsetCodes = [...]analyzer.Code{analyzer.UninitializedProperty, analyzer.UnsetProperty, analyzer.UninitializedRead}

func unsetReads(f codextest.File, lines ast.Lines, r analyzer.Result, out map[int]bool) {
	unset := map[string]bool{}
	for _, i := range r.Issues() {
		if slices.Contains(unsetCodes[:], i.Code) {
			_, after, _ := strings.Cut(i.Message(), propertyOf)
			name, _, _ := strings.Cut(after, messageGap)
			unset[name] = true
		}
	}
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		if fetch, ok := ast.As[ast.PropertyFetch](n); ok && (unset[fetch.Name().Span().Text(f.Src)] || len(unset) > 0 && fetch.Name().Kind() != ast.KindIdentifierExpr) {
			mark(out, lines, n.Span())
		}
		return true
	})
}

func thrownLines(f codextest.File, lines ast.Lines, out map[int]bool) {
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindThrow {
			mark(out, lines, n.Span())
		}
		return true
	})
}

func mark(marked map[int]bool, lines ast.Lines, s ast.Span) {
	first, _ := lines.Position(s.Start)
	last, _ := lines.Position(s.End)
	for line := first; line <= last; line++ {
		marked[line+1] = true
	}
}
