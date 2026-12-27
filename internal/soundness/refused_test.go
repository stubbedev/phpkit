package soundness

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

const (
	refusal      = `(?m)^(?:Fatal|Parse) error: (?:(?:Class|Interface|Trait|Enum) (\S+) )?.* in (.+) on line (\d+)$`
	blankText    = " \t\r\n;"
	refusedParts = 200
)

var refusedAt = regexp.MustCompile(refusal)

// refused are the complaints of PHP about the files it does not compile.
type refused struct {
	sync.Mutex
	complaints map[string]string
}

func (r *refused) add(name, complaint string) {
	if complaint != token.TextNone {
		r.Lock()
		defer r.Unlock()
		r.complaints[name] = complaint
	}
}

// runRest runs a file without the parts that PHP refuses, and gives the complaint
// that is left when no part can be blamed for it.
func (p *program) runRest(ini string, i int, complaint string) string {
	f := p.files[i]
	src := withoutErrors(f)
	if src != f.Src {
		complaint = p.runWithout(ini, i, src)
	}
	for range refusedParts {
		part, ok := refusedPart(f, src, complaint)
		if !ok {
			return complaint
		}
		src = without(src, part)
		complaint = p.runWithout(ini, i, src)
	}
	return complaint
}

func (p *program) runWithout(ini string, i int, src string) (complaint string) {
	f := p.files[i]
	p.save(codextest.Base(f), instrument(f.Tree.Program().Node(), src, p.results[i]))
	return p.makeCalls(ini, codextest.Base(f))
}

func withoutErrors(f codextest.File) string {
	src, lines := f.Src, ast.NewLines(f.Src)
	for _, e := range f.Tree.Errors {
		line, _ := lines.Position(e.Start)
		if part, ok := partAt(f, src, line+1); ok {
			src = without(src, part)
		}
	}
	return src
}

// refusedPart is the smallest declaration or statement at the line of a complaint,
// or the class it names when it has no line.
func refusedPart(f codextest.File, src, complaint string) (part ast.Node, found bool) {
	at := refusedAt.FindStringSubmatch(complaint)
	if at == nil {
		return part, false
	}
	line, err := strconv.Atoi(at[3])
	if err != nil {
		return part, false
	}
	if line == 0 {
		lines := ast.NewLines(src)
		for c := range f.Scan.Classes() {
			if c.Name() == at[1] {
				start, _ := lines.Position(c.NameSpan().Start)
				line = start + 1
			}
		}
	} else if filepath.Base(at[2]) != codextest.Base(f) {
		return part, false
	}
	return partAt(f, src, line)
}

func partAt(f codextest.File, src string, line int) (part ast.Node, found bool) {
	lines := ast.NewLines(src)
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		if !coversLine(lines, n.Span(), line) {
			return false
		}
		if removable(n) && !isBlank(n.Span().Text(src)) && (!found || covers(part.Span(), n.Span())) {
			part, found = n, true
		}
		return true
	})
	return part, found
}

func removable(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindBlock, ast.KindNamespace, ast.KindDeclare:
		return false
	}
	_, statement := ast.As[ast.Stmt](n)
	_, member := ast.As[ast.Member](n)
	return statement || member
}

func isBlank(text string) bool { return strings.Trim(text, blankText) == token.TextNone }

// without keeps the offsets and the lines of everything else.
func without(src string, part ast.Node) string {
	out := []byte(src)
	for i := part.Span().Start; i < part.Span().End; i++ {
		if out[i] != token.CharNewline {
			out[i] = token.CharSpace
		}
	}
	if _, statement := ast.As[ast.Stmt](part); statement {
		out[part.Span().Start] = token.CharSemicolon
	}
	return string(out)
}
