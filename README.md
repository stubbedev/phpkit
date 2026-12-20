# php-parser-go

A Go library that reads and understands PHP without running it: a lossless
lexer, a fault-tolerant parser, name resolution, symbol tables and a project
index that find declarations the way Composer and PHP do, a type model, a
codebase of classes and functions with their native and doc types, and a
static analyzer with PHPStan and Psalm semantics and plugins for the major
frameworks. It is a library only; there is no CLI.

The lexer matches `token_get_all` and the parser matches PHP's grammar for
PHP 7.4 and 8.0 to 8.6, version by version, with `short_open_tag` off (`<?`
is inline HTML). CI checks both against real PHP binaries over the Laravel
and Symfony sources, and the operator trees against nikic/php-parser.

```sh
go get github.com/stubbedev/php-parser-go
```

## Packages

| Package | Use it to |
| --- | --- |
| `token` | Name token kinds and PHP versions (`token.PHP74` to `token.Latest`) |
| `lexer` | Turn source into tokens that cover every byte |
| `ast` | Read the syntax tree: node views, spans, `ast.Walk`, line and column mapping |
| `parser` | Build a tree from source, once or incrementally while it is edited |
| `cursor` | Find the call argument, array key or member access at an editor's cursor |
| `names` | Resolve every class, function and constant name to its fully qualified form |
| `phpdoc` | Parse doc comments and their PHPStan and Psalm types |
| `symbols` | List what a file declares and includes |
| `consteval` | Evaluate constant expressions without running PHP |
| `composer` | Read a project's Composer autoload rules and find a class's file |
| `hostfs` | Read absolute host paths through an `fs.FS` and compare them as the host does |
| `project` | Map every class, function and constant of a project to the file that declares it |
| `builtins` | Get the functions, classes and constants each PHP version and common extensions provide |
| `phpfile` | Read the arrays and calls of config files, as framework discovery needs |
| `laravel` | Read the facade aliases a Laravel app registers when it boots |
| `types` | Build, combine and compare PHP types as PHPStan and Psalm write them |
| `codex` | Get classes, members and functions with their types, across inheritance and templates |
| `analyzer` | Report type errors in function bodies, and get the type of any expression |
| `plugins/...` | Give the analyzer the run-time behaviour of Laravel, Symfony, Doctrine, WordPress, Drupal, Magento, CakePHP, CodeIgniter, Yii, Laminas, Nette, PHPUnit, Mockery, Prophecy and the assert libraries |
| `plugins/extension` | Build analyzer extensions from shared adapters, as the plugins do |

## From a project to issues and types

Index a Composer project, analyze every file and ask for the type of an
expression at a line and column, as a language server would:

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const version = token.PHP84

type file struct {
	path  string
	input analyzer.Input
}

