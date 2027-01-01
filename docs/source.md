# Reading source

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
`->`/`::` and array keys. `cursor.Around` gives the code that an offset is in,
from the file down to the word, and `cursor.Values` the variables and
properties that a debugger can show where it stopped.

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
  place from bytes the caller keeps, such as a cache file mapped read-only. The methods `DecodeTrusted` of a
  table and a file do so without reading all of them, for who knows that they are as they were written.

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
`discovery.Environment{Root, Env, Host, Version}.Options(path)` of
`plugins/laravel/discovery` adds `env()`, the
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
