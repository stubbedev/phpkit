package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/stubbedev/phpkit/format/mago"
	"github.com/stubbedev/phpkit/hostfs"
)

func main() {
	root, file := os.Args[1], os.Args[2]
	config, err := mago.Load(hostfs.OS(), root)
	if err != nil {
		log.Fatal(err)
	}

	src, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		log.Fatal(err)
	}
	formatted, err := config.Formatter().Format(file, string(src))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(formatted)
}