func main() {
	root, cursorFile := os.Args[1], os.Args[2]
	fsys := hostfs.OS()

	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: os.LookupEnv}, root)
	if err != nil {
		log.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		log.Fatal(err)
	}

	index := project.New(autoload, version)
	cb := codex.New(index, version)
	files := make([]file, 0, len(sources))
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
		scan := codex.Scan(tree, src, resolved, table)
		cb.Set(path, scan)
		files = append(files, file{path, analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}})
	}

	a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
	for _, f := range files {
		lines := ast.NewLines(f.input.Src)
		for _, issue := range a.File(f.input).Issues() {
			line, col := lines.Position(issue.Span.Start)
			fmt.Printf("%s:%d:%d %s: %s\n", f.path, line+1, col+1, issue.Code, issue.Message())
		}
	}

	for _, f := range files {
		if !hostfs.Same(f.path, cursorFile) {
			continue
		}
		offset, ok := ast.NewLines(f.input.Src).UTF16Offset(f.input.Src, 9, 15)
		if !ok {
			log.Fatal("cursor is past the end of the line")
		}
		result := a.Inspect(f.input, types.NewArena())
		node, typ := result.TypeAt(offset)
		fmt.Printf("%s is %s\n", node.Span().Text(f.input.Src), typ)
		for _, v := range result.VariablesAt(offset) {
			fmt.Printf("$%s: %s\n", v.Name, v.Type)
		}
	}
}
```

Each step is described below. The same pipeline serves an editor: keep the
index and codebase, and on each change call `Set` (or `Remove`) on both
and analyze the files that use the changed classes.

## Conventions

- Positions are byte offsets (`ast.Span{Start, End}`); `span.Text(src)` is
  the text. `ast.NewLines(src)` converts to zero-based lines and columns in
  bytes (`Position`, `Offset`) or in UTF-16 code units as LSP counts them
  (`UTF16Position`, `UTF16Offset`). `\n`, `\r\n` and a lone `\r` all end a
  line.
- Paths are absolute native paths (`/srv/app`, `C:\app`) read through an
  `fs.FS` that names them as `hostfs.Name` does; `hostfs.OS()` is the host's
  file system.
- A tree lives outside the Go heap as one block the garbage collector never
  scans. It is freed when its `File` and nodes become unreachable, or at once
  by `File.Close`; a node used after `Close` panics.
- Names compare as PHP compares them: classes and functions without case,
  constants with case except their namespace and `true`, `false`, `null`.
  `names.Key` and `names.SameName` apply the rule.

## Lexer

`lexer.Lex` returns tokens that cover every byte of the source, as
`token_get_all` does; `lexer.LexCode` starts inside `<?php`, and
`lexer.Significant` drops whitespace and comments.

```go
for _, tok := range lexer.Lex(src, token.PHP84) {
	fmt.Println(tok.Kind, tok.Start, tok.End, tok.Text(src))
}
```

- `lexer.AppendLex(buf[:0], src, version)` reuses one buffer across files.
- `lexer.Syntax.Relex` relexes only around an edit (`lexer.Diff(before, after)`).

## Parser

`parser.Parse` builds an `*ast.File`; `parser.ParseCode` parses code without
an open tag. Nodes are read through typed views with an accessor per field;
`ast.As` narrows a node to a view when the kind matches.

```go
func listCalls(src string) error {
	tree, err := parser.Parse(src, token.PHP84)
	if err != nil {
		return err
	}
	defer tree.Close()
	for _, e := range tree.Errors {
		fmt.Println("syntax error:", e.Message, e.Span)
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if fn, ok := ast.As[ast.FunctionDecl](n); ok {
			fmt.Println("function", fn.Name().Span().Text(src))
		}
		if call, ok := ast.As[ast.Call](n); ok {
			fmt.Println("call", call.Callee().Span().Text(src), call.Args().Args().Len(), "args")
		}
		return true
	})
	return nil
}
```

For a tree read once and thrown away, as an indexer reads each file,
`parser.Inspect` lends the tree without copying it out of the parser's
memory and closes it when the callback returns:

```go
err := parser.Inspect(src, token.PHP84, func(tree *ast.File) {
	resolved := names.Resolve(tree, src)
	index.Set(path, symbols.Build(tree, src, resolved))
})
if err != nil {
	return err
}
```

When the target version is unknown, `parser.GrammarsBetween` tries the
newest grammar first and older ones until one parses the file cleanly:

```go
tree, err := parser.GrammarsBetween(token.PHP74, token.Latest).Parse(src)
if err != nil {
	return err
}
defer tree.Close()
fmt.Println("parsed as", tree.Version, "clean:", tree.Clean())
```

- Broken code still has a tree: a syntax error is an entry in `File.Errors`
  and a `Bad*` node, and parsing carries on. A block left open inside a class
  ends at the next visibility keyword, so later methods stay members.
  Accepted-but-warned constructs go to `File.Warnings`. `Parse` returns an
  error only when it cannot get memory.
- `File.Encode` and `ast.Decode` store a tree and read it back about eight
  times faster than parsing; `Decode` returns `ast.ErrStale` or
  `ast.ErrCorrupt` when the bytes do not match the source, version, mode or
  build of this module. The bytes are in the writing machine's byte order.

```go
var buf bytes.Buffer
if err := tree.Encode(&buf, src); err != nil {
	return err
}
cached, err := ast.Decode(&buf, src, token.PHP84, lexer.ModeFile)
if errors.Is(err, ast.ErrStale) {
	cached, err = parser.Parse(src, token.PHP84)
}
if err != nil {
	return err
}
defer cached.Close()
```

## Edits

`parser.NewDocument` keeps what it needs to reparse a changing source
quickly. `Update(src)` takes the new text; `Replace(start, end, text)` takes
an edit whose byte range is known, as an editor reports it. Either returns
the tree `parser.Parse` would build, byte for byte, reusing the statements
and members the change cannot affect.

```go
doc, err := parser.NewDocument(src, token.PHP84, lexer.ModeFile)
if err != nil {
	return err
}
defer doc.Close()
resolved := names.Resolve(doc.File(), src)

