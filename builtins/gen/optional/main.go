// Command optional lists the functions that only the stubs of extensions declare, which the PHP that the
// stubs were made from lacks.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	optionalPath   = "stubs/optional.txt"
	exitFailed     = 1
	filePermission = 0o600
	msgFailed      = "optional: %v\n"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, msgFailed, err)
		os.Exit(exitFailed)
	}
}

func run() error {
	optional := map[string]struct{}{}
	for v := range token.Latest + 1 {
		for f := range builtins.Table(v).Functions() {
			optional[token.ToLowerASCII(f.Name())] = struct{}{}
		}
	}
	for v := range token.Latest + 1 {
		reflected, err := symbols.Parse(builtins.Reflection(v), builtins.Syntax)
		if err != nil {
			return err
		}
		for f := range reflected.Functions() {
			delete(optional, token.ToLowerASCII(f.Name()))
		}
	}
	lines := strings.Join(slices.Sorted(maps.Keys(optional)), token.TextNewline) + token.TextNewline
	return os.WriteFile(optionalPath, []byte(lines), filePermission)
}
