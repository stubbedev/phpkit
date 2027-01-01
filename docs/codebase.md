# Types and the codebase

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
name `class@anonymous<path>:<number>`, built from the path given to `Scan` and
its number among the classes of the file, so `Scan` must get the same path as
`Codebase.Set`; `codex.AnonymousClassName` builds such a name and
`codex.ParseAnonymousClassName` takes one apart. `TraitUsers` lists the
classes using a trait, directly or through other traits, and
`TraitUsersWithin` only those in the files a filter accepts.

`Subtypes` lists the classes, interfaces and enums that extend or implement
one, through others and through names given by `class_alias` too, and
`Overrides` the methods, properties or constants that take the place of one when the object is
of a subtype. `Having` lists the classes whose objects have a method. All tell whether that is
all of them: it is not while classes are read on demand. `Below` gives the users of a
trait too, and each declaration of a name that is declared more than once.

```go
overrides, all := cb.Overrides(`App\Shape`, symbols.Method, "area")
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
What an index finds its declarations by is kept with `Index.Places`: an empty index
that `Index.Restore` gives these and the files reads them in place. `Codebase.Restore`
takes the same files at once.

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