start := strings.Index(src, "old")
tree, err := doc.Replace(start, start+len("old"), "renamed")
if err != nil {
	return err
}
src = src[:start] + "renamed" + src[start+len("old"):]
resolved = names.Update(resolved, tree, src, doc.Reused())
fmt.Println(len(tree.Errors), resolved.Len())
```

- The document owns its trees: each update closes the previous one, and
  `Close` frees the last.
- `names.Update` keeps the names of reused subtrees and resolves the rest,
  or the whole tree when an import or namespace changed.
- An edit inside one method of a 20 KB class updates in about 70 µs against
  200 µs for a full parse; a file of many tiny array items gains nothing.

## Cursor

`cursor` answers what an offset is inside: the call argument, attribute
argument, array key or member access, for completion and signature help.

```go
if arg, ok := cursor.CallArgAt(tree, src, offset); ok {
	fmt.Println(arg.Class, arg.Function, arg.Method, "argument", arg.Index, arg.Name)
}
```

## Names

`names.Resolve` resolves every class, function and constant name through
the namespace and `use` imports in effect where it is written, and returns a
table keyed by node ID.

```go
resolved := names.Resolve(tree, src)
for id, name := range resolved.All() {
	fmt.Println(tree.Node(id).Span().Text(src), "->", name.Name, name.Symbol, name.Role)
}
fmt.Println(resolved.Class("Model", offset), resolved.Namespace(offset))
```

- An unqualified function or constant in a namespace that no import covers
  has `Fallback` set: PHP tries `Name` first and `Global()` second;
  `Effective()` picks for you.
- `self`, `parent`, `static`, built-in types and `true`, `false`, `null` are
  not in the table.
- `Table.Class(name, offset)` resolves a name that is not a node, such as one
  in a doc comment. Results match nikic/php-parser's NameResolver.

## Doc comments

`tree.Docs()` lists the doc comments of a file and `phpdoc.Doc.Parse` reads
one into a summary, description and tags. Typed tags carry their type as a
tree, with or without a `phpstan-` or `psalm-` prefix.

```go
var doc phpdoc.Doc
for comment := range tree.Docs() {
	doc.Parse(src, comment.Doc)
	fmt.Println(doc.Prose(doc.Summary))
	for tag := range doc.TagsOf(phpdoc.TagParam) {
		fmt.Println(tag.VariableName(src), tag.Type, tag.Type.Kind())
	}
	for name := range doc.Names() {
		fmt.Println(resolved.Class(name.Text(), name.Span().Start))
	}
	for _, e := range doc.Errors {
		fmt.Println("bad type:", e.Message)
	}
}
```

- A `Doc` reuses its memory for the next comment; copy what you keep.
- A malformed type is an entry in `Doc.Errors`; the tag keeps the text after
  it as its description. Every doc comment of the corpus parses cleanly and
  every type prints back to itself.
- `Doc.Names()` includes template names; the caller knows which those are.

## Symbols

`symbols.Build` lists what a file declares, with resolved names: classes,
interfaces, traits and enums with their members; functions; constants from
`const` and `define()`; `class_alias()` names; and each `require` and
`include` whose path is a constant expression. Types are text with
qualified class names (`?\App\Model|int`).

```go
table := symbols.Build(tree, src, resolved)
for i := range table.NumClasses() {
	class := table.ClassAt(i)
	fmt.Println(class.Kind(), class.Name())
	for j := range class.NumMembers() {
		m := class.MemberAt(j)
		fmt.Println("  ", m.Visibility(), m.Kind(), m.Name(), m.Type())
	}
}
for fn := range table.Functions() {
	fmt.Println(fn.Name(), fn.ReturnType(), fn.Flags()&symbols.Guarded != 0)
}
for inc := range table.Includes() {
	fmt.Println(inc.Kind(), inc.Base(), inc.Path())
}
```

A table needs no tree, so a project index can be stored and loaded without
parsing:

```go
var buf bytes.Buffer
if err := table.Encode(&buf, src); err != nil {
	return err
}
loaded, err := symbols.Decode(&buf, src, token.PHP84, lexer.ModeFile)
if err != nil {
	return err
}
fmt.Println(loaded.NumClasses())
```

- `Num*`/`*At` walk a table by index without allocating; an index past the
  end panics. The iterators (`Classes()`, `Members()`, ...) do the same.
- `Guarded` marks a declaration that only runs while its name is undefined
  (`if (!function_exists('f'))`, `defined('X') || define(...)`).
- An include path built from another file's constants keeps its parts
  (`Parts()`) for the project index to finish.
- `symbols.Parse(src, version)` parses and builds in one call.

## Constant expressions

`consteval` evaluates literals, `.`, `dirname()`, `__DIR__`, `Foo::class` and
arrays. `consteval.Returned` evaluates what a file returns:

```go
value, ok := consteval.Returned(tree, src, resolved)
if !ok {
	return errors.New("config does not return a constant array")
}
if driver, ok := value.Lookup("default"); ok {
	text, _ := driver.Text()
	fmt.Println("default:", text)
}
```

## Composer

`composer.Load` reads a project's effective autoload configuration: the
maps Composer generated in `vendor/composer`, or before `composer install`
the root `composer.json`. `Candidates` lists the files Composer's
`ClassLoader` tries for a class, in order, without touching the disk.

```go
autoload, err := composer.Load(composer.Host{FS: hostfs.OS(), LookupEnv: os.LookupEnv}, root)
if err != nil {
	return err
}
fmt.Println(autoload.Source(), autoload.VendorDir())
for file := range autoload.Candidates(`App\Models\User`) {
	fmt.Println("tries", file)
}
fmt.Println(autoload.ClassesAt(filepath.Join(root, "src", "Billing", "Invoice.php")))

