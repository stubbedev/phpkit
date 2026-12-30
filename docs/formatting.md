# Formatting

`format/pint` formats PHP as Laravel Pint does, from the `pint.json` of the
project, without running PHP. The result is byte for byte that of Pint 1.33.0
and PHP CS Fixer 3.95.33.

```go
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
```

## Configuration

| `pint.json` | Supported |
| --- | --- |
| `preset` | `laravel` (the default), `per`, `psr12`, `symfony`, `empty` |
| `rules` | every rule that a preset has, with all of its options, and the rule sets of PHP CS Fixer (`@PSR12`, ...) |
| `extend` | yes |
| `in`, `exclude`, `notName`, `notPath` | yes: `config.Files()` tells whether Pint formats a file |

A rule or an option that is not known is an error, so that no file is formatted
by half of a configuration.

## Edits

- `format.Edits` gives what changed, as small edits that leave cursors and
  folds in place.
- `format.EditsIn` gives the edits within a selection, or `ErrBroken` when PHP
  can't read the file with those alone.

## PHP CS Fixer by itself

`csfixer.New(style, rules)` applies rules by name, without a `pint.json`.
`Result.Applied` names those that changed something.

## Where it differs

- A file that PHP can't parse is an error and stays as it is.
- Where a rule of PHP CS Fixer would change what the code does, phpkit leaves
  the code alone. `standardize_increment`, for one, turns
  `$y; foo()->x += 1;` into `++$y; foo()->x;`.
- `Pint/laravel_blade` is not supported.
