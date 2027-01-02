<img src=".github/logo.svg" alt="phpkit" width="200">

# phpkit

A Go library that reads and understands PHP without running it.

- **Parses** PHP 7.4 to 8.6, also while it is being typed
- **Knows** every class, function and constant of a project, and its types
- **Reports** type errors as PHPStan and Psalm do, and mistakes that neither finds
- **Answers** what is usually known only at run time: what code runs, writes, throws and returns
- **Formats** as Laravel Pint, PHP CS Fixer and mago do
- **Understands** Laravel, Symfony, Doctrine, WordPress and other frameworks

It is a library only; there is no CLI.

```sh
go get github.com/stubbedev/phpkit
```

## Quick start

Open a Composer project, print its issues, and get the type at a line and column:

```go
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
```

When a file changes, `s.Set(path, src)` tells which files to analyze again.

## Rules

| Turn on | Rules |
| --- | --- |
| `analyzer.Configure(level)` | PHPStan's levels, each with those below it |
| `cfg.EnableStrictRules()` | phpstan-strict-rules |
| `cfg.EnablePsalmRules()` | what only Psalm reports |
| `cfg.EnableProofRules()` | whatever is not proven: overflows, missing offsets, uncaught errors, `mixed` |
| `cfg.Features \|= analyzer.BleedingEdge` | PHPStan's bleeding edge |
| `cfg.Severities[code] = analyzer.Warning` | a single rule |

| Level | Adds |
| --- | --- |
| 0 | unknown classes, functions and constants, wrong number of arguments, undefined variables |
| 1 | variables that may be undefined |
| 2 | unknown properties, wrong docblocks |
| 3 | wrong return values and assignments to properties |
| 4 | dead code and conditions that never change |
| 5 | wrong argument types |
| 6 | missing types |
| 7 | what is wrong for a part of a union |
| 8 | `null` where it is not allowed (the default) |
| 9 | use of `mixed` |
| 10 | use of values without a type |

- **[All rules](docs/rules.md)** with their level and their names in PHPStan and Psalm
- [How the analyzer decides](docs/analyzer.md): inference, proof rules, what is taken on trust
- Comments of PHPStan, Psalm and mago suppress issues, and a baseline filters known ones

## What you can ask

| Question | Call |
| --- | --- |
| What is wrong in the project, or in a file? | `s.Check`, `s.Issues` |
| What type has this expression? | `seen.TypeAt`, `seen.TypeOf` |
| Which variables are there, and what do they hold? | `seen.VariablesAt` |
| What does this piece of code run, read and write? | `seen.Uses` |
| What does a function do besides giving a result? | `s.Effects` |
| Can this code be left out, or change places with other code? | `s.EffectsOf` |
| What can it throw? | `s.Throws` |
| What is reached from here, and what is dead? | `s.Graph` |
| What uses this member, also through a framework, and what uses that? | `Graph.To` |
| Which routes, commands, listeners and jobs run what? | `Graph.Calls`, `Graph.Entries` |
| Which members does a change touch, and what takes from them? | `changes.Of`, `changes.Affected`, `changes.Configured` |
| Where does a value come from, and where does it go? | `s.Flow` |
| Where is this declared and used? What does a rename change? | `s.SymbolsAt`, `s.Declaration`, `s.References` |
| What can be typed here? | `s.CompletionsAt` |
| Which routes, views, components, translations and config keys are there, and what uses them? | `s.Names`, `s.NamesFor`, `s.NameUses` |
| Which classes extend this one? | `s.Read`, `Subtypes`, `Below` |
| What does a Laravel config key hold once the app has booted? | `config.Read` |
| Which services, entities, tables or hooks does the framework know? | `symfony.Discover`, `doctrine.Discover`, ... |