if err := autoload.AddPSR4(`Drupal\node\`, filepath.Join(root, "core", "modules", "node", "src")); err != nil {
	return err
}
```

- The manifest and vendor dir are found as Composer finds them: `COMPOSER`
  and `COMPOSER_VENDOR_DIR`, the project's `config`, then the global
  `config.json`; the vendor dir may lie outside the project.
- `AddPSR4` and `AddClassMap` add rules at run time, as a framework calls
  `ClassLoader`; the index sees them.
- `ClassesAt` gives the class names the rules expect in a file;
  `IncludePaths` and `Files` list Composer's include paths and files.

## Host paths

`hostfs` reads absolute paths through an `fs.FS`, Windows drives and shares
included, and compares them as the host does: on Windows and macOS paths
that differ only in case are the same file.

```go
fsys := hostfs.OS()
err := hostfs.Walk(fsys, root, func(path string, dir bool) bool {
	if dir {
		return !hostfs.Same(path, filepath.Join(root, "vendor"))
	}
	if hostfs.HasSuffix(path, ".php") {
		fmt.Println(path)
	}
	return true
})
if err != nil {
	return err
}
src, err := hostfs.ReadString(fsys, filepath.Join(root, "index.php"))
if err != nil {
	return err
}
fmt.Println(len(src))
```

- `Walk`'s path is valid only during the callback; clone it to keep it.
- `hostfs.Key(path)` is a map key under the host's case rules.
- Any `fs.FS` that names paths as `hostfs.Name` does works, for tests or
  unsaved editor buffers.

## Project

`project.Index` holds the symbol table of every file and picks the
declaration PHP would load for each name. `Workspace.Sources` lists the
files to index: the workspace without the vendor dir, plus the vendor files
the autoload maps name (every `.php` file when `Autoload` is nil).

```go
files, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload, Excludes: []string{"storage"}}.Sources()
if err != nil {
	return err
}
index := project.New(autoload, token.PHP84)
if err := index.Parse(fsys, files); err != nil {
	return err
}
if decl, ok := index.Class(`Illuminate\Support\Str`); ok {
	fmt.Println(decl.Path, decl.Symbol.Kind())
}
if decl, ok := index.Function(`App\helper`); ok {
	fmt.Println(decl.Path, decl.Symbol.ReturnType())
}
if value, ok := index.ConstantValue("ABSPATH"); ok {
	fmt.Println(value)
}
fmt.Println(index.Includes(filepath.Join(root, "index.php")))
```

Keep it current as files change, and tell it about classes no file
declares:

```go
table, err := symbols.Parse(src, token.PHP84)
if err != nil {
	return err
}
index.Set(path, table)
index.Remove(deleted)

index.SetLoadOrder([]string{filepath.Join(root, "index.php")})

index.SupplyClasses(func(name string) (string, string, bool) {
	if name != `App\Generated\UserProxy` {
		return "", "", false
	}
	return filepath.Join(root, "generated", "UserProxy.php"), "<?php namespace App\\Generated; class UserProxy {}", true
})
```

- `Class`, `Function` and `Constant` pick, in order: PHP's own
  (`builtins`), the file Composer's autoloader reaches, the earliest file in
  Composer's `files`, the declaration that runs first from the
  `SetLoadOrder` scripts (following includes), else the only unconditional
  one. `Classes`, `Functions` and `Constants` list them all.
- A `class_alias()` name leads to the original class.
- `Includes` and `IncludedBy` resolve `require`/`include` as PHP does, with
  other files' constants filled in.
- A supplied class is asked for on first lookup and again after any `Set`
  or `Remove`; `Supplied(path)` returns its source.
- The 6202 files of the corpus index in about 90 ms on 8 cores.

## Builtins

`builtins.Table(version)` declares the functions, classes, interfaces,
enums and constants of a PHP version, generated with Reflection on the
official Docker images, plus PECL and unbundled extensions (Redis,
Memcached, MongoDB, PDO drivers, Imagick, ...) from phpstorm-stubs. An index
declares them on its first lookup, so you rarely call this directly.

```go
table := builtins.Table(token.PHP84)
if class, ok := table.Class("ArrayObject"); ok {
	fmt.Println(class.Name(), class.NumMembers())
}
fmt.Println(builtins.Release(token.PHP84), builtins.Extensions(token.PHP84))
```

- Constants whose value depends on the host (`PHP_EOL`, `PHP_OS`) have none.
- A polyfill never shadows a real builtin of the target version; on PHP 7.4
  the polyfill of `str_contains` is the one that counts.

## Config files

`phpfile` reads PHP files whose returned arrays and calls are evaluated
without running PHP, with `env()` defaults, as framework discovery needs.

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
debug, _ := f.BoolItem(config, "debug")
fmt.Println(name, debug)
```

`phpfile.Scan(hostfs.NewReader(fsys), paths, interesting, use)` parses only
the files whose bytes `interesting` accepts and lends each to `use`.

## Laravel facade aliases

Laravel registers its facade aliases (`Route`, `DB`, ...) at run time, so
no file declares them. `laravel.Discover` reads them from the app's
`config/app.php`, the framework's defaults and package discovery, and
`Source()` declares them in PHP to index under `laravel.Path`:

```go
aliases, err := laravel.Discover(fsys, autoload)
if errors.Is(err, laravel.ErrNotLaravel) {
	return nil
}
if err != nil {
	return err
}
table, err := symbols.Parse(aliases.Source(), token.PHP84)
if err != nil {
	return err
}
index.Set(laravel.Path, table)
```

## Types

`types.Type` is a PHP type as PHPStan and Psalm write it, stored as a
24-byte node in a `types.Arena`; a type built twice in one arena is the same
node. `Arena.Union` normalizes as PHPStan does (`true|false` is `bool`,
literals and ranges merge), and a `types.Checker` decides containment,
asking a `types.Hierarchy` (a `*codex.Codebase`) about classes.

```go
a := types.NewArena()
id := a.Union(a.Int(), a.Null())
user := a.Named(`App\Models\User`, types.Exact)
users := a.List(user, types.MaybeEmpty)
fmt.Println(id, users, a.Union(a.True(), a.False()))

checker := types.NewChecker(cb)
fmt.Println(checker.Contains(id, a.IntLit(5)), checker.Contains(a.Int(), id))
fmt.Println(checker.Intersect(a, id, a.Int()))
```

Doc types convert through a `types.Scope` that resolves class names,
templates and aliases:

```go
type docScope struct {
	names *names.Table
}

func (s docScope) Class(name string, at uint32) string { return s.names.Class(name, at) }
func (docScope) Template(string) (types.Type, bool)    { return types.Type{}, false }
func (docScope) Alias(string) (types.Type, bool)       { return types.Type{}, false }
func (docScope) Self() string                          { return "" }
func (docScope) Parent() string                        { return "" }

func returnTypes(a *types.Arena, tree *ast.File, src string, resolved *names.Table) error {
	var doc phpdoc.Doc
	for comment := range tree.Docs() {
		doc.Parse(src, comment.Doc)
		for tag := range doc.TagsOf(phpdoc.TagReturn) {
			t, err := a.FromDoc(tag.Type, docScope{resolved})
			if err != nil {
				return err
			}
			fmt.Println(t, t.Kind(), t.NumAtoms())
		}
	}
	return nil
}
```

- `String` prints the canonical form, which converts back to the same type.
- `Arena.Import` copies a type between arenas; `Freeze` drops the hashing
  state once nothing more is added; `Map` replaces atoms, as when binding
  templates.
- More than 64 literals of a kind in a union widen to the kind.

## Codex

`codex.Scan` reads what a type checker needs from a file: classes with
templates, `@extends`/`@implements`/`@use` arguments, mixins, type
aliases, `@property` and `@method` members, and for every member and
function its native and doc types, parameters, assertions, `@throws` and
doc flags. `codex.New` makes a codebase over a project index that follows
inheritance, traits and templates across files.

```go
index := project.New(autoload, token.PHP84)
cb := codex.New(index, token.PHP84)
for _, path := range sources {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		return err
	}
	err = parser.Inspect(src, token.PHP84, func(tree *ast.File) {
		resolved := names.Resolve(tree, src)
		table := symbols.Build(tree, src, resolved)
		index.Set(path, table)
		scan := codex.Scan(tree, src, resolved, table)
		for issue := range scan.Issues() {
			fmt.Println(path, issue.Span(), issue.Message())
		}
		cb.Set(path, scan)
	})
	if err != nil {
		return err
	}
}

