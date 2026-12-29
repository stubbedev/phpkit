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
	missedFile = "%s/%s %s %s\n"
	called     = `[\w\\]+\(`
	ownWarning = `^[\w\\]+(::\w+)?\(([^)]*)\): `
	numbered   = `(\w)#\d+`
	unknown    = `^Error: Class "([^"]+)" not found`
	undefined  = `^Error: Call to undefined function (?:\w+\\)*(\w+)\(\)`
	anyObject  = "$1#"
	elsewhere  = ", and that function has other reports"
	errFault   = "%s: fault %q: %v"
)

var (
	builtinWarning = regexp.MustCompile(ownWarning)
	calledName     = regexp.MustCompile(called)
	objectNumber   = regexp.MustCompile(numbered)
	unknownClass   = regexp.MustCompile(unknown)
	undefinedCall  = regexp.MustCompile(undefined)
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
	taken := map[string]bool{}
	if p.refused.complaints[codextest.Base(f)] != token.TextNone {
		for c := range f.Scan.Classes() {
			taken[c.Name()] = true
		}
	}
	for line := range strings.Lines(p.read(codextest.Base(f) + seenSuffix)) {
		recorded, ok := strings.CutPrefix(strings.TrimSuffix(line, token.TextNewline), faultMark+fieldEnd)
		if !ok {
			continue
		}
		if at := p.fault(recorded); at.file == codextest.Base(f) && !builtinWarning.MatchString(at.message) && !p.callsDisabled(at.message) && !namesOneOf(taken, at.message) {
			out = append(out, at)
		}
	}
	slices.SortFunc(out, func(x, y fault) int {
		return cmp.Or(cmp.Compare(x.line, y.line), strings.Compare(x.message, y.message))
	})
	return out
}

// namesOneOf tells whether a class is only unknown because PHP refuses it, so that
// the file runs without it.
func namesOneOf(taken map[string]bool, message string) bool {
	class := unknownClass.FindStringSubmatch(message)
	return class != nil && taken[class[1]]
}

func (p *program) callsDisabled(message string) bool {
	call := undefinedCall.FindStringSubmatch(message)
	return call != nil && slices.Contains(strings.Split(strings.TrimPrefix(p.disabled, disabled), listSeparator), call[1])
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
	text := strings.ReplaceAll(string(message), p.dir, token.TextNone)
	return fault{file: file, line: line, message: objectNumber.ReplaceAllString(text, anyObject)}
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

// calledIn names what a line of a generated file calls first.
func calledIn(line string) string {
	return calledName.FindString(line)
}

// missedOnce gives the first fault of each function or method called.
func (p *program) missedOnce() string {
	var out strings.Builder
	for i, f := range p.files {
		reported := map[string]bool{}
		source := strings.Split(f.Src, token.TextNewline)
		for _, at := range p.unreported(i) {
			callee := calledIn(source[at.line-1])
			if !reported[callee] {
				reported[callee] = true
				fmt.Fprintf(&out, missedFile, p.project, codextest.Base(f), callee, at.message)
			}
		}
	}
	return out.String()
}

func (p *program) unreported(file int) []fault {
	f, proven := p.files[file], p.proven[file]
	lines := ast.NewLines(f.Src)
	known := reportedLines(lines, proven)
	for _, refused := range f.Tree.Errors {
		mark(known, lines, refused.Span)
	}
	unsetReads(f, lines, proven, known)
	thrownLines(f, lines, known)
	unreturnedLines(f, lines, proven, known)
	declarationLines(f, lines, known)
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

var declarations = [...]ast.Kind{ast.KindClassDecl, ast.KindFunctionDecl, ast.KindMethod}

// declarationLines marks the first line of each declaration with a reported
// line, and the line after a reported attribute: PHP refuses a declaration
// there, whichever part of it is wrong.
func declarationLines(f codextest.File, lines ast.Lines, out map[int]bool) {
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		attribute := n.Kind() == ast.KindAttributeGroup
		if !attribute && !slices.Contains(declarations[:], n.Kind()) {
			return true
		}
		first, _ := lines.Position(n.Span().Start)
		last, _ := lines.Position(n.Span().End)
		if attribute {
			out[last+2] = out[last+2] || out[last+1]
			return true
		}
		for line := first + 1; line <= last+1; line++ {
			if out[line] {
				out[first+1] = true
				break
			}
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

var bodied = [...]ast.Kind{ast.KindFunctionDecl, ast.KindMethod, ast.KindClosure}

// unreturnedLines marks the line that each function reported to return nothing ends on, where
// PHP refuses that.
func unreturnedLines(f codextest.File, lines ast.Lines, r analyzer.Result, out map[int]bool) {
	for _, i := range r.Issues() {
		if i.Code != analyzer.MissingReturnStatement {
			continue
		}
		var ends uint32
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			if slices.Contains(bodied[:], n.Kind()) && covers(n.Span(), i.Span) {
				ends = n.Span().End
			}
			return true
		})
		last, _ := lines.Position(ends)
		out[last+1] = true
	}
}

func mark(marked map[int]bool, lines ast.Lines, s ast.Span) {
	first, _ := lines.Position(s.Start)
	last, _ := lines.Position(s.End)
	for line := first; line <= last; line++ {
		marked[line+1] = true
	}
}
