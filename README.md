<img src=".github/logo.svg" alt="phpkit" width="200">

# phpkit

A Go library that reads and understands PHP without running it: lexer,
fault-tolerant parser, name resolution, a project index that finds
declarations as Composer and PHP do, a type model, a codebase of classes and
functions with their types, and a static analyzer with PHPStan and Psalm
semantics and framework plugins. It is a library only; there is no CLI.

The lexer matches `token_get_all` and the parser matches PHP's grammar for
PHP 7.4 and 8.0 to 8.6, version by version, with `short_open_tag` off. CI
checks both against real PHP binaries over the Laravel and Symfony sources.

```sh
go get github.com/stubbedev/phpkit
```

## Packages

| Package | Use it to |
| --- | --- |
| `session` | Open a project, update its files and get issues, types and variables per file |
| `plugins/all` | List every plugin, each applied to the projects that install its packages |
| `token` | Name token kinds and PHP versions (`token.PHP74` to `token.Latest`) |
| `lexer` | Turn source into tokens that cover every byte |
| `ast` | Read the syntax tree: node views, spans, `ast.Walk`, line and column mapping |
| `parser` | Build a tree from source, once or incrementally while it is edited |
| `cursor` | Find the call argument, array key or member access at a cursor |
| `names` | Resolve class, function and constant names to fully qualified ones |
| `phpdoc` | Parse doc comments and their PHPStan and Psalm types |
| `pcre` | Read what a PCRE pattern captures: its groups and the text each matches; build an input on which it backtracks exponentially |
| `symbols` | List what a file declares and includes |
| `consteval` | Evaluate constant expressions without running PHP |
| `composer` | Read Composer's autoload rules and find a class's file |
| `hostfs` | Read absolute host paths through an `fs.FS` and compare them as the host does |
| `project` | Map every class, function and constant to the file PHP would load; `project.Root` opens one from a directory |
| `builtins` | Get what each PHP version and common extensions declare |
| `phpfile` | Read the arrays config files return, as framework discovery needs |
| `laravel` | Read a Laravel app's facade aliases, package providers, config values and model metadata |
| `types` | Build, combine and compare PHP types |
| `codex` | Get classes, members and functions with their types across inheritance |
| `analyzer` | Report type errors, and get the type of any expression |
| `plugins/laravel/config` | Read the configuration that a Laravel app has once its providers booted |
| `plugins/...` | Give the analyzer the run-time behaviour of frameworks and test libraries |

## From a project to issues and types

Open a Composer project with the plugins of the frameworks it has installed,
analyze every file and get the type at a line and column, as a language
server would:

```go
package main

import (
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

	s.Check(func(path, src string, issues []analyzer.Issue) {
		lines := ast.NewLines(src)
		for _, issue := range issues {
			line, col := lines.Position(issue.Span.Start)
			fmt.Printf("%s:%d:%d %s: %s\n", path, line+1, col+1, issue.Code, issue.Message())
		}
	})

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

When a file changes, `Set` gives it its new source, and `Remove` drops a
deleted one:

```go
change, err := s.Set(path, src)
if err != nil {
	return err
}
fmt.Println("analyze again", change.Files)
```

- `Config.Analysed` picks the files to analyze, by default those outside
  Composer's vendor directory and the packages linked into it from outside of
  the project. Only these keep their source, tree and names in
  memory; `Set` adds its file to them. Asking about another file gives
  `session.ErrNotAnalysed`.
- Every method may be called from any goroutine. Lookups run side by side, each
  with an analyzer of its own from a pool; `Set` and `Remove` wait for the
  running lookups and hold back the next.
- `Check` analyzes all files on all cores and hands them over one at a time,
  sorted by path; `Issues` analyzes one.
- `InspectAll` does for `Inspect` what `Check` does for `Issues`: it inspects
  all files on all cores and hands them over one at a time, sorted by path.
- `Inspect` does not record what the code uses. The first call of `Uses`, `Callees`,
  `Throws`, `Origins` or `Text` analyses the file once more, in the project as it is
  then; when the file itself has changed since, they answer that nothing is known.
  `InspectUses` and `InspectAllUses` record it at once.
- `Issues` and `Check` lend the issues until their callback returns. An `Inspection` is a
  snapshot: it stays valid, and unchanged, after its file is updated or
  removed.
- `Read` lends the declarations for looking up classes, functions and
  constants (see [Codex](#codex)). Its callback may ask the
  session more, but must not update it.
- A session reads Composer's rules and the frameworks' configuration once. Open
  the project again when they change.
- `Config.Load` and `Config.Asked` cannot be set. With `FeatureInferUndeclared` a
  session gives the analyzers the bodies of the analyzed files itself.
- A change of one file can change issues in others, with that feature also a new body.
  `Change.Files` names the files to analyze again, the changed one among them:
  those that asked for a declaration that is another now, also one that was not
  there, and those whose analysis rests on the bodies of any of these. All are named
  where a file that includes others or calls `class_alias` declares something else,
  and where an extension asked for what changed, as it does not tell for which
  file. A file may not be named again before it was analyzed again, so keep the
  names until then.

`all.Plugins()` holds every plugin. Each applies to the projects whose Composer
packages it names; `Always()` applies one regardless, for example to a WordPress
theme without a `composer.json` entry for core. `.With(plugins...)` and
`.Without(plugins...)` change the set. The package links every plugin; to link
only some, name them:

```go
s, err := session.Open(root, cfg, laravel.Plugin(), phpunit.Plugin())
```

A tool that only looks up where things are declared needs no session:

```go
index, err := project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP84}.Index()
```

## What a tool can ask

A linter gets by with `Check`. These answer what is otherwise known only once the
code runs; [What code uses](#what-code-uses) has the rest and what each answer leaves open.

```go
// Which code does none of the entries reach?
func neverRun(s *session.Session, entries ...session.Code) {
	graph := s.Graph()
	walk := graph.From(entries...)
	for _, path := range s.Files() {
		for _, code := range graph.In(path) {
			_, reached := walk.Reached(code)
			if _, may := walk.MayReach(code); !reached && !may {
				fmt.Println("never runs", code.Symbol.Class, code.Symbol.Name)
			}
		}
	}
}
```

```go
// Where may the value of an expression come from, through the whole project?
func sources(s *session.Session, path string, expr ast.NodeID) {
	walk, err := s.Flow().Origins(path, expr, nil)
	for i, step := range walk.Steps {
		if seen, _ := s.Inspect(step.Path); step.End && step.Node != 0 {
			fmt.Println("from", seen.Tree.Node(step.Node).Span().Text(seen.Src), "in", len(walk.Way(i)), "steps")
		}
	}
	fmt.Println("all known:", err == nil && len(walk.Open) == 0)
}
```

```go
// What does running a method do besides giving a result, and what does it throw?
func effects(s *session.Session, class, method string) {
	s.Read(func(in session.Declarations) {
		k, _ := in.Class(class)
		look, _ := k.Method(method)
		for _, effect := range s.Effects(look.Member()) {
			fmt.Println(effect.Kind, effect.Use.Class, effect.Use.Name)
		}
		fmt.Println(s.Throws(look.Member()))
	})
}
```

```go
// What has to be written anew to rename what stands at an offset?
func rename(s *session.Session, path string, offset uint32, name string) {
	symbols, _ := s.SymbolsAt(path, offset)
	for _, at := range s.References(symbols...) {
		if at.Kind == session.ReferenceDeclares || at.Kind == session.ReferenceNames {
			fmt.Println("write", name, "at", at.Span)
		}
	}
}
```

```go
// What has to be looked at again when a class, interface or trait changes?
func below(s *session.Session, name string) {
	s.Read(func(in session.Declarations) {
		declared, all := in.Below(name)
		for _, k := range declared {
			fmt.Println("below", name, k.Kind(), k.Name())
		}
		fmt.Println("all:", all)
	})
}
```

```go
// Which methods of a class do something else in a new version?
func changed(before, after *session.Session, class string) {
	before.Read(func(was session.Declarations) {
		after.Read(func(is session.Declarations) {
			old, _ := was.Class(class)
			now, _ := is.Class(class)
			for look := range old.Members() {
				if look.Member().Kind() != symbols.Method {
					continue
				}
				given, still := now.Method(look.Member().Name())
				if !still || !look.Member().Body(codex.Unnoted{}).DoesAs(given.Member().Body(codex.Unnoted{})) {
					fmt.Println("does something else", look.Member().Name())
				}
			}
		})
	})
}
```

```go
// What does each function return and yield itself, and not a closure in it?
func returned(path, src string) error {
	tree, err := parser.Parse(src, token.PHP85)
	if err != nil {
		return err
	}
	defer tree.Close()
	if err := tree.Err(path, src); err != nil {
		return err
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if f, ok := ast.As[ast.FunctionDecl](n); ok {
			for r := range ast.Returns(f) {
				fmt.Println(f.Name().Span().Text(src), r.Span().Text(src))
			}
			fmt.Println("a generator:", ast.HasYield(f))
		}
		return true
	})
	return nil
}
```

```go
// In which namespace is a new class of a directory, and is it for development only?
func namespace(root, dir string) error {
	_, rules, err := composer.LocateRules(composer.OSHost(), root)
	if err != nil {
		return err
	}
	name, ruled := rules.Autoload.Namespace(dir)
	_, dev := rules.AutoloadDev.Namespace(dir)
	fmt.Println("namespace", name, ruled, "for development", dev)
	return nil
}
```

`plugins/laravel/config` reads the configuration of a Laravel application without a session. It goes
through the providers in the order in which Laravel registers and boots them, with
`mergeConfigFrom()`, `spatie/laravel-package-tools`, `config([...])` and `Config::set()`. `Open()` gives
the code that may set more than is known, and `MayChange(key)` whether that is while the application
boots or only later; `Get(key).Is` tells whether a key is there at all.

```go
// What does config($key) give once the providers have booted, and from where?
func configured(root, key string) error {
	p, err := plugins.Read(project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP85})
	if err != nil {
		return err
	}
	c, err := config.Read(p)
	if err != nil {
		return err
	}
	fmt.Println(key, "gives", c.Get(key).Value, "of type", c.Type(key))
	for _, at := range c.Places(key) {
		fmt.Println("from", at.Path, at.Span.Start)
	}
	fmt.Println("all is known:", c.All(key))
	return nil
}
```

## The pipeline by hand

A session wires the packages below. Wire them yourself to choose the files or
to keep other things about them. Later sections refer to `fsys`, `autoload`,
`sources`, `index`, `cb`, `a` and a file's `tree`, `src`, `resolved`, `table`
and `scan` as set up here:

```go
fsys := hostfs.OS()
autoload, sources, err := project.Root{Host: composer.OSHost(), Dir: root, Version: version}.Sources()
if err != nil {
	log.Fatal(err)
}