dst := types.NewArena()
users, ok := cb.Class(`App\Repositories\UserRepository`)
if !ok {
	return errors.New("UserRepository is not declared")
}
if all, ok := users.Method("all"); ok {
	fmt.Println(all.Declaring().Name(), all.Type(dst), all.Visibility())
	for p := range all.Params() {
		fmt.Println("  $"+p.Name(), p.Type())
	}
}
for m := range users.Members() {
	fmt.Println(m.Member().Kind(), m.Name())
}
fmt.Println(users.Extends(`App\Repositories\Repository`))
if fn, ok := cb.Function(`array_map`); ok {
	fmt.Println(fn.Type())
}
```

When a file changes, update the index first and then the codebase. The
codebase's `Set` and `Remove` return the lower-case names of the classes
the change touches, including every class built on them; other classes
keep their work:

```go
index.Set(path, table)
for _, class := range cb.Set(path, codex.Scan(tree, src, resolved, table)) {
	fmt.Println("reanalyze users of", class)
}
index.Remove(deleted)
stale := cb.Remove(deleted)
fmt.Println(len(stale))
```

`Expand` resolves type aliases, constant references (`self::STATUS_*`),
enum cases and `key-of`/`value-of`:

```go
if status, ok := cb.Class(`App\Models\Order`); ok {
	if prop, ok := status.Property("status"); ok {
		fmt.Println(cb.Expand(dst, prop.Type(dst)))
	}
}
```

- A `Lookup` gives a member's type on the class it was looked up on:
  templates bound through the hierarchy, `static` bound, and doc types
  inherited from the overridden member.
- Members come in PHP's order: own, traits', parent's and interfaces', real
  members before `@property` and `@method`.
- A `@phpstan-` tag wins over a `@psalm-` one, which wins over a plain one.
- Lookups may run on several goroutines; `Set` and `Remove` must not run
  alongside them.
- PHP's own declarations carry PHPStan's function map and stubs, so
  `Traversable`, `ArrayAccess`, `Generator` and the SPL containers are
  generic and `array_map` or `explode` have precise types.
- `File.Encode` and `codex.Decode` store a scan like a symbol table.
- `Codebase.SupplyClasses` gives the codebase and its index a
  `project.ClassSource` for generated classes.

## Analyzer

`analyzer.New(codebase, config)` checks function, method and closure bodies
against the codex. Levels follow PHPStan's 0 to 9; `DefaultLevel` is 8.

```go
cfg := analyzer.Configure(analyzer.DefaultLevel)
cfg.Severities[analyzer.UnusedVariable] = analyzer.Warning
cfg.Severities[analyzer.DeprecatedUsage] = analyzer.Info
cfg.Strict |= analyzer.StrictFloats
if code, ok := analyzer.ParseCode("missing-throws-docblock"); ok {
	cfg.Severities[code] = analyzer.Error
}

a := analyzer.New(cb, cfg)
in := analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}
lines := ast.NewLines(src)
for _, issue := range a.File(in).Issues() {
	line, col := lines.Position(issue.Span.Start)
	fmt.Printf("%d:%d %s: %s\n", line+1, col+1, issue.Code, issue.Message())
}
```

- `Input.Scan` must be the scan the codebase holds for that file.
- `Issues()` is valid until the analyzer's next call; `Message()` formats
  on demand. Codes follow mago's names (`undefined-variable`,
  `invalid-argument`, `possibly-null-method-call`, ...).
- An `Analyzer` keeps its working memory between files and serves one
  goroutine: make one per goroutine over the same codebase.
- `Configure(level)` enables the level's codes, nullable checks from level
  8 and `mixed` from level 9. `UnusedVariable`, `UnusedParameter`,
  `MissingThrowsDocblock`, `DeprecatedUsage`, `InternalUsage`,
  `ImpureFunctionCall` and `UnusedPragma` are off until set.

### Types at a position

`Inspect` runs the same analysis and records the type of every expression
and the variables at the start of every statement, into an arena you own,
for hovers and completions:

```go
dst := types.NewArena()
result := a.Inspect(in, dst)
node, typ := result.TypeAt(offset)
fmt.Println(node.Span().Text(src), typ)
for _, v := range result.VariablesAt(offset) {
	fmt.Println(v.Name, v.Type, v.Possibly)
}
```

`File` records none of this and is cheaper.

### Suppression and baselines

Comments suppress issues as PHPStan, Psalm and mago spell them:

```php
$a = foo(); // @phpstan-ignore-line
/** @phpstan-ignore argument.type */
bar($a);
/** @psalm-suppress PossiblyNullReference */
$b->baz();
// @mago-expect analysis:undefined-variable
echo $c;
```

The `unused-pragma` code reports a suppression that matched nothing. A
`Baseline` records known issues and filters them from later runs:

```go
var baseline analyzer.Baseline
baseline.Add(path, a.File(in).Issues())
out, err := os.Create("baseline.txt")
if err != nil {
	return err
}
if _, err := baseline.WriteTo(out); err != nil {
	return errors.Join(err, out.Close())
}
if err := out.Close(); err != nil {
	return err
}