What is told of run time also says what is left open. [Examples](docs/session.md#what-a-tool-can-ask).

## Frameworks

`all.Plugins()` applies each plugin where its packages are installed.

| Plugins | For |
| --- | --- |
| `laravel`, `symfony`, `nette`, `laminas`, `cakephp`, `codeigniter`, `yii` | frameworks |
| `wordpress`, `drupal`, `magento`, `shopware` | CMS and shops |
| `doctrine` | databases |
| `larastan` | the types that Larastan adds to docblocks |
| `twig`, and Blade in `laravel` | templates |
| `phpunit`, `pest`, `codeception`, `phpspec`, `behat`, `mockery`, `prophecy`, `assert` | tests and assertions |
| `scripts` | what `composer.json` runs, in any project |

[What each one knows, and how to write your own](docs/extensions.md).

## Packages

### Whole projects

| Package | Use it to |
| --- | --- |
| `session` | Open a project, update its files and get issues, types and variables per file |
| `changes` | Compare two versions of files, or a diff, by the members they declare |
| `fixes` | Get the edits that make an issue go away |
| `hierarchy` | Go one step up or down from a class, or from a function to its callers and what it calls |
| `refactor` | Get the edits that extract, inline, move or rewrite code and do not change what it does |
| `analyzer` | Report type errors, and get the type of any expression |
| `codex` | Get classes, members and functions with their types across inheritance |
| `types` | Build, combine and compare PHP types |
| `search` | Find what a project declares by a part of its name |
| `signature` | Write a declaration in one line with its full types, and find the parameter that an argument is for |
| `highlight` | Find what every name of a file stands for, and what its other tokens are, to color them |
| `hints` | Find the names of parameters and the types that code leaves out |
| `stub` | Write a class, function or constant that `codex` knows as PHP |

### Formatting

| Package | Use it to |
| --- | --- |
| `format/pint` | Format as Laravel Pint does, from a project's `pint.json` |
| `format/mago` | Format as mago does, from a project's `mago.toml` |
| `format/csfixer` | Apply rules of PHP CS Fixer by name |
| `format/style` | Format with the tool that a project uses, and list the files that it is for |
| `format` | Turn a formatted file into small edits |

### Frameworks and libraries

| Package | Use it to |
| --- | --- |
| `plugins/all` | List every plugin, each applied to the projects that install its packages |
| `plugins/<name>` | Teach the analyzer what one framework or library does at run time, and list what it finds: services, entities, tables, hooks, ... |
| `plugins/calling` | What frameworks run without a call being written, for a plugin to tell |
| `plugins/naming` | Kinds of names that frameworks have in strings, for a plugin to give |
| `plugins/laravel/discovery` | Read a Laravel app's facade aliases, package providers, config values and model metadata |
| `plugins/laravel/config` | Read the configuration that a Laravel app has once its providers booted |
| `tests` | What the tests of a project are, whatever runs them: data, groups, dependencies, what they cover, suites |
| `plugins/phpunit/codecoverage` | Get the executable, dead and ignored lines of a file as php-code-coverage has them, the code that a test says it covers, and what of a run counts for it, and the classes, functions and tokens that its reports list with their signatures and complexity |
| `phpfile` | Read the arrays that config files return |
| `settings` | What the configuration of PHPStan and Psalm says |

### Reading PHP

| Package | Use it to |
| --- | --- |
| `token` | Name token kinds and PHP versions (`token.PHP74` to `token.Latest`) |
| `lexer` | Turn source into tokens that cover every byte |
| `parser` | Build a tree from source, once or incrementally while it is edited |
| `ast` | Read the syntax tree: node views, spans, `ast.Walk`, line and column mapping |
| `cursor` | Find the call argument, array key, member access, word or enclosing code at a cursor |
| `folding` | Find what a reader can fold away: blocks, comments, imports, heredocs and regions |
| `htmltag` | Read the tags of the HTML around PHP, and which belong together |
| `links` | Find web addresses in comments and strings, and what a file includes |
| `csscolor` | Find the colors in strings and HTML, and write them as CSS |
| `names` | Resolve class, function and constant names to fully qualified ones |
| `symbols` | List what a file declares and includes |
| `branches` | List every condition, operator, loop, match, switch, catch and finally of a file, and what each may come to |
| `branches/ruledout` | Tell which of these outcomes cannot come about and which lines cannot run by the types there, and why |
| `branches/paths` | Count and list the ways through a function, and tell those that contradict themselves |
| `compiled` | Tell on which lines PHP puts instructions, as PCOV counts them, which of them jump, by what names it knows functions and closures, and lead what an extension saw back to an outcome or a loop |
| `phpdoc` | Parse doc comments and their PHPStan and Psalm types |
| `gherkin` | Read `.feature` files in any language: scenarios, steps, tags, rows of examples |
| `consteval` | Evaluate constant expressions without running PHP |
| `pcre` | Read what a PCRE pattern captures: its groups and the text each matches; build an input on which it backtracks exponentially |

### Finding code

| Package | Use it to |
| --- | --- |
| `project` | Map every class, function and constant to the file PHP would load; `project.Root` opens one from a directory |
| `composer` | Read Composer's autoload rules and find a class's file |
| `builtins` | Get what each PHP version and common extensions declare |
| `hostfs` | Read absolute host paths through an `fs.FS` and compare them as the host does |

## Documentation

| Page | About |
| --- | --- |
| [Sessions](docs/session.md) | opening and updating a project, asking about it |
| [Rules](docs/rules.md) | every rule |
| [Analyzer](docs/analyzer.md) | choosing rules, inference, proof rules, baselines |
| [Extensions and plugins](docs/extensions.md) | teaching it what code does at run time |
| [Types and the codebase](docs/codebase.md) | types, classes and members, the pipeline by hand |
| [Formatting](docs/formatting.md) | `pint.json`, `mago.toml`, edits |
| [Reading source](docs/source.md) | lexer, parser, edits, names, doc comments, constant expressions |
| [Finding code](docs/project.md) | Composer, the settings of PHPStan and Psalm, builtins, config files, facade aliases |
| [Testing](docs/testing.md) | what the tests need and compare with |

## Conventions

- Positions are byte offsets (`ast.Span`); `span.Text(src)` is the text.
  `ast.NewLines(src)` converts to zero-based lines and columns, in bytes
  in UTF-16 units, as LSP counts them by default, or in characters.
- Paths are absolute native paths, read through an `fs.FS` that names them
  as `hostfs.Name` does. On Windows and macOS, paths differing only in case
  are the same file: compare with `hostfs.Same`, key maps with `hostfs.Key`.
- A tree lives outside the Go heap. It is freed when unreachable or at once
  by `File.Close`; a node used after `Close` panics.

## Development

The tools come from the Nix flake (`nix develop`, or `direnv allow`).

```sh
just check     # vet, lint, test, build
just test      # test in Docker; takes the arguments of go test, as in just test ./analyzer -update
just compare   # install the corpus, then test all but soundness and the builtins; takes one part of docker/compare.sh
just soundness # compare what PHP gives with the types of fixtures
just generated-programs # compare it with the types of generated programs
just difftest  # run PHPStan and Psalm over the corpus and compare with them
just formatter # format the corpus and compare with PHP CS Fixer
just builtins  # call every builtin and compare what PHP gives with its type
```

Tests run in the image of `docker/Dockerfile`, which has PHP with every extension;
`just in-image` runs any other command in it.

## License

MIT.

## Credits

The lexer and parser were first written for the
[Tusk PHP language server](https://github.com/Tusk-PHP/lsp) and split out of
it with their history.
