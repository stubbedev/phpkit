package difftest

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

func Analyze(a *analyzer.Analyzer, files []codextest.File) []Issue {
	var issues []Issue
	for _, f := range files {
		issues = appendIssues(issues, f, a.File(f.Input()).Issues())
	}
	for _, f := range files {
		issues = appendIssues(issues, f, a.Collected(f.Scan))
	}
	return issues
}

const declarationEnds = ";{}"

func documented(src string, declaration uint32) uint32 {
	end := strings.LastIndex(src[:declaration], token.TextBlockCommentEnd)
	if end < 0 || strings.ContainsAny(src[end:declaration], declarationEnds) {
		return declaration
	}
	start := strings.LastIndex(src[:end], token.TextBlockCommentStart)
	if start < 0 || !strings.HasPrefix(src[start:], token.TextDocCommentStart) {
		return declaration
	}
	return uint32(start)
}

func appendIssues(issues []Issue, f codextest.File, found []analyzer.Issue) []Issue {
	positions := ast.NewLines(f.Src)
	for _, issue := range found {
		first, _ := positions.Position(documented(f.Src, issue.Span.Start))
		last, _ := positions.Position(issue.Span.End)
		issues = append(issues, Issue{Path: f.Path, Lines: Lines{first + 1, last + 1}, Code: issue.Code, Message: issue.Message()})
	}
	return issues
}