saved, err := os.Open("baseline.txt")
if err != nil {
	return err
}
defer saved.Close()
known, err := analyzer.ReadBaseline(saved)
if err != nil {
	return err
}
fresh := known.Filter(path, a.File(in).Issues())
fmt.Println(len(fresh), "new issues")
```

A baseline line is ``count code "path" "message"``.

### Extensions

Extensions teach the analyzer what code does at run time. Set them on
`Config.Extensions`; each field takes implementations of one interface:

| Field | Interface | Gives |
| --- | --- | --- |
| `ReturnTypes` | `ReturnTypeExtension` | the return type of the calls it names |
| `Specifiers` | `TypeSpecifyingExtension` | narrowing of arguments or receiver when the call is a condition |
| `ClosureThis` | `ClosureThisExtension` | `$this` inside a closure passed to the call |
| `SelfOuts` | `SelfOutExtension` | the receiver's type after the call |
| `Methods`, `Properties` | `MethodsExtension`, `PropertiesExtension` | members a class has at run time |
| `PropertyTypes` | `PropertyTypeExtension` | a refined type of a declared property |
| `Globals` | `GlobalsExtension` | the type of `global $x` |
| `Contracts` | `ContractExtension` | functions whose unused parameters an outside contract requires |
| `Checks` | `CallCheckExtension` | issues on the calls it names |
| `Guards` | `GuardingExtension` | facts a call establishes where its condition holds |
| `Declarations` | `DeclarationExtension` | issues on each class, method and function declared |

Call hooks name their callees with `Callees()`: fully qualified function
names, or a class and a method name; both match without case. A container whose `get()`
returns the service class, and reports ids no `has()` guards:

```go
const (
	containerClass = `App\Container`
	topicService   = "service"
)

var unguardedService = analyzer.RegisterCode(analyzer.CodeSpec{
	Name:    "unguarded-service",
	Format:  "service %q is used without has()",
	PHPStan: "app.unguardedService",
})

type container struct{ services map[string]string }

func (container) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: containerClass, Name: "get"}, {Class: containerClass, Name: "has"}}
}

func (c container) ReturnType(call analyzer.Call) (types.Type, bool) {
	if call.Callee.Name != "get" || len(call.Args) == 0 {
		return types.Type{}, false
	}
	id, ok := call.Args[0].StringValue()
	if !ok {
		return types.Type{}, false
	}
	class, ok := c.services[id]
	if !ok {
		return types.Type{}, false
	}
	return call.Arena.Named(class, types.Exact), true
}

func (container) Guards(call analyzer.Call, when codex.AssertKind) []analyzer.Guard {
	if call.Callee.Name != "has" || when != codex.AssertsIfTrue || len(call.Args) == 0 {
		return nil
	}
	id, ok := call.Args[0].StringValue()
	if !ok {
		return nil
	}
	return []analyzer.Guard{{Topic: topicService, Subject: id}}
}

func (container) CheckCall(call analyzer.Call) {
	if call.Callee.Name != "get" || len(call.Args) == 0 {
		return
	}
	id, ok := call.Args[0].StringValue()
	if ok && !call.Guarded(analyzer.Guard{Topic: topicService, Subject: id}) {
		call.Report(unguardedService, 0, id)
	}
}

func configure(cb *codex.Codebase, services map[string]string) *analyzer.Analyzer {
	c := container{services}
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions.ReturnTypes = append(cfg.Extensions.ReturnTypes, c)
	cfg.Extensions.Guards = append(cfg.Extensions.Guards, c)
	cfg.Extensions.Checks = append(cfg.Extensions.Checks, c)
	return analyzer.New(cb, cfg)
}
```

The other hooks have one method each:

```go
type isAdmin struct{}

func (isAdmin) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: `App\is_admin`}} }

func (isAdmin) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.AssertsIfTrue {
		return nil
	}
	return []analyzer.Narrowing{{Arg: 0, Type: c.Arena.Named(`App\Admin`, types.Exact)}}
}

type magicGetters struct{}

func (magicGetters) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(`App\DataObject`) || !strings.HasPrefix(x.Name, "get") {
		return types.Type{}, false
	}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Mixed(types.MixedAny)}), true
}

func (magicGetters) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(`App\DataObject`) {
		return types.Type{}, false
	}
	return dst.Mixed(types.MixedAny), true
}

func (magicGetters) PropertyType(dst *types.Arena, x analyzer.MemberAccess, declared types.Type) (types.Type, bool) {
	if x.Name != "id" {
		return types.Type{}, false
	}
	return dst.IntRange(types.Range{Min: 1, HasMin: true}), true
}

type routes struct{}

func (routes) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: `App\Router`, Name: "group"}}
}

