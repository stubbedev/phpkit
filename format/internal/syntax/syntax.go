// Package syntax tells whether PHP can parse what is formatted.
package syntax

import (
	"errors"

	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

// Check gives the first error that keeps PHP from parsing a source.
func Check(path, src string, version token.Version) error {
	parsed, err := parser.Parse(src, version)
	if err != nil {
		return parser.FileError(path, err)
	}
	var broken error
	for _, e := range parsed.Errors {
		if parser.BreaksSyntax(e) {
			broken = e.In(path, src)
			break
		}
	}
	return errors.Join(broken, parsed.Close())
}
