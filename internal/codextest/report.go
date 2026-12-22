package codextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	lineFiltered  = "%s:%d:%d filtered %s %s"
	lineCallees   = "%s:%d:%d %s => %s"
	calleeSep     = ", "
	benchPlain    = "plain"
	benchExtended = "extensions"
)

type Filter func(f File, issues []analyzer.Issue) []analyzer.Issue

func Base(f File) string { return filepath.Base(f.Path) }

func Rel(tb testing.TB, root, path string) string {
	tb.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		tb.Fatal(err)
	}
	return filepath.ToSlash(rel)
}

func Relative(tb testing.TB, root string) func(File) string {
	return func(f File) string { return Rel(tb, root, f.Path) }
}

func Report(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return ReportFiltered(a, files, label, keepAll)
}

func ReportFiltered(a *analyzer.Analyzer, files []File, label func(File) string, filter Filter) string {
	var lines []string
	for _, f := range files {
		result := a.Inspect(f.Input(), types.NewArena())
		lines = AppendResult(lines, label(f), f.Tree, f.Src, result, filter(f, result.Issues()))
	}
	return strings.Join(lines, token.TextNewline)
}

func AppendResult(lines []string, name string, tree *ast.File, src string, result analyzer.Result, kept []analyzer.Issue) []string {
	positions := ast.NewLines(src)
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindAssign {
			line, _ := positions.Position(n.Span().Start)
			lines = append(lines, fmt.Sprintf(lineType, name, line+1, n.Span().Text(src), result.TypeOf(n.ID())))
		}
		return true
	})
	for _, issue := range result.Issues() {
		format := lineIssue
		if !slices.Contains(kept, issue) {
			format = lineFiltered
		}
		line, col := positions.Position(issue.Span.Start)
		lines = append(lines, fmt.Sprintf(format, name, line+1, col+1, issue.Code, issue.Message()))
	}
	return lines
}

func CalleeReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	var lines []string
	for _, f := range files {
		name := label(f)
		result := a.Inspect(f.Input(), types.NewArena())
		positions := ast.NewLines(f.Src)
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			callees := result.Callees(n.ID())
			if len(callees) == 0 {
				return true
			}
			named := make([]string, len(callees))
			for i, c := range callees {
				named[i] = c.Name
				if c.Class != token.TextNone {
					named[i] = c.Class + token.TextDoubleColon + c.Name
				}
			}
			line, col := positions.Position(n.Span().Start)
			lines = append(lines, fmt.Sprintf(lineCallees, name, line+1, col+1, n.Span().Text(f.Src), strings.Join(named, calleeSep)))
			return true
		})
	}
	return strings.Join(lines, token.TextNewline)
}

func keepAll(_ File, issues []analyzer.Issue) []analyzer.Issue { return issues }

func BenchmarkAnalyze(b *testing.B, cb *codex.Codebase, files []File, plain, extended analyzer.Config) {
	for _, c := range [...]struct {
		name string
		cfg  analyzer.Config
	}{{benchPlain, plain}, {benchExtended, extended}} {
		b.Run(c.name, func(b *testing.B) {
			a := analyzer.New(cb, c.cfg)
			b.ReportAllocs()
			for b.Loop() {
				for _, f := range files {
					a.File(f.Input())
				}
			}
		})
	}
}