func (routes) ClosureThis(c analyzer.Call, arg int) (types.Type, bool) {
	return c.Arena.Named(`App\Router`, types.Exact), arg == 0
}

type query struct{}

func (query) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: `App\Query`, Name: "select"}}
}

func (query) SelfOut(c analyzer.Call) (types.Type, bool) {
	return c.Arena.Named(`App\SelectQuery`, types.Exact), true
}

type legacy struct{}

func (legacy) Global(dst *types.Arena, name string) (types.Type, bool) {
	return dst.Named(`App\Database`, types.Exact), name == "db"
}

func (legacy) Contracted(fn analyzer.Callee) bool { return strings.HasPrefix(fn.Name, `App\hook_`) }

var legacyName = analyzer.RegisterCode(analyzer.CodeSpec{Name: "legacy-name", Format: "%s uses a legacy name"})

func (legacy) CheckDeclaration(d analyzer.Declaration) {
	if d.Kind == analyzer.FunctionDeclaration && strings.HasPrefix(d.Member.Name(), `App\old_`) {
		d.Report(legacyName, d.Member.NameSpan(), d.Member.Name())
	}
}

func allHooks() analyzer.Extensions {
	return analyzer.Extensions{
		Specifiers:    []analyzer.TypeSpecifyingExtension{isAdmin{}},
		Methods:       []analyzer.MethodsExtension{magicGetters{}},
		Properties:    []analyzer.PropertiesExtension{magicGetters{}},
		PropertyTypes: []analyzer.PropertyTypeExtension{magicGetters{}},
		ClosureThis:   []analyzer.ClosureThisExtension{routes{}},
		SelfOuts:      []analyzer.SelfOutExtension{query{}},
		Globals:       []analyzer.GlobalsExtension{legacy{}},
		Contracts:     []analyzer.ContractExtension{legacy{}},
		Declarations:  []analyzer.DeclarationExtension{legacy{}},
	}
}
```

- Register codes with `analyzer.RegisterCode` at package initialization,
  before `Configure`; they follow levels, severities, suppression comments
  and baselines like built-in codes. `Call.Report` takes an argument index
  or `analyzer.WholeCall`.
- Every check registered for a callee runs once per call, whatever extension
  types the call and in whichever order they are registered.
- A `Call` carries argument types and names, the caller, `Span()` and
  `File()`, so a hook can read the source around the call.
- A method a class lacks resolves through extensions, then `@mixin`, then
  `__call`/`__callStatic`.
- Without extensions the analysis pays nothing for them.

## Plugins

Each framework plugin works the same way: `Discover` reads the project once,
without running PHP; `Extensions` turns the result into
`analyzer.Extensions` for one codebase. Build one set per `Analyzer`, as
each keeps caches for its own goroutine, and build them again when the
codebase changes. To use several plugins, combine their sets:

```go
func combine(sets ...analyzer.Extensions) analyzer.Extensions {
	var out analyzer.Extensions
	for _, s := range sets {
		out.ReturnTypes = append(out.ReturnTypes, s.ReturnTypes...)
		out.Specifiers = append(out.Specifiers, s.Specifiers...)
		out.ClosureThis = append(out.ClosureThis, s.ClosureThis...)
		out.SelfOuts = append(out.SelfOuts, s.SelfOuts...)
		out.Methods = append(out.Methods, s.Methods...)
		out.Properties = append(out.Properties, s.Properties...)
		out.PropertyTypes = append(out.PropertyTypes, s.PropertyTypes...)
		out.Globals = append(out.Globals, s.Globals...)
		out.Contracts = append(out.Contracts, s.Contracts...)
		out.Checks = append(out.Checks, s.Checks...)
		out.Guards = append(out.Guards, s.Guards...)
		out.Declarations = append(out.Declarations, s.Declarations...)
	}
	return out
}

