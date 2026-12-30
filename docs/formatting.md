# Formatting

phpkit formats PHP as two tools do, from the configuration a project already
has and without running either:

| Package | Formats as | Reads | Way of working |
| --- | --- | --- | --- |
| `format/pint` | Laravel Pint 1.33.0, PHP CS Fixer 3.95.33 | `pint.json` | rules that each change one thing |
| `format/mago` | mago 1.74.0 | `mago.toml` | lays the whole file out anew, to a line width |

The result is byte for byte that of the tool. CI compares both on real packages,
with every preset.

- [Pint](#pint)
- [mago](#mago)
- [Edits](#edits)

## Pint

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

### Configuration

| `pint.json` | Supported |
| --- | --- |
| `preset` | `laravel` (the default), `per`, `psr12`, `symfony`, `empty` |
| `rules` | all 300 rules of PHP CS Fixer with their options, and its rule sets (`@PSR12`, ...) |
| `extend` | yes |
| `in`, `exclude`, `notName`, `notPath` | yes: `config.Files()` tells whether Pint formats a file |

A rule or an option that is not known is an error, so that no file is formatted
by half of a configuration.

### PHP CS Fixer by itself

`csfixer.New(style, rules)` applies rules by name, without a `pint.json`.
`Result.Applied` names those that changed something.

### Where it differs

- A file that PHP can't parse is an error and stays as it is.
- `class_keyword` knows the classes of PHP itself. `Style.ClassExists` tells it
  about those of a project.
- `native_constant_invocation` knows the constants of all extensions of PHP, not
  only of those that are installed.
- `psr_autoloading` goes by where a file is on disk. A relative path or `dir`
  starts at the working directory, as for PHP CS Fixer.
- Where a rule of PHP CS Fixer would change what the code does, phpkit leaves
  the code alone. `standardize_increment`, for one, turns
  `$y; foo()->x += 1;` into `++$y; foo()->x;`.
- `Pint/laravel_blade` is not supported, as Pint runs Prettier for it (#240).
- The sets that go by `composer.json` (`@auto`, ...) are not known yet (#239).

## mago

```go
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
```

### Configuration

| `mago.toml` | Supported |
| --- | --- |
| `[formatter]` | every setting, and the presets `default`, `psr-12`, `pint`, `tempest`, `hack`, `drupal` |
| `php-version`, `extends` | yes |
| `[source]` | `paths`, `includes`, `excludes`, `extensions`, `glob`: `config.Files()` tells whether mago formats a file |
| `mago.yaml`, `mago.yml`, `mago.json`, `mago.dist.*` | yes |

The comments `@mago-format-ignore`, `-ignore-next`, `-ignore-start` and
`-ignore-end` keep code as it is.

`mago.New(version, settings)` formats without a configuration file.

### Where it differs

- A file is read as PHP reads it. mago also takes `|>` where the project says
  PHP 8.4, and `<?` as an opening tag; the first is an error here and the second
  is text.
- The oldest version is PHP 7.4.
- mago also takes a configuration from outside the project, when that has none.
  `mago.Load(fsys, root, dirs...)` does so for the directories that it is given:
  those of mago are `$XDG_CONFIG_HOME`, `~/.config` and `~`.

## Edits

- `format.Edits` gives what changed, as small edits that leave cursors and
  folds in place.
- `format.EditsIn` gives the edits within a selection, or `ErrBroken` when PHP
  can't read the file with those alone.
