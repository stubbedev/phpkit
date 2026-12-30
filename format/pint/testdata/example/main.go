package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/format/pint"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

func main() {
	root, file := os.Args[1], os.Args[2]
	config, err := pint.Load(hostfs.OS(), root)
	if err != nil {
		log.Fatal(err)
	}
	formatter, err := config.Formatter(token.PHP84)
	if err != nil {
		log.Fatal(err)
	}

	src, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		log.Fatal(err)
	}
	formatted, err := formatter.Format(file, string(src))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(formatted.Applied)
	for _, edit := range format.Edits(string(src), formatted.Source) {
		fmt.Printf("%d-%d %q\n", edit.Span.Start, edit.Span.End, edit.Text)
	}
}