func newAnalyzer(cb *codex.Codebase, mapping *doctrine.Mapping) *analyzer.Analyzer {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = combine(
		doctrine.Extensions(cb, mapping),
		phpunit.Extensions(cb),
		mockery.Extensions(cb),
	)
	return analyzer.New(cb, cfg)
}
```

`sources` below is the file list from `Workspace.Sources`. Most codes the
plugins report carry PHPStan's identifiers, so `@phpstan-ignore` comments
written for the PHPStan extension apply.

### Laravel

Types the authenticated user per guard, Eloquent builders, scopes,
relations, accessors and casts, factories, macros and container-bound
contracts, as Larastan does. Column types come from `@property` tags and
casts; the database is not read.

```go
// import "github.com/stubbedev/php-parser-go/plugins/laravel"
app, err := laravel.Discover(fsys, autoload, sources)
if err != nil {
	return err
}
cfg.Extensions = laravel.Extensions(cb, app)
```

Index the facade aliases too (see [Laravel facade aliases](#laravel-facade-aliases)).

### Symfony

Types container and controller `get()` by service id, parameters, console
input, forms, messenger and serializer; reports unknown console arguments
and options and private or missing services. `Container` names the compiled
container XML; left empty, the one `cache:warmup` leaves in `var/cache/dev`,
else `config/services.yaml`.

```go
app, err := symfony.Discover(symfony.Project{FS: fsys, Autoload: autoload, Sources: sources})
if err != nil {
	return err
}
cfg.Extensions = symfony.Extensions(cb, app)
```

### Doctrine

Types repositories, magic finders and query builder results for ORM and
MongoDB ODM from attribute, annotation and XML mappings; reports unknown
fields in `findBy()` criteria, bad magic finders and unknown classes in DQL.

```go
mapping, err := doctrine.Discover(fsys, sources)
if err != nil {
	return err
}
cfg.Extensions = doctrine.Extensions(cb, mapping)
```

### WordPress

Types core functions by their arguments, documented filters and core
globals; reports hook callbacks that do not fit `$accepted_args`, actions
that return and filters that do not. A plugin or theme without core gets
the stubs of what it lacks; a project with core starts from core's
`index.php`.

```go
site, err := wordpress.Discover(fsys, sources)
if err != nil {
	return err
}
stubs, err := site.Stubs(wordpress.Core | wordpress.WooCommerce)
if err != nil {
	return err
}
for _, stub := range stubs {
	err := parser.Inspect(stub.Source, token.PHP84, func(tree *ast.File) {
		resolved := names.Resolve(tree, stub.Source)
		table := symbols.Build(tree, stub.Source, resolved)
		index.Set(stub.Path, table)
		cb.Set(stub.Path, codex.Scan(tree, stub.Source, resolved, table))
	})
	if err != nil {
		return err
	}
}
index.SetLoadOrder(site.LoadOrder())
cfg.Extensions = wordpress.Extensions(cb, site)
```

`site.Excludes()` lists the core files WordPress never loads, to pass as
`Workspace.Excludes`.

### Drupal

Types `\Drupal::service()` and container `get()` by service id, entity
storages, queries and fields; treats hook implementations as contracts;
reports `\Drupal` calls where dependency injection is possible. Composer
does not autoload Drupal extensions, so register them and index what Drupal
loads itself before indexing:

```go
site, err := drupal.Discover(fsys, autoload)
if err != nil {
	return err
}
if err := site.Register(autoload); err != nil {
	return err
}
extra, err := site.Sources(fsys)
if err != nil {
	return err
}
sources = append(sources, extra...)
cfg.Extensions = drupal.Extensions(cb, site)
```

### Magento 2

Types `ObjectManager::get()`/`create()` through `di.xml` preferences and
`DataObject` magic accessors. Factories, proxies, interceptors and
extension attributes only exist after `setup:di:compile`, so the plugin
supplies their source when they are looked up:

```go
app, err := magento.Discover(fsys, autoload)
if err != nil {
	return err
}
cb.SupplyClasses(app.Classes(index))
cfg.Extensions = magento.Extensions(cb, app)
```

### Other frameworks

| Plugin | Wiring | Types |
| --- | --- | --- |
| CakePHP | `cakephp.Discover(fsys, autoload, sources)`, `cakephp.Extensions(cb, app)` | tables, finders, associations, behaviors, components, helpers, entity properties |
| CodeIgniter 4 | `codeigniter.Discover(fsys, sources)`, `codeigniter.Extensions(cb, app)` | `model()`, `config()`, `service()`, model results, entity attributes |
| Yii 2 and 3 | `yii.Discover(fsys, autoload, sources)`, `yii.Extensions(cb, app)` | `Yii::$app` components, containers, ActiveRecord queries, relations, behaviors |
| Laminas, Mezzio | `laminas.Discover(fsys, autoload)`, `laminas.Extensions(cb, app)` | service and plugin managers, controller plugins, view helpers |
| Nette | `nette.Discover(fsys, autoload)`, `nette.Extensions(cb, app)` | DI services, components, validators, `Html` and SmartObject magic |

Each discovers and wires the same way; a project uses the ones it needs:

```go
cake, err := cakephp.Discover(fsys, autoload, sources)
if err != nil {
	return err
}
ci, err := codeigniter.Discover(fsys, sources)
if err != nil {
	return err
}
yiiApp, err := yii.Discover(fsys, autoload, sources)
if err != nil {
	return err
}
lam, err := laminas.Discover(fsys, autoload)
if err != nil {
	return err
}
net, err := nette.Discover(fsys, autoload)
if err != nil {
	return err
}
cfg.Extensions = combine(
	cakephp.Extensions(cb, cake),
	codeigniter.Extensions(cb, ci),
	yii.Extensions(cb, yiiApp),
	laminas.Extensions(cb, lam),
	nette.Extensions(cb, net),
)
```

### Test and assertion libraries

These need no discovery:

```go
cfg.Extensions = combine(
	phpunit.Extensions(cb),
	mockery.Extensions(cb),
	prophecy.Extensions(cb),
	assert.Extensions(cb),
)
```

- `phpunit`: `createMock()` and kin as `MockObject&X`, assertion narrowing,
  and data provider checks.
- `mockery`: `Mockery::mock()`, `spy()` and expectations.
- `prophecy`: `prophesize()`, `reveal()` and method prophecies.
- `assert`: narrowing after webmozart/assert and beberlei/assert checks.

## Development

The tools come from the Nix flake (`nix develop`, or `direnv allow`); `just`
lists the recipes.

```sh
just check     # vet, lint, test, build
just compare   # install the corpus, then test against the PHP on PATH
just generate  # regenerate the AST views from ast/gen/schema.go
```

The comparison tests read the Composer packages pinned in `testdata/corpus`
and run each PHP named in `PHP_TOKENIZERS`, separated by `;`:

```sh
PHP_TOKENIZERS='php;docker run --rm -i -v /tmp:/tmp:ro php:7.4-cli php' go test ./lexer ./parser
```

Without the corpus or a PHP they skip locally and fail in CI.

## License

MIT.

## Credits

The lexer and parser were first written for the
[Tusk PHP language server](https://github.com/Tusk-PHP/lsp) and split out of
it with their history.