index := project.New(autoload, version)
cb := codex.New(index, version)
inputs := make(map[string]analyzer.Input, len(sources))
for _, path := range sources {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		log.Fatal(err)
	}
	tree, err := parser.Parse(src, version)
	if err != nil {
		log.Fatal(err)
	}
	defer tree.Close()
	resolved := names.Resolve(tree, src)
	table := symbols.Build(tree, src, resolved)
	index.Set(path, table)
	scan := codex.Scan(path, tree, src, resolved, table)
	cb.Set(path, scan)
	inputs[path] = analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}
}

a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
for _, path := range sources {
	in := inputs[path]
	lines := ast.NewLines(in.Src)
	for _, issue := range a.File(in).Issues() {
		line, col := lines.Position(issue.Span.Start)
		fmt.Printf("%s:%d:%d %s: %s\n", path, line+1, col+1, issue.Code, issue.Message())
	}
}
```

Keep the index and codebase and call `Set` or `Remove` on both as files change,
the index first (see [Codex](#codex)).

## Conventions

- Positions are byte offsets (`ast.Span`); `span.Text(src)` is the text.
  `ast.NewLines(src)` converts to zero-based lines and columns, in bytes
  or in UTF-16 units as LSP counts them.
- Paths are absolute native paths, read through an `fs.FS` that names them
  as `hostfs.Name` does. On Windows and macOS, paths differing only in case
  are the same file: compare with `hostfs.Same`, key maps with `hostfs.Key`.
- A tree lives outside the Go heap. It is freed when unreachable or at once
  by `File.Close`; a node used after `Close` panics.

## Lexer

```go
for _, tok := range lexer.Lex(src, token.PHP84) {
	fmt.Println(tok.Kind, tok.Text(src))
}
```

`lexer.LexCode` starts inside `<?php`; `lexer.AppendLex(buf[:0], src,
version)` reuses one buffer across files.

The tokens cover malformed source too. `lexer.AppendErrors(errs[:0], src,
tokens, version)` finds its lexical errors: unterminated strings, heredocs and
comments, invalid characters and octal digits, and a `__halt_compiler` not
followed by `();`. Each has byte offsets and a kind, whose `Message()`
describes it.

## Parser

```go
tree, err := parser.Parse(src, token.PHP84)
if err != nil {
	return err
}
defer tree.Close()
for _, e := range tree.Errors {
	fmt.Println("syntax error:", e.Message, e.Span)
}
ast.Walk(tree.Program(), func(n ast.Node) bool {
	if call, ok := ast.As[ast.Call](n); ok {
		fmt.Println("call", call.Callee().Span().Text(src))
	}
	return true
})
```

- Broken code still has a tree: a syntax error is an entry in `File.Errors`
  and a `Bad*` node, and parsing carries on. `Parse` returns an error only
  when it cannot get memory.
- Structural errors PHP's compiler reports, such as `try` without
  `catch` or code outside `namespace {}`, are entries in `File.Errors` too.
- `File.Err(path, src)` gives the first of them as an `*ast.SyntaxError` with the
  file, line and column, and nil where there are none.
- `ast.Returns` and `ast.Yields` go through what a function returns and yields
  itself, without what the functions and classes declared in it do.
- `parser.Inspect(src, version, use)` lends a tree for one read without
  copying it, and closes it when `use` returns. Do not keep its nodes.
- `parser.InspectTokens(src, version, dst, use)` also hands `use` the tokens
  `lexer.Lex` returns, appended to `dst`, so a reader of both lexes once.
- With the version unknown, `parser.GrammarsBetween(token.PHP74,
  token.Latest).Parse(src)` tries newer grammars first; `tree.Version`
  says which parsed cleanly.
- `File.Encode` and `ast.Decode` cache a tree, about eight times faster than
  parsing; `Decode` returns `ast.ErrStale` when the source, version or
  module build changed. Both take the source's `lexer.StampOf(src)`, as the
  table's and the scan's do: compute it once, or keep it beside the file's size
  and modification time and decode without reading the source.

## Edits

`parser.NewDocument` reparses a changing source, reusing what an edit cannot
affect; the tree is the one `Parse` would build.

```go
doc, err := parser.NewDocument(src, token.PHP84, lexer.ModeFile)
if err != nil {
	return err
}
defer doc.Close()
resolved := names.Resolve(doc.File(), src)
tree, err := doc.Replace(start, end, text)
if err != nil {
	return err
}
src = src[:start] + text + src[end:]
resolved = names.Update(resolved, tree, src, doc.Reused())
```

Each update closes the previous tree. `Update(src)` takes the whole new text
instead of a range.

## Cursor

```go
if arg, ok := cursor.CallArgAt(tree, src, offset); ok {
	fmt.Println(arg.Class, arg.Function, arg.Method, arg.Index, arg.Name)
}
```

`cursor.MemberAccessAt` and `cursor.ArrayKeyArgAt` answer the same for
`->`/`::` and array keys.

## Names

```go
resolved := names.Resolve(tree, src)
for id, name := range resolved.All() {
	fmt.Println(tree.Node(id).Span().Text(src), "->", name.Name, name.Symbol)
}
fmt.Println(resolved.Class("Model", offset))
```

- An unqualified function or constant in a namespace has `Fallback` set:
  PHP tries `Name`, then `Global()`.
- `self`, `parent`, `static` and built-in types are not in the table.
- `Table.Class(name, offset)` resolves a name that is not a node, such as
  one in a doc comment.

## Doc comments

```go
var doc phpdoc.Doc
for comment := range tree.Docs() {
	doc.Parse(src, comment.Doc)
	for tag := range doc.TagsOf(phpdoc.TagParam) {
		fmt.Println(tag.VariableName(src), tag.Type)
	}
	for _, e := range doc.Errors {
		fmt.Println("bad type:", e.Message)
	}
}
```

- A `Doc` reuses its memory for the next comment; copy what you keep.
- `phpdoc.Inspect(use)` lends such a `Doc`, warm from earlier calls: take one
  for each file instead of declaring a new one, which grows from nothing.
  Neither the `Doc` nor a type read from it may outlive the call.
- `Doc.Names()` lists the class names in its types, template names
  included, to resolve with `resolved.Class(name.Text(), name.Span().Start)`.

## Symbols

`symbols.Build` lists classes with members, functions, constants
(`const` and `define()`), `class_alias()` names and constant-path
includes. Types are text with qualified names (`?\App\Model|int`).

```go
table := symbols.Build(tree, src, resolved)
for class := range table.Classes() {
	for m := range class.Members() {
		fmt.Println(class.Name(), m.Visibility(), m.Kind(), m.Name(), m.Type())
	}
}
for inc := range table.Includes() {
	fmt.Println(inc.Kind(), inc.Path())
}
```

- `Num*`/`*At` walk by index without allocating; past the end panics.
- `Guarded` marks a declaration inside `if (!function_exists(...))` and
  similar: it only provides a default.
- `Table.Encode` and `symbols.Decode` store a table so an index loads
  without parsing.
- `symbols.DecodeBorrowed` and `codex.DecodeBorrowed` read a table or file in
  place from bytes the caller keeps, such as a cache file mapped read-only.

## Constant expressions

```go
value, ok := consteval.Returned(tree, src, resolved)
if !ok {
	return errors.New("config does not return a constant array")
}
if driver, ok := value.Lookup("default"); ok {
	fmt.Println(driver.Text())
}
```

`Returned` evaluates symbolically: `__DIR__`, `__FILE__` and constants it does
not know stay references (`Path`, `Composite`) for the caller to resolve.
`Prepare` compiles a file once (names resolved, literals decoded, constant
subexpressions folded), and its `Run` takes `Options` that say what the file
and its constants are, runs the top-level assignments and evaluates the return
the way PHP does:
arithmetic, comparisons, casts, ternaries, `match`, interpolation, spreads and
the functions and constants `Options` supplies. Whatever depends on code it
cannot run comes back as an `Unknown` value, and an array that may hold entries
it cannot list reports `Complete() == false`:

```go
host := consteval.OSHost()
opts := consteval.Options{
	File:      consteval.StringValue(path),
	Functions: consteval.Builtins(host),
	Constant: func(r names.Resolved) (consteval.Value, bool) {
		if v, ok := host.Platform.Constant(r.Effective()); ok {
			return v, true
		}
		return builtins.Constant(token.PHP84, r.Effective())
	},
	IndexRule: consteval.IndexRuleFor(token.PHP84),
}
program := consteval.Prepare(tree, src, resolved)
value, returned := program.Run(opts)
```

The host's `Platform` gives `DIRECTORY_SEPARATOR`, `PATH_SEPARATOR` and
`PHP_EOL`, which the stubs leave unknown. `IndexRule` says where a push after
negative integer keys lands: at 0 before PHP 8.0, after the largest key from
8.0 on, and at an unknown key when the version is not given. An array's items
are read through `Items()`, a read-only view with `Len`, `At` and `All`. A
prepared program can be run again with other options, for instance for every
environment of a project, and only repeats the work that depends on them.
`laravel.Environment{Root, Env, Host, Version}.Options(path)` adds `env()`, the
`base_path` family, `storage_path` and the `Str` helpers for Laravel config
files.

Values can also be built outside PHP: `StringValue`, `IntValue`, `FloatValue`
and `BoolValue` make scalars, and an `ArrayBuilder` sets keys the way PHP casts
them, pushes after the highest integer key by the `IndexRule` it is given, and
merges arrays with `array_merge` semantics. `NewArrayBuilderFrom(v, rule)`
starts from a copy of `v` with its keys, as `$copy = $v; $copy[$k] = $x` does:

```go
b := consteval.NewArrayBuilder(0, consteval.IndexRuleFor(token.PHP84))
b.Merge(framework)
b.Merge(app)
config := b.Value()
```

## Composer

```go
autoload, err := composer.Load(composer.OSHost(), root)
if err != nil {
	return err
}
for file := range autoload.Candidates(`App\Models\User`) {
	fmt.Println("tries", file)
}
if err := autoload.AddPSR4(`Drupal\node\`, filepath.Join(root, "core", "modules", "node", "src")); err != nil {
	return err
}
```

- `Load` reads the maps in `vendor/composer`, or `composer.json` before
  `composer install` (`Source()` says which). It honours `COMPOSER`,
  `COMPOSER_VENDOR_DIR` and the global config as Composer does, including
  `{$key}` references between config settings. `Autoload.Dir()` is the
  working directory with its symbolic links resolved, as `getcwd()` gives it
  to Composer, even when `COMPOSER` names a manifest elsewhere;
  `Layout.VendorDir` is resolved the same way.
- A file is known by one path, which goes through no symbolic link to the
  project, its vendor directory or a package, as `__FILE__` has it. The rules,
  `Workspace.Sources` and the session give that path also for a package that
  Composer linked into `vendor` from a `path` repository; `Autoload.Physical`
  gives it for any other. `Autoload.Vendored` tells the files of dependencies,
  which a package linked from within the project is not.
- `Autoload.Root()` gives the rules that the project's own `composer.json` has,
  those for development apart; `LocateRules` gives them without loading the
  maps, and `Rules.Namespace` the namespace of a directory by them.
- `Locate` finds the project root and vendor dir the same way without reading
  the maps, for `Installed` or when only the layout is needed.
- `Layout.Manifest` is the resolved manifest path; `Lock()` names its lock file
  as Composer does.
- `OSHost` reads the process environment and the passwd entry; a `Host` built
  by hand supplies its own (`Environ` parses a `KEY=value` list), so a load
  does not depend on the machine.
- `Layout.GlobalConfig` is the global `config.json` Composer reads, present or
  not. Where Composer refuses to run, with neither `COMPOSER_HOME` nor `HOME`
  (`APPDATA` on Windows) or no user directory for a `~/` path, `Locate` and
  `Load` fail with `ErrEnvironment`.
- `Layout.Inputs()` lists every path `Load` reads or probes, present or not, in
  the order it opens them; `Autoload.Layout()` gives the layout `Load` used.
- `Layout.EnvInputs()` lists the environment variables the layout was resolved
  from, sorted: `Names` are those looked up, including ones config values
  reference as `$VAR` or `%VAR%` and the Windows home variables, and
  `Prefixes` (`XDG_`) are those whose mere presence under any name was
  checked. A cache keyed on those names, their values and the set of names
  with each prefix is valid for the layout.
- `Candidates` does not touch the disk; the first that exists is the file.
- Rules added with `AddPSR4` or `AddClassMap` change the index as `Set` does.

## Project

```go
index := project.New(autoload, token.PHP84)
if err := index.Parse(fsys, sources); err != nil {
	return err
}
if decl, ok := index.Class(`Illuminate\Support\Str`); ok {
	fmt.Println(decl.Path, decl.Symbol.Kind())
}
fmt.Println(index.Includes(filepath.Join(root, "index.php")))
```

- `Class`, `Function` and `Constant` pick what PHP would load: the builtin,
  then the file Composer's autoloader reaches, then Composer's `files`,
  then the first declaration run from the `SetLoadOrder` scripts, else the
  only unconditional one. `Classes` and friends list all.
- `Index.Parse` builds symbol tables only; to analyze, scan each file into
  the codebase as the end-to-end example does.
- `SupplyClasses(func(name) (path, src, ok))` serves classes no file
  declares, such as generated ones; it is asked again after `Set` or
  `Remove`. A supplied source that does not declare the class, or does not
  parse, leaves the class not found; `SupplyErrors` says why. A supplied
  class may not bind closures into another class; `SupplyErrors` reports
  one that does, once it is asked for.

## Builtins

```go
table := builtins.Table(token.PHP84)
class, ok := table.Class("ArrayObject")
fmt.Println(class.Name(), ok, builtins.Release(token.PHP84))
```

An index declares the builtins of its version on first lookup, so a
polyfill never shadows a real builtin. Host-dependent constants
(`PHP_EOL`) have no value. `builtins.Constant` reads a table generated from
the stubs, so a constant lookup parses nothing.

## Config files

```go
f, err := phpfile.Open(fsys, filepath.Join(root, "config", "app.php"))
if err != nil {
	return err
}
defer f.Close()
config, err := f.Returned()
if err != nil {
	return err
}
name, _ := f.TextItem(config, "name")
fmt.Println(name)
```

Calls such as `env('APP_NAME', 'x')` evaluate to their defaults.
A caller that already holds the parsed tree and its names table passes them to
`phpfile.New` instead of having the file parsed again.

## Laravel facade aliases

No file declares `Route`, `DB` and the other facade aliases. Index the
declarations the installation's `Aliases` builds from the app's config, as the
Laravel plugin does in a session:

```go
app := laravel.Project{FS: fsys, Autoload: autoload, Env: os.LookupEnv, Packages: packages}
installed, err := app.Installation()
if err != nil {
	return err
}
aliases, err := installed.Aliases()
if err != nil {
	return err
}
aliasTable, err := symbols.Parse(aliases.Source(), token.PHP84)
if err != nil {
	return err
}
index.Set(laravel.Path, aliasTable)
```

`packages` is what `composer.Installed` read, and `installed.Dir` the
`laravel/framework` directory. `ConfiguredAliases` is `config('app.aliases')`
alone, `app.Providers()`, which needs no framework, the service providers package discovery registers (from the
manifest at `laravel.PackagesCachePath` when it exists, which is
`bootstrap/cache/packages.php` unless `APP_PACKAGES_CACHE` moves it;
`ConfigCachePath`, `ServicesCachePath`, `RoutesCachePath` and `EventsCachePath`
resolve the other bootstrap cache files the same way), `ConfigPaths(name)` the
project's and the framework's configuration file, `DefaultProviders`
`ServiceProvider::defaultProviders()`, and `laravel.ModelOf` a class's table,
key, timestamp settings, fillable, guarded, casts and relations.
`Model.Casts` and `Model.MethodCasts` hold the last cast the class itself writes for
each attribute. When an entry cannot be evaluated (`...self::BASE`),
`Unread.Has(FieldCasts)` or `PartialMethodCasts` is set: an unread entry may replace a
listed cast written before it, or add others.
`laravel.ReadMigrations` reads `database/migrations` as Larastan's schema
aggregator does (or whichever directories it is given), and `Migrations.Schema`
gives each column's type and nullability; `Environment.LoadedMigrations` gives
the paths a `loadMigrationsFrom()` call registers, and `Migrations.WithUnread`
makes the schema unknown where a path cannot be told; `laravel.DefaultTable` names a model's table as Eloquent does.

## Types

A `types.Type` is a node in a `types.Arena`; `Union` normalizes as PHPStan
does, and a `Checker` over the codebase decides containment.

```go
t := types.NewArena()
maybeID := t.Union(t.Int(), t.Null())
users := t.List(t.Named(`App\Models\User`, types.Exact), types.MaybeEmpty)
checker := types.NewChecker(cb)
fmt.Println(maybeID, users, checker.Contains(maybeID, t.IntLit(5)))
```

- A type belongs to its arena; `Import` copies it into another.
- `Arena.FromDoc(tag.Type, scope)` converts a doc type; the `types.Scope`
  you pass resolves class names, templates and aliases.
- `Type.Constants()` gives the constant scalars among the values of a type, and
  `Type.Constant()` whether these are all.
- `Type.Prefix()` gives the literal text every string of the type starts with
  (up to `types.PrefixLimit` bytes): the text itself for a literal, and for a
  built string such as `__NAMESPACE__ . '\\' . $name` or `sprintf('App\%s', $name)`
  the known start. PHPStan does not keep it, so printing, comparing and
  containment ignore it, and it is dropped when the string is put in an array
  or a type argument.

## Codex

`codex.Scan` reads a file's classes, members and functions with native and
doc types; `codex.New` makes a codebase over the index that follows
inheritance, traits and templates. An anonymous class is recorded under the
name `class@anonymous<path>:<offset>`, built from the path given to `Scan` and
the byte offset of its declaration, so `Scan` must get the same path as
`Codebase.Set`; `codex.AnonymousClassName` builds such a name and
`codex.ParseAnonymousClassName` takes one apart. `TraitUsers` lists the
classes using a trait, directly or through other traits, and
`TraitUsersWithin` only those in the files a filter accepts.

`Subtypes` lists the classes, interfaces and enums that extend or implement
one, through others and through names given by `class_alias` too, and
`Overrides` the methods that may run in place of one when the object is of a
subtype. `Having` lists the classes whose objects have a method. All tell whether that is
all of them: it is not while classes are read on demand. `Below` gives the users of a
trait too, and each declaration of a name that is declared more than once.

```go
overrides, all := cb.Overrides(`App\Shape`, "area")
for _, look := range overrides {
	fmt.Println(look.Declaring().Name(), look.Member().File().Path())
}
```

`File.Around(offset)` gives the class and the function or member that hold a
position in the source.

`codex.New` scans PHP's own declarations once per process. A caller with a
cache can keep them there with `codex.EncodeBuiltins` and pass what
`codex.DecodeBuiltins` reads back to `codex.NewWithBuiltins`. The symbol table
that `project.New` builds of them is kept the same way, with
`builtins.EncodeTable`, `builtins.DecodeTable` and `project.NewWithBuiltins`.

```go
dst := types.NewArena()
repo, ok := cb.Class(`App\Repositories\UserRepository`)
if !ok {
	return errors.New("UserRepository is not declared")
}
if all, ok := repo.Method("all"); ok {
	fmt.Println(all.Declaring().Name(), all.Type(dst))
	for p := range all.Params() {
		fmt.Println(p.Name(), p.Type())
	}
}
fmt.Println(cb.Expand(dst, dst.ClassConst(`App\Order`, "STATUS_*")))
```

`Fitting.Misfits` tells by the rules of PHP why a method cannot override another, or why
the new version of a function does not take the calls that the old one took; `Renames`
adds the parameters that calls by name miss:

```go
// Does a method of a new version still take the calls that the old one took?
func breaks(before, after *session.Session, class, method string) {
	before.Read(func(was session.Declarations) {
		after.Read(func(is session.Declarations) {
			fits := codex.NewFitting(types.NewChecker(is), token.PHP85)
			old, _ := was.Class(class)
			now, _ := is.Class(class)
			wanted, _ := old.Method(method)
			given, _ := now.Method(method)
			for misfit := range fits.Misfits(given.Signature(), wanted.Signature()) {
				fmt.Println(method, misfit)
			}
		})
	})
}
```

When a file changes, update the index first, then the codebase:

```go
index.Set(path, table)
for _, class := range cb.Set(path, codex.Scan(path, tree, src, resolved, table)) {
	fmt.Println("reanalyze users of", class)
}
index.Remove(deleted)
cb.Remove(deleted)
```

- `Set` and `Remove` return the lower-case names of the classes the change
  touches, including every class built on them. A builtin class is among them
  when a class begins or ceases to extend it and `Extended` was asked for it.
- A `Lookup` gives types on the class looked up: templates bound, `static`
  bound, doc types inherited. Its `Type(dst)` copies into `dst`.
- Lookups may run on many goroutines; `Set` and `Remove` must not run
  alongside them.
- `scan.Issues()` lists doc types that did not convert.

## Analyzer

```go
cfg := analyzer.Configure(analyzer.DefaultLevel)
cfg.Severities[analyzer.UnusedVariable] = analyzer.Warning
cfg.Strict |= analyzer.StrictFloats
a := analyzer.New(cb, cfg)
for _, issue := range a.File(analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}).Issues() {
	fmt.Println(issue.Span, issue.Code, issue.Message())
}
```

- Levels are PHPStan's 0 to 9; `DefaultLevel` is 8. Optional codes
  (`UnusedVariable`, `UnusedParameter`, `UnusedClosureParameter`,
  `MissingThrowsDocblock`, `DeprecatedUsage`, `UnusedLabel`, `UnusedPragma`) are off until given a severity.
- These optional codes give hints at likely mistakes, which no level, strict,
  Psalm or proof rule turns on:
  - `SwappedArguments`: two arguments named exactly as each other's parameters, as in
    `tree($node, $index, $size)` for `tree($node, $size, $index)`. Not reported where the
    function also makes the call in the right order, or where the name of the
    caller or callee says so, such as `reverse`.
  - `ChangedBehaviour`: a call that does something else since a version of PHP, up to the
    configured one: `range()` since 8.3, also where it warns since then, and `ksort()` and
    `krsort()` of integer and text keys since 8.2.
  - `ExponentialPattern`: a literal pattern that takes exponentially long on some
    input, which the message gives. PHP gives up on it, so `preg_match()` returns
    `false` and a filter that refuses what matches lets it through.
  - `OpenTransaction`: a transaction that a `catch` rolls back for exceptions only,
    while code within it may throw an `Error`.
- `Config.Features` turns on PHPStan's bleeding-edge behaviour (`BleedingEdge`):
  `FeatureStaticVariablesFromUsages` types a `static` variable from what the
  body assigns to it instead of `mixed`. `FeatureReportLoopOverwrites` reports
  a value that only the next iteration of the loop overwrites. The others each
  gate the codes of one bleeding-edge rule: dynamic member names, unnecessary
  `??`, `switch` cases, sorts without effect, replacement counts, haystack
  values, `bool` types that only ever hold one value, assignments to a variable
  a `foreach` left bound by reference, `DateInterval` durations, unused
  parameters of functions and private methods, closure captures that only feed
  unused values, internal symbols used from another root namespace, imported
  type aliases that use a class template, and overrides
  that assert less than the method they override.
- `FeatureFixVersion` takes `PHP_VERSION_ID`, `PHP_VERSION` and its parts to be those
  of the codebase's version, also in comparisons and `version_compare()`, and so
  finds the branches that this version never runs. It is off by default, as code
  for PHP 8.1 may run on 8.4 too.
- `FeatureInferUndeclared` reads bodies for the types that neither native
  declarations nor docblocks give: what functions and methods return, what
  private properties hold and what private methods are passed. `Configure` turns it
  on; clear it for reports from declared types alone. `EnableProofRules` turns it
  off, as such a type is no declaration to prove from; set it afterwards to have
  both. What a body gives counts only where that body is certain to run, so
  not for a method that a subclass may override. A method that is called on an
  object of a known class is read as that class runs it, unless more than 16
  classes extend the one that declares it. An `include` of a file whose path is known
  gives what the code of that file returns and leaves in its variables. Where a body only hands an
  undeclared parameter on, as in `return [$value]`, or returns what calling it gives,
  as in `return $callback()`, what it returns follows what each call passes. Where it uses one for what it returns,
  as in `return $value->name`, `return new $class()` or `return $a + $b`, it is read once more for each kind of
  arguments that calls pass, unless it is longer than 4 KiB or has static variables. `FailingArgument` reports a
  call that passes what the body surely throws an `Error` for, as `run(null)` does with
  `function run($job) { return $job->run(); }`: only what every run of the body does before anything else can end it
  counts. Calls of PHP's own functions are reported too, for the values that PHP was seen to refuse whatever else is
  passed, which `builtins.RefusedBy` tells. The proof rules report it too, reports from declared types alone do not, as
  PHPStan and Psalm know no such rule. A union that inference joins itself passes where one of its
  members does; one that a declaration in the body or an argument gives is as strict
  as it was, and with the proof rules every one is. Bodies in other files are read
  when `Config.Load` gives them. The first run over code without types takes
  about twice the work; analyzers of the same codebase share what is found until
  a file changes, or, when `Config.Inferences` is set, until its `Forget` is told
  which files are to be analyzed again; a session does that. `Config.Asked` is told which files the analysis of a file rests
  on, and `Input.Asks` keeps what its code asked the codebase for:
  `Codebase.Changed` tells after an update whether any of that is another. Arithmetic on values that PHP may throw for gives what it computes with the
  others, where it is `mixed` otherwise. A call that returns shows that a
  variable passed to it had a value its native parameter type takes, and a method
  call that a nullable variable held an object. A variable of unknown type stays
  unknown when that says no more than that it is an array, or the class or
  interface of an object, which may have members beyond those. It also stays
  unknown when a `string` parameter took it without `strict_types`, since some
  builtin classes convert to a string without being `Stringable`. In both cases
  it is known to be no array where the parameter takes none. An unknown array key
  that is neither an array nor an object is not reported. What
  `Reflection`, `unserialize` and `PDO::FETCH_CLASS` write into private
  properties is not seen.
- `Config.EnableStrictRules` turns on the codes that match phpstan-strict-rules,
  and `Config.EnablePsalmRules` those only Psalm has, such as missing types on
  closures. No level includes either.
- `Config.EnableProofRules` reports what the analyzer otherwise takes on trust:
  integer arithmetic that can overflow to a float, reads of array and string
  offsets nothing shows to exist, writes to a string at what may be a position
  before its start, what an iterator gives past its end, string keys PHP may
  turn into integers,
  `@var` tags the value does not bear out, returns that a conditional
  `@return` type may not allow, results of builtins that PHP declares can be
  `null` or `false` although their type says otherwise, and properties left
  unset. It reports every `Error` a call or operator can throw that nothing
  catches or declares, such as a `ValueError` for a negative `str_repeat` count
  or a colour above 255 (`codex.Accepting` has the values each builtin takes;
  not the `ValueError` file functions throw for an empty path or one with a NUL
  byte), calls through a `callable` or `Closure` without a signature, method,
  property and variable names only known at run time, floats cast to `int` that
  may be out of range, readonly properties that may be written twice, and
  operands of `**` that may not be numbers, `new` on a string or on a
  `class-string` of a class that is abstract or whose subclasses may change
  the constructor, and exceptions no `@throws` declares. It also turns on every `Strictness`, so `mixed` is reported wherever it
  is used. Code that only a docblock keeps from running, as after an `if` that
  covers a documented union or a call of a method with `@return never`, is
  analysed with the types PHP itself keeps to. A bound, an `isset`, a `count`
  comparison or a comparison with another integer counts as proof. The `false` or `null` a builtin returns on
  failure, which PHPStan lets pass in `__benevolent` types, has to be checked.
  What is known of a property does not outlive code that may write it: a call
  that is not `@phpstan-pure` and whose body can do more than read, an
  iteration of an object, a `yield`, or a write to the same property of what
  may be the same object. Readonly properties, and private ones that no
  reachable method writes, keep what was shown. A private one that is written
  stays set where no code of its class makes it null or unsets it, and keeps
  the items it has where none takes any out. The same goes for a protected one
  of a final class without a parent. Not seen are writes by `Reflection`,
  `unserialize`, a closure bound to the class, or `array_walk()` and
  `ArrayObject` over the object, and a constructor, destructor, `__clone()`,
  `__wakeup()` or `__unserialize()` that code outside of the class calls by
  name on an object that lives on. In a function that assigns more than sixteen
  references it is not seen that the destructor of what is written over through
  one of them writes the same place. One thing is taken on trust and said where
  it starts: code that PHP runs by itself, from
  `spl_autoload_register`, `set_error_handler`, `ob_start`,
  `header_register_callback`, `register_tick_function` or `pcntl_signal`. What
  such a handler writes is not looked for where PHP may run it, so registering
  one that may write is reported.
  Another is taken on trust everywhere: that the keys of an array do not reach
  `PHP_INT_MAX`, after which `$list[] = $item` throws an `Error`. It is reported
  only where the array is known to have that key: written as the constant, or
  as a literal, which is reported without the proof rules too.
- Each code has a Psalm-style name (`ParseCode`) and maps to the PHPStan
  identifiers (`PHPStanIdentifiers`) and Psalm issue types
  (`PsalmIssueTypes`) it covers. CI compares it on the Laravel and Symfony
  corpus with PHPStan 2.4 at level max with strict-rules and bleeding edge
  (100% precision, 99.1% recall), at levels 5, 8 and 9 for the per-level
  gating, and with Psalm 7 at errorLevel 1 (100% precision, 91.3% recall),
  and checks each run per code and identifier.
- `Input.Scan` must be the scan the codebase holds for that file. The same
  holds for what `Config.Load` returns; it is asked again once the codebase
  holds a new scan for the path, and a stale one panics. It may return an empty
  `Input` for a file whose bodies are not at hand: only its declarations count.
- Trait methods are analysed once per using class in the codebase;
  `Config.Analysed` restricts those classes to the files being analysed.
- `Issues()` is valid until the analyzer's next call.
- An `Analyzer` serves one goroutine: make one per goroutine over the same
  codebase.
- `a.Inspect(in, arena)` also records every expression's type
  (`TypeOf`, `TypeAt`; a string returned by a function or static method has
  the `Prefix()` its body builds, when the body is in the file or `Config.Load`
  is set, unless a subclass may override a method called on `static`), the variables in scope (`VariablesAt`), the
  narrowed paths such as `$job->handler` or `$list[$key]` at a statement
  (`Paths`, named like variables, without the leading `$`; also the properties
  a setter called on the object leaves holding its arguments, until a call that
  may write them, which PHPStan does not narrow, so expression types and issues
  do not use them) and the
  members each call runs (`Callees`: per receiver class, the method found on
  it, a `__call` it falls back to, or the declared method a `Methods`
  extension forwards to); `File` records none and is cheaper. What the code uses is
  worked out when it is first asked for, by an analyzer that `Config.Lend` gives or a
  new one; `a.InspectUses(in, arena)` does it at once.
  `OffsetExists(fetch)` says whether an array offset read finds its offset on
  every array it reads, so it cannot yield `null` with a warning;
  `Enforced(node)` says whether PHP enforces the node's type: for a parameter,
  its type is its native type alone, with nothing narrowed by a docblock, an
  inherited `@param` or closure usage; for a property fetch or a function,
  method or static call, the fetched or returned type is exactly the native
  declaration of every property or callee it resolves to, with nothing from a
  docblock, an extension or flow narrowing.
  `NativeTypeOf(node)` gives the type PHPStan's `Scope::getNativeType` gives:
  what the node's type would be with every PHPDoc ignored, `mixed` when native
  declarations say nothing.
- `Issue.RestsOnPHPDoc()` says whether a condition that never changes, a needless
  `?->` or a needless `array_values` is only known from PHPDoc. Dropping those
  issues gives PHPStan's `treatPhpDocTypesAsCertain: false` for them.

Comments suppress issues as PHPStan, Psalm and mago spell them:
`@phpstan-ignore-line`, `@phpstan-ignore-next-line`, `@phpstan-ignore
argument.type`, `@psalm-suppress PossiblyNullReference`, `@mago-expect
analysis:undefined-variable`. `Config.Pragmas` limits which tools' comments
count. A baseline filters known issues:

```go
var baseline analyzer.Baseline
baseline.Add(path, a.File(in).Issues())
var saved bytes.Buffer
if _, err := baseline.WriteTo(&saved); err != nil {
	return err
}
known, err := analyzer.ReadBaseline(&saved)
if err != nil {
	return err
}
fmt.Println(len(known.Filter(path, a.File(in).Issues())), "new issues")
```

### What code uses

`Result.Uses(node)` tells what a node runs, reads and writes, once `Inspect`
has seen it: also what PHP calls without a call being written, such as
`__toString` for `"$object"`, `offsetGet` for `$object['key']`, the methods of
an iterator for `foreach`, a property hook or a destructor, and functions and
methods named by strings and arrays that are passed as callables.

```go
// What does each piece of code run, read and write, also where PHP calls something unasked?
func uses(s *session.Session) {
	s.InspectAllUses(func(path string, seen session.Inspection) {
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			for _, use := range seen.Uses(n.ID()) {
				fmt.Println(n.Span().Text(seen.Src), use.Kind, use.Class, use.Name, use.Why)
			}
			return true
		})
	})
}
```

- `Use.Declared` gives the member of the project or of PHP that a use is of.
- A node has one use for each class its object may have. A use without a name
  (`Known` is false) stands for whatever else may run or be touched there, as by
  `$name()` for any string, so a node without one runs nothing that is not
  listed, as far as its types are right. Only class loaders and error handlers
  are left out, which may run anywhere. `Why` tells what is missing, as
  `UnknownClass` for a method of a `Class` that is not declared, and `Method` which
  method that is.
- The body of a function, and the program for a file, has uses of the kind
  `UseRelease`: the destructors that may run when it lets go of its variables and
  of what it was given by calls, also those of the objects that these hold in their
  properties. There are none in a project without destructors.
- An `include` has a `UseInclude` with the path of the file, whose nodes tell what
  running it does, and one that is not known where the path or the file is not.
- A callable handed to a builtin that calls it at once is both a `UseCallable` and
  a `UseImplicitCall`.
- A method is the one the class of the expression has. An object of a subclass
  may run another: `Codebase.Overrides` lists those.
- `$f()` has a use for each closure of the function that `$f` may hold, by the ID of
  its `ast.Closure` or `ast.ArrowFunction` in `Closure`. A closure that comes from
  elsewhere is not known.
- `Callees(node)` gives only the calls that are written.
- `Result.Throws(body)` gives the classes that may leave a function, by the ID of
  its body, with the errors PHP is known to raise in it, and a `ThrowsExtent`:
  `ThrowsOpen` when it runs something that does not say what it throws, such as a
  function without `@throws` or an included file; `ThrowsStated` when all of it says
  so, but an `Error` for a value that a tag got wrong may be missing; and
  `ThrowsAll` when PHP's own types show that nothing else can leave. What PHP's own
  functions throw is known for those that `builtins.ThrownBy` lists.
  `Result.ThrowsBesides` gives the code apart that keeps it from being told, and
  `Session.Throws(member)` goes into that code, through files, overrides and the
  `catch` around each call. Of code that runs itself again it stays open.
- `Result.Origins(expr)` follows an expression back to what may have made its value,
  as far as the function goes: `$x` to the expressions it was assigned, through `??`,
  `?:`, `match` and the variables a closure captures, or to its `ast.Param`, and
  tells whether these are all. They are not where something may write the variable
  without naming it, as a reference, `$$name`, `extract()`, `global` or an included
  file that is not known. One that is known only does so to the variables it names.
- `Result.Text(expr)` splits the text an expression has into its parts, as for the
  path of an `include` or the name in `new $class` and `$object->$name`:
  `__DIR__ . "/lang/$name.php"`, also from a variable, is a `consteval.PartDir`,
  `/lang/`, the expression `$name`, whose type tells the rest, and `.php`.
- `Result.Reach(stmt)` tells whether control may get to a statement: `Reached`,
  `Unreached` also for a branch whose condition PHP's own types show to never hold,
  or `ReachedAgainstTags` where only a docblock says so. It is `Unreached` too after
  `include` or `require` of a file that always exits, which no rule reports.

`Session.Effects(function)` tells what running a function may do, by itself and by
all it calls: the properties it reads and writes, printing, exiting, global and
static variables, the files it includes, the functions of PHP it runs, and code that
is not known. It follows overriding methods, closures, hooks and included files, and has
nothing for a function that only gives a result. Of PHP's own functions it
leaves out those that `builtins.Effectless` knows: the ones PHP's source marks
as safe to run while compiling. The rest it names, `strlen` too.

`Session.SymbolsAt(path, offset)` gives the classes, functions, constants, members
and variables that a name in the code or a docblock stands for, `Session.Declaration(symbol)` where one
is declared, and `Session.References(symbols...)` where the project declares and uses
them. A rename is to write the new name at each `ReferenceDeclares` and
`ReferenceNames`: they span the name alone, also in docblock types, in callables like
`[$object, 'name']`, in imports and in named arguments, and take
in every method that overrides, implements or is overridden. `ReferenceImplies` is a
use without the name, as under an alias or by `$object->$name`, and
`ReferenceMayName` the same name on an object of an unknown class.

A variable is a symbol with the code that has it as its `Scope`: a function, a closure,
or the file for code outside of them. What a closure takes by `use` and an arrow
function from the code around it is the same variable. A parameter comes with its
`@param`, its named arguments and the property that it is where it is promoted. What
may use any variable, as `$$name`, `extract()`, `compact($names)`, `eval()` and an
`include` do, is a `ReferenceMayName`: without one the list is complete. So are the
places of a global variable in other files and functions, as nothing tells which files
run together.

`Session.CompletionsAt(path, offset, prefix)` gives what can stand at a position, also in code
that is not finished: each symbol with its type. After `->` and `::` these are the members
that the code there may use, with the templates of the object filled in, after `new`,
`extends` and in a type the classes that fit, and in an expression the parameters
an argument can still name, the variables that are set, functions, classes and
constants. `Possibly` marks a variable that may not be set and a member that not
every class of the object has. A third argument narrows them to the names that begin
with it, whatever their case, with or without their namespace; pass what is typed so far.

`Session.Graph()` answers what is reached from given code: `From(entries...)` walks the
uses, through closures, overriding methods, hooks, included files and the code of the files that
are loaded, and gives each step with the one that led to it (`Way`) and the places
where something unknown is used (`Open`), with the reason in `Use.Why`. A method called on
a value without a type leads to every method of that name. The project is taken as
installed: without its dependencies each call on an object of theirs is open, as
`UnknownClass`. Code that no walk reaches is dead unless `MayReach` gives an open end that may lead to it, and a test needs to run again if
its walk reaches the changed file. A class that is only named in a string is no use.

`Session.Flow()` follows values through the whole project. `Origins(path, expr, follow)`
gives all that an expression may be or be made of, and `Reaches` the other way all that may
get its value: through variables, parameters with named, spread, default and
by-reference arguments, what functions return, yield and throw, properties, constants,
globals, captured variables, included files and the items of arrays, by their key where that is
known. Each `FlowStep` has its place and its `Kind`; `Way(step)` gives the steps to it, by
the call that a function was entered by and no other. `FlowComputes` is a value
that is made of the other, as `trim($x)` or `"a $x"` is: `follow` decides whether to go on
from a step. `Open` has the places where something unknown may give or take the value, with
the reason, each once; without one the answer is complete but for two things: what `$x`
decides, as in `$x ? 1 : 2`, and what is written to a file, a database or the output buffer and
read back. `unserialize()` may write the properties of the classes that `allowed_classes` lists, or
of all that PHP can unserialize. The first question reads the file it is about, one
that leaves it by a parameter or a property all files, and what was read stays for the next.
`Inspection.ParameterAt(offset)` gives the function that has a parameter, and its place there.

### Extensions

Extensions teach the analyzer what code does at run time. Each
`analyzer.Extender` in `Config.Extenders` builds an `analyzer.Extensions` when
`analyzer.New` runs, so every `Analyzer` owns the state its extensions cache
and one `Config` serves Analyzers on several goroutines. Each field of
`Extensions` takes implementations of one interface:

| Field | Interface method | Gives |
| --- | --- | --- |
| `ReturnTypes` | `ReturnType(Call) (Type, bool)` | the return type of a call |
| `ParameterOuts` | `ParameterOut(Call, arg) (Type, bool)` | a by-reference argument's type after the call |
| `ParameterTypes` | `ParameterType(Call, param) (Type, bool)` | a declared method parameter's type in place of the signature's, for checking arguments and typing closures passed to it |
| `Specifiers` | `Specify(Call, AssertKind) []Narrowing` | narrowing when the call is a condition |
| `ClosureThis` | `ClosureThis(Call, arg) (Type, bool)` | `$this` in a closure argument |
| `SelfOuts` | `SelfOut(Call) (Type, bool)` | the receiver's type after the call |
| `Methods` | `Method(dst, MemberAccess) (ResolvedMethod, bool)` | methods a class has at run time, and the declared method each forwards to |
| `Properties` | `Property(dst, MemberAccess) (Type, bool)` | properties a class has at run time |
| `PropertyTypes` | `PropertyType(dst, MemberAccess, declared) (Type, bool)` | a refined declared property type |
| `ArrayAccesses` | `ArrayAccess(Class) (Class, bool)` | the `ArrayAccess` class behind a type that does not extend it |
| `Generics` | `TypeArguments(Class) int` | how many type arguments a class takes that declares no templates |
| `ClosureParams` | `ClosureParams(Call, arg) ([]Type, bool)` | the parameter types of a closure argument |
| `Globals` | `Global(dst, name) (Type, bool)` | the type of `global $x` |
| `Contracts` | `Contracted(Callee) bool` | functions whose unused parameters a contract requires |
| `Checks` | `CheckCall(Call)` | issues on a call |
| `Guards` | `Guards(Call, AssertKind) []Guard` | facts that hold where the call's condition does |
| `Declarations` | `CheckDeclaration(Declaration)` | issues on each class, method and function |

Call hooks also implement `Callees()`, naming functions or class methods
(matched without case). A container whose `get()` returns the service
class and reports ids no `has()` guards:

```go
const topicService = "service"

var unguardedService = analyzer.RegisterCode(analyzer.CodeSpec{
	Name:    "unguarded-service",
	Format:  "service %q is used without has()",
	PHPStan: "app.unguardedService",
})

type container struct{ services map[string]string }

func (container) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: `App\Container`, Name: "get"}, {Class: `App\Container`, Name: "has"}}
}

func (c container) ReturnType(call analyzer.Call) (types.Type, bool) {
	id, ok := serviceID(call, "get")
	if !ok || c.services[id] == "" {
		return types.Type{}, false
	}
	return call.Arena.Named(c.services[id], types.Exact), true
}

func (container) Guards(call analyzer.Call, when codex.AssertKind) []analyzer.Guard {
	id, ok := serviceID(call, "has")
	if !ok || when != codex.AssertsIfTrue {
		return nil
	}
	return []analyzer.Guard{{Topic: topicService, Subject: id}}
}

func (container) CheckCall(call analyzer.Call) {
	if id, ok := serviceID(call, "get"); ok && !call.Guarded(analyzer.Guard{Topic: topicService, Subject: id}) {
		call.Report(unguardedService, 0, id)
	}
}

func serviceID(call analyzer.Call, method string) (string, bool) {
	if call.Callee.Name != method || len(call.Args) == 0 {
		return "", false
	}
	return call.Args[0].StringValue()
}

func withContainer(cfg analyzer.Config, services map[string]string) analyzer.Config {
	c := container{services}
	cfg.Extenders = append(cfg.Extenders, func() analyzer.Extensions {
		return analyzer.Extensions{
			ReturnTypes: []analyzer.ReturnTypeExtension{c},
			Guards:      []analyzer.GuardingExtension{c},
			Checks:      []analyzer.CallCheckExtension{c},
		}
	})
	return cfg
}
```

- Call `analyzer.RegisterCode` at package initialization, before
  `Configure`; the code then follows levels, severities, suppressions and
  baselines. `Report` takes an argument index or `analyzer.WholeCall`.
- Every check for a callee runs once per call, whatever extension types it.

## Plugins

A plugin is a `plugins.Plugin`: a name, the Composer packages it applies to and a
function that reads a `plugins.Project` once, without running PHP, and returns
`plugins.Facts`: sources to declare, add or leave out, classes to supply, and the
analyzer extensions for a codebase. A session does the rest. Every package under
`plugins/` has the same shape:

- `Plugin(options...)` gives the `plugins.Plugin`.
- Framework packages also have `Discover(project, options...)`, which returns an
  `*App` with what it found, and `app.Extend(cb)`, its `analyzer.Extender`.
  Library packages have `Extend(cb)`.
- `laravel.Find` gives what one file tells the Laravel plugin, which has
  `Encode` and `DecodeFindings`. `laravel.DiscoverHeld` takes such findings
  from the caller and reads only the files it has none for.
- `Plugin.Reads(src)`, where a plugin has it, tells whether discovery reads a
  source with that text. Keep the answer per file and leave the others out of
  `Project.Sources`; serve text already in memory through `Project.Host.FS`.

Write your own the same way:

```go
func containerPlugin() plugins.Plugin {
	return plugins.Plugin{
		Name:     "acme",
		Packages: []string{"acme/container"},
		Discover: func(p plugins.Project) (plugins.Facts, error) {
			services, err := readServices(p.Host.FS, p.Autoload.Dir())
			if err != nil {
				return plugins.Facts{}, err
			}
			return plugins.Facts{Extend: func(*codex.Codebase) analyzer.Extender { return extender(services) }}, nil
		},
	}
}
```

Without a session, read the project and give the extenders to the analyzer:

```go
func newAnalyzer(cb *codex.Codebase, root project.Root) (*analyzer.Analyzer, error) {
	p, err := plugins.Read(root)
	if err != nil {
		return nil, err
	}
	app, err := doctrine.Discover(p)
	if err != nil {
		return nil, err
	}
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{app.Extend(cb), phpunit.Extend(cb)}
	return analyzer.New(cb, cfg), nil
}
```

`Extend` is called again when the codebase changes, as a session does. The other
`Facts` a plugin returns must then be applied by hand too, before analyzing:
index and scan `Declared` at its `Path`, add `Sources`, drop `Excludes`, and pass
`LoadOrder` to `index.SetLoadOrder` and `Classes(index)` to `cb.SupplyClasses`.

| Package | Types and reports |
| --- | --- |
| `laravel` | auth users, Eloquent builders, scopes, relations (also untyped ones, from the model their body names), `Attribute` accessors, model events, model columns from the migrations (with those `loadMigrationsFrom()` registers; `app.Migrations()` gives them) with their casts (`$casts`, `casts()`, or with the option `ParseModelCastsMethod` only the first array it returns), the same on a class with the model as `@mixin`, factories, macros, facades bound in providers and what `app('key')`, `make('key')` and `$app['key']` return, as Larastan; the option `ReportUnknownBuilderMethods` reports a method an Eloquent builder with a known model does not know, unless the sources may add one to a builder at run time (a macro of that name, a `mixin()`, a macro whose name or call the code computes) or declare a query builder of their own; it is off by default because Laravel also runs files that are not among the sources; `app.Facades()` lists the facades it resolved and `app.FacadeRootNamed(class)` the root of one, `app.Concrete(abstract)` names the class the container builds, `laravel.CastType(arena, cb, cast, column)` types a cast, with a zero `Column` when none is known |
| `symfony` | container services, parameters, console input, forms, messenger; unknown options and private services |
| `doctrine` | repositories, magic finders, query results; unknown fields and DQL classes |
| `wordpress` | core functions by argument, filters, globals; hook callback arity, action and filter returns |
| `drupal` | services, entity storages, queries, fields; `\Drupal` calls where injection is possible |
| `magento` | generated factories and proxies, ObjectManager, `DataObject` magic |
| `cakephp` | tables, finders, associations, behaviors, entity properties |
| `codeigniter` | `model()`, `config()`, `service()`, model results, entities |
| `yii` | `Yii::$app` components, containers, ActiveRecord, relations |
| `laminas` | service and plugin managers, controller plugins, view helpers |
| `nette` | DI services, components, validators, `Html` magic |
| `phpunit`, `mockery`, `prophecy` | mocks, stubs, prophecies, assertion narrowing; data provider checks |
| `assert` | narrowing after webmozart/assert and beberlei/assert |

`symfony.Container(path)` reads that compiled container in place of the one in
`var/cache/dev`. With `symfony.VaryingContainer()`, `has()` and
`hasParameter()` stay `bool` instead of what that one container answers.


## Development

The tools come from the Nix flake (`nix develop`, or `direnv allow`).

```sh
just check     # vet, lint, test, build
just test      # test in Docker; takes the arguments of go test, as in just test ./analyzer -update
just compare   # install the corpus, then test all but soundness and the builtins
just soundness # compare what PHP gives with the types of fixtures
just generated-programs # compare it with the types of generated programs
just difftest  # run PHPStan and Psalm over the corpus and compare with them
just builtins  # call every builtin and compare what PHP gives with its type
```

The tests run in the image of `docker/Dockerfile`: Go, and PHP with the
extensions the builtin stubs describe, installed with PIE. `internal/soundness`
calls every builtin function there and checks its result against the inferred
type. `testdata/absent.txt` in that package lists the builtins the image lacks.
It also boots an app of every framework and test library that `plugins`
describes and compares each value with what the plugin says of it;
`testdata/unrunframeworks.txt` lists the assignments no run reached.
`just in-image` runs any other command in the image.

Outside the image `go test` skips that package. The comparison tests run each
PHP named in `PHP_TOKENIZERS`, separated by `;`; without the corpus or a PHP
they skip locally and fail in CI:

```sh
PHP_TOKENIZERS='php;docker run --rm -i -v /tmp:/tmp:ro php:7.4-cli php' go test ./lexer ./parser
```

## License

MIT.

## Credits

The lexer and parser were first written for the
[Tusk PHP language server](https://github.com/Tusk-PHP/lsp) and split out of
it with their history.
