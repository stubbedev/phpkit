package difftest

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
)

func Analyze(cb *codex.Codebase, cfg analyzer.Config, files []codextest.File) []Issue {
	a, silenced := analyzer.New(cb, cfg), analyzer.New(cb, silencedByAll(cfg))
	var issues []Issue
	for _, f := range files {
		from := len(issues)
		issues = appendIssues(issues, f, a.File(f.Input()).Issues())
		if (analyzer.AllPragmas &^ cfg.Pragmas).In(f.Src) {
			markIgnored(issues[from:], appendIssues(nil, f, silenced.File(f.Input()).Issues()))
		}
	}
	for _, f := range files {
		issues = appendIssues(issues, f, a.Collected(f.Scan))
	}
	return issues
}

func silencedByAll(cfg analyzer.Config) analyzer.Config {
	cfg.Pragmas = analyzer.AllPragmas
	return cfg
}

func markIgnored(issues, kept []Issue) {
	for i := range issues {
		if at := slices.Index(kept, issues[i]); at >= 0 {
			kept = slices.Delete(kept, at, at+1)
		} else {
			issues[i].Ignored = true
		}
	}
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
		at := ast.Span{Start: documented(f.Src, issue.Span.Start), End: issue.Span.End}
		issues = append(issues, Issue{Path: f.Path, Lines: linesOf(positions, at), Code: issue.Code, Message: issue.Message()})
	}
	return issues
}

func linesOf(positions ast.Lines, at ast.Span) Lines {
	first, _ := positions.Position(at.Start)
	last, _ := positions.Position(at.End)
	return Lines{first + 1, last + 1}
}
