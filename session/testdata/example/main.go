package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

func main() {
	root, cursorFile := os.Args[1], os.Args[2]
	s, err := session.Open(
		project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP84},
		analyzer.Configure(analyzer.DefaultLevel),
		all.Plugins()...,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = session.Check(context.Background(), s, func(path, src string, issues []analyzer.Issue) (report string) {
		lines := ast.NewLines(src)
		for _, issue := range issues {
			line, col := lines.Position(issue.Span.Start)
			report += fmt.Sprintf("%s:%d:%d %s: %s\n", path, line+1, col+1, issue.Code, issue.Message())
		}
		return report
	}, func(_, report string) { fmt.Print(report) })
	if err != nil {
		log.Fatal(err)
	}

	seen, err := s.Inspect(cursorFile)
	if err != nil {
		log.Fatal(err)
	}
	offset, ok := ast.NewLines(seen.Src).UTF16Offset(seen.Src, 7, 22)
	if !ok {
		log.Fatal("cursor is past the end of the line")
	}
	node, typ := seen.TypeAt(offset)
	fmt.Printf("%s is %s\n", node.Span().Text(seen.Src), typ)
	for _, v := range seen.VariablesAt(offset) {
		fmt.Printf("$%s: %s\n", v.Name, v.Type)
	}
}
