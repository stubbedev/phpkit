# Sessions

A session opens a project, keeps it up to date and answers questions about it. The
[README](../README.md#quick-start) has a whole program.

## Updating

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
  with an analyzer of its own from a pool; `Set`, `Remove` and `Update` wait for the
  running lookups and hold back the next.
- `Update` sets and removes many files at once, as after a checkout of another branch. It
  reads them on all cores, and nobody finds only a part of them changed.
- `Check` analyzes all files on all cores. A function of yours takes what it wants of the
  source and issues of each there, and another one gets that, one at a time and sorted by
  path. `CheckFiles` does that for some of them, and `Issues` analyzes one.
- `Attend` names files that are asked about again and again, as those open in an editor.
  The session inspects each of them once after a change that concerns it, and every
  question about it shares that `Inspection`, `Issues` and `Check` too. Call it with no
  paths to keep none.
- `InspectAll` does for `Inspect` what `Check` does for `Issues`: it inspects
  all files on all cores, and takes what is wanted of each `Inspection` there. Give positions, names or text
  and not the `Inspection` itself, which holds the tree of its file.
- What goes through the project takes a context: `Check`, `InspectAll`, `InspectAllUses`,
  `References`, `ReferencesEach`, `InspectReferences`, `Effects`, `Throws`, `Graph.From`, `Flow.Origins` and `Flow.Reaches`. Once
  that is done they end after the files they are at and give its error. The session, the
  graph and the flow can be asked again.
- `Inspect` does not record what the code uses. The first call of `Uses`, `Callees`,
  `Throws`, `Origins` or `Text` analyses the file once more, in the project as it is
  then; when the file itself has changed since, they answer that nothing is known.
  `InspectUses` and `InspectAllUses` record it at once.
- `Issues` and `Check` lend the issues until the callback that gets them returns. An `Inspection` is a
  snapshot: it stays valid, and unchanged, after its file is updated or
  removed.
- `Read` lends the declarations for looking up classes, functions and
  constants (see [Codex](codebase.md#codex)). Its callback may ask the
  session more, but must not update it.
- A session reads Composer's rules and the frameworks' configuration once. Open
  the project again when they change.
- `Config.Load` and `Config.Asked` cannot be set. With `FeatureInferUndeclared` a
  session gives the analyzers the bodies of the analyzed files itself.
- A change of one file can change issues in others, with that feature also a new body.
  `Change.Files` names the files to analyze again, the changed one among them:
  those that asked for a declaration that is another now, also one that was not
  there, and those whose analysis rests on a body in any of these that changed. All are named
  where a file that includes others or calls `class_alias` declares something else,
  and where an extension asked for what changed, as it does not tell for which
  file. A file may not be named again before it was analyzed again, so keep the
  names until then.

## Plugins

`all.Plugins()` holds every plugin. Each applies to the projects whose Composer
packages it names; `Always()` applies one regardless, for example to a WordPress
theme without a `composer.json` entry for core. `.With(plugins...)` and
`.Without(plugins...)` change the set. The package links every plugin; to link
only some, name them:

```go
s, err := session.Open(root, cfg, laravel.Plugin(), phpunit.Plugin())
```

## Without a session

A tool that only looks up where things are declared needs no session:

```go
index, err := project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP84}.Index()
```

## Keeping a project on disk

`Graph.Store` writes what a session and its graph know, and `OpenStored` answers from that without
reading the project again: on 30,000 files in 0.2 seconds instead of 18. After an edit `Reopen` takes 2.5.

```go
recording := composer.Record(host)
host = recording.Host()
// open the session on this host, and ask it
record, err := recording.Encode()
err = s.Graph().Store(ctx, file, options+string(record))

if since, known := composer.Compare(host, record); known && len(since.Changed()) == 0 {
    stored, err := session.OpenStored(data, options+string(record), host.FS, autoload, version)
    callers, err := stored.To(ctx, session.Limit{Depth: 1}, code)
} else if known {
    now, err := session.Reopen(data, options+string(record), since.Changed(), root, config, plugins...)
}
```

- A recording has all that was asked of the file system and the environment, also where there was nothing,
  and `Compare` tells what of it is not as it was. It looks at the size, the times and the number of
  each file, and reads none. Of the environment it keeps a hash of the values.
- `Reopen` takes in edits of the code: it analyses only what rests on them, and gives a session and a graph
  that answer as if the project was opened anew, and the files in which something else may be found now. After more than that, as a change of what a plugin read
  or of the dependencies, it gives `ErrOutdated`. To store what it gives, begin a recording with
  `GoOn(since)`, so that it has what the first one was asked too, and does not look at that again.
- Who keeps what was found in each file, as a command that reports issues does, writes the state with `Session.Store`,
  which needs no graph, and analyses only `now.Change.Files` again.
- The identity is what the answers rest on: the options, the plugins and the record. A state of another
  identity or of another build of phpkit gives `ErrNotStored`.
- `OpenStored` and `Reopen` read no more of the data than they need, and take it to be as it was written.
  `CheckStored` reads all of it to tell. A file that was written before the system last started may be
  damaged, as when the power failed, so that is when to ask.
- The answers refer to the data, which may be a file that is mapped read-only.

## What a tool can ask

A linter gets by with `Check`. These answer what is otherwise known only once the
code runs; [What code uses](#what-code-uses) has the rest and what each answer leaves open.

```go
// Which code does none of the entries reach?
func neverRun(ctx context.Context, s *session.Session, entries ...session.Code) error {
	graph := s.Graph()
	walk, err := graph.From(ctx, entries...)
	if err != nil {
		return err
	}
	for _, path := range s.Files() {
		for _, code := range graph.In(path) {
			_, reached := walk.Reached(code)
			if _, may := walk.MayReach(code); !reached && !may {
				fmt.Println("never runs", code.Symbol.Class, code.Symbol.Name)
			}
		}
	}
	return nil
}
```

```go
// What leads to a member, up to three uses away, also where a framework runs it?
func callers(ctx context.Context, s *session.Session, of session.Symbol) error {
	found, err := s.Graph().To(ctx, session.Limit{Depth: 3}, session.Code{Symbol: of})
	if err != nil {
		return err
	}
	for use := range found.Arrivals() {
		from := "something outside"
		if use.From != session.Outside {
			from = found.Steps[use.From].Symbol.Name
		}
		fmt.Println(found.Steps[use.To].Symbol.Name, "is used by", from, use.By, use.Certainty)
	}
	for use := range found.Open() {
		fmt.Println("maybe by", use.From.Symbol.Name, use.Use.Why)
	}
	return nil
}
```

`Graph.To` is the other way around: what uses some code, and what uses that in turn. Each
`Arrival` has its place, the member it is in, and how it comes about: `Written` in the code,
`Implied` by PHP, or run by a `Framework`, with the kind and what makes it run: an action by its
route, a listener by the class of the event, a mail by the job that sends it.
[Plugins](extensions.md#what-frameworks-run) tell what frameworks run.

- `Certain` is what the types show, `Possible` one among several that may run there, as a method that
  only a class below the one of the object has, `ByName` a use that only the name tells of. `Open`
  lists what is not resolved and may be of the code, with the reason: nothing is left out in silence.
- `Arrivals` goes over the steps, and gives a call that may be of a hundred methods a hundred times. `Nearest`
  goes over the uses: each is given for the nearest steps that it may be of, with the number of the
  others. Both read the graph as they go, so the answer is good until its next `Update`.
- `Limit{}` follows every use to its end. `Depth` stops after so many uses, and `Beyond` marks the
  steps that a limit left. A use that is `ByName` is given, and followed with `Limit.ByName`.
- A step has the certainty of the surest way there, by the least sure use of it.
- `Graph.Calls` lists what frameworks run, as the routes with their actions. One whose `Runs` has no
  `Path` names code that the project does not have, as a route to a method that is gone.
  `Graph.Entries` gives the code that runs without the project asking for it: where a `From` can
  begin. A script that nothing is seen to load is one of these.
- `Graph.Dependents` answers for whole files what may do something else once they do, for a tool that
  must not leave anything out: every use counts, however sure it is, also one that nothing resolves and
  a class that a string names.
- `Named` finds what a text names, as `App\Shop::open`, and `Symbol.Qualified` writes it.
- For the uses from before a change, ask a session with the files from then:
  `changes.Files` restores them from a diff, and `Update` puts them into a session.

```go
// Where may the value of an expression come from, through the whole project?
func sources(ctx context.Context, s *session.Session, path string, expr ast.NodeID) error {
	walk, err := s.Flow().Origins(ctx, path, expr, nil)
	if err != nil {
		return err
	}
	for i, step := range walk.Steps {
		if seen, _ := s.Inspect(step.Path); step.End && step.Node != 0 {
			fmt.Println("from", seen.Tree.Node(step.Node).Span().Text(seen.Src), "in", len(walk.Way(i)), "steps")
		}
	}
	fmt.Println("all known:", len(walk.Open) == 0)
	return nil
}
```

```go
// What does running a method do besides giving a result, and what does it throw?
func effects(ctx context.Context, s *session.Session, class, method string) error {
	var look codex.Lookup
	s.Read(func(in session.Declarations) {
		k, _ := in.Class(class)
		look, _ = k.Method(method)
	})
	does, err := s.Effects(ctx, look.Member())
	if err != nil {
		return err
	}
	for _, effect := range does {
		fmt.Println(effect.Kind, effect.Use.Class, effect.Use.Name)
	}
	classes, extent, err := s.Throws(ctx, look.Member())
	fmt.Println(classes, extent)
	return err
}
```

```go
// What has to be written anew to rename what stands at an offset?
func rename(ctx context.Context, s *session.Session, path string, offset uint32, name string) error {
	symbols, _ := s.SymbolsAt(path, offset)
	found, err := s.References(ctx, session.SearchEvery, symbols...)
	for _, at := range found {
		if at.Kind == session.ReferenceDeclares || at.Kind == session.ReferenceNames {
			fmt.Println("write", name, "at", at.Span)
		}
	}
	return err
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
				if !still || !look.Member().DoesAs(given.Member()) {
					fmt.Println("does something else", look.Member().Name())
				}
			}
		})
	})
}
```

```go
// Which members does a change touch, and which others take from them?
func touched(ctx context.Context, after *session.Session, files []changes.File) error {
	found, err := changes.Of(files, nil, token.PHP85)
	if err != nil {
		return err
	}
	for _, c := range found {
		fmt.Println("changed", c.Now().Symbol.Name, c.Parts)
	}
	effects, err := changes.Affected(ctx, after, found)
	if err != nil {
		return err
	}
	for _, e := range effects {
		fmt.Println(e.Symbol.Class, e.Symbol.Name, e.Taking, found[e.Of].Now().Symbol.Name)
	}
	configured, err := changes.Configured(after, files, nil)
	for _, c := range configured {
		fmt.Println(c.Path, "known", c.Known, "runs more", len(c.Added), "less", len(c.Removed))
	}
	return err
}
```

Package `changes` compares two versions of files by what they say: formatting, comments, imports and
a docblock that repeats a type are no change, a doc type that says something else is one. It finds
renamed and moved members and tells a changed signature from a changed body. `Affected` gives what
inherits, overrides or reads what changed. `Configured` takes the files that are no PHP, as services in
YAML, a `di.xml` or `composer.json`, and gives what frameworks run by them since the change, no longer,
and still; one that no plugin reads is given as not known.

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

## What code uses

`Result.Uses(node)` tells what a node runs, reads and writes, once `Inspect`
has seen it: also what PHP calls without a call being written, such as
`__toString` for `"$object"`, `offsetGet` for `$object['key']`, the methods of
an iterator for `foreach`, a property hook or a destructor, and functions and
methods named by strings and arrays that are passed as callables.

```go
// What does each piece of code run, read and write, also where PHP calls something unasked?
func uses(ctx context.Context, s *session.Session) error {
	return session.InspectAllUses(ctx, s, func(path string, seen session.Inspection) (found []string) {
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			for _, use := range seen.Uses(n.ID()) {
				found = append(found, fmt.Sprintln(n.Span().Text(seen.Src), use.Kind, use.Class, use.Name, use.Why))
			}
			return true
		})
		return found
	}, func(path string, found []string) { fmt.Print(strings.Join(found, "")) })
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
- `Inspection.Included(path, include)` gives the path of that file also where it is not
  there, as long as every part of it is known.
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
- `Result.Answer(question, node)` tells what types say of what decides there: whether a
  condition holds, what is left of a `??` is set, a `match` or `switch` takes every value,
  and whether a loop is entered and runs again. `Typed` counts docblocks, `Native` does not.
  `ruledout.Find` makes the outcomes of the `branches` of a file from it that cannot come
  about, each with its reason. They are `Proven` only with `EnableProofRules`.

### Effects

- `Session.Effects(function)` tells what running a function may do, by itself and by all
  it calls: the properties it reads and writes, printing, exiting, global and static
  variables, the files it includes, the functions of PHP it runs, and code that is not
  known.
- It follows overriding methods, closures, hooks and included files, and has nothing for a
  function that only gives a result.
- Of PHP's own functions it leaves out those that `builtins.Effectless` knows: the ones
  PHP's source marks as safe to run while compiling.
- The rest it names.
- `Session.Doings(path, inspection)` answers it of expressions and statements of a file:
  `Of(nodes...)` with the variables they read and write, what they throw, and whether PHP may warn or throw
  an `Error` there. `Doing.Nothing` tells whether they can be left out, and `Doing.Swaps`
  whether two pieces of code can change places. `Doings.Nothing` asks only for the first,
  and stops looking where the answer is no.

### Symbols, references and renames

- `Session.SymbolsAt(path, offset)` gives the classes, functions, constants, members and
  variables that a name in the code or a docblock stands for,
  `Session.Declaration(symbol)` where one is declared, and
  `Session.References(search, symbols...)` where the project declares and uses them.
- `Session.ReferencesEach(search, symbols...)` tells that of each symbol by itself. It searches
  for all of them at once, so that each file is analyzed once. `InspectReferences` has a
  function of yours take what it wants of each file with references while its `Inspection` is
  there, as `InspectAll` does.
- What PHP itself declares has no file. `Declaration` gives a path such as
  `php://builtins/classes/ArrayObject.php` for it, and `Session.Source(path)` its text: the
  class, function or constant as PHP, with the types that phpkit knows of it in docblocks.
  `Location.Builtin` tells such a place from one in a file.
- `fixes.For(session, path, inspection, issue)` gives the changes that make an issue go away,
  each with a title and its edits: an import for an unknown class, function or constant, the
  missing methods of a class, the right case of a name, an attribute, a cast or a `?->` that
  is not needed, a condition that is always the same, code that is not reached, and values
  that nobody reads. `fixes.Codes` lists the rules that have some.
- For a missing method, property, argument or match arm a fix writes code that somebody has
  to finish, which its `Unfinished` tells, and its `Path` may be another file than that of
  the issue.
- The `Choice` of a fix tells that the code may be wrong in another way, and somebody has to
  decide: a condition that never holds may be a mistake, and so may a docblock that decides one.
- `fixes.All` gives the edits for every issue of a file that has one finished fix
  that is no choice, `fixes.Suppress` the comment that keeps an issue quiet, and `fixes.Overriding` the text
  of a method that overrides an inherited one.
- `fixes.Continuing(session, path, inspection, offset)` gives what the code may go on with at
  a cursor by these: a missing method, or the rest of one that is written up to its name.
- `refactor.At(session, path, inspection, span)` gives what can be done with a piece of code:
  extract a variable, constant, method, function or interface, inline a variable, method or
  function, move a member to the parent class, or write it in a newer way. Each has its
  edits and the place of a name that was made up.
- It offers only what keeps the behaviour, and nothing where the code does not show that.
  A docblock type that becomes a native one is the exception, as PHP then checks it.
- `refactor.Move(ctx, session, files)` gives the edits for files that get another path and
  namespace, in all files that name what they declare, and `refactor.OrganizeImports` those
  that remove unused use statements and put the others in order.
- `refactor.Follow(rules, files, renamed)` gives what `Move` is asked for when files and
  directories get other paths, `refactor.NewFile(rules, path, version)` what a new file starts
  with by PSR-4, and `refactor.Missed(ctx, session, gone)` what others still use of files that
  are to be deleted.
- `Session.Documentation(symbol)` gives what docblocks say about a symbol in words: its text
  and tags, through `{@inheritDoc}` and from the methods it overrides where it says nothing.
- `Session.Rename(ctx, name, symbols...)` gives the edits that write a new name in each
  file, as `ast.TextEdits`, whose `Apply` makes them, and the new path of a file that is
  named after its class. It takes in docblock types, callables like `[$object, 'name']`,
  imports, named arguments and every method that overrides, implements or is overridden.
- It is refused with `ErrNoName` for a name that PHP does not allow there, `ErrNameTaken`
  for one that is taken or would mean something else in one of the files, and `ErrNotOurs`
  for what PHP or a dependency declares too.
- `Session.RenameAt(ctx, path, offset, name)` renames what a name at a position stands for.
  In Twig, `heading` in place of the `title` of `getTitle()` makes that `getHeading()`.
- `Renaming.Unsure` are the uses to look at: those of the kinds below, and a variable that
  `compact()` makes a key of an array.
- `ReferenceImplies` is a use without the name, as under an alias or by `$object->$name`,
  and `ReferenceMayName` the same name on an object of an unknown class.

- A variable is a symbol with the code that has it as its `Scope`: a function, a closure,
  or the file for code outside of them.
- What a closure takes by `use` and an arrow function from the code around it is the same
  variable.
- A parameter comes with its `@param`, its named arguments and the property that it is
  where it is promoted.
- What may use any variable, as `$$name`, `extract()`, `compact($names)`, `eval()` and an
  `include` do, is a `ReferenceMayName`: without one the list is complete.
- So are the places of a global variable in other files and functions, as nothing tells
  which files run together.
- `Session.Related(path, seen, issue)` gives where that is declared which an issue is about:
  the parameter that an argument is for, the member that is used, or the one overridden.

### Completions

- `Session.CompletionsAt(path, offset, prefix)` gives what can stand at a position, also
  in code that is not finished: each symbol with its type.
- After `->` and `::` these are the members that the code there may use, with the
  templates of the object filled in, after `new`, `extends` and in a type the classes that
  fit, and in an expression the parameters an argument can still name, the variables that
  are set, functions, classes and constants.
- `Possibly` marks a variable that may not be set and a member that not every class of the
  object has.
- `Fits` tells whether a value has the type that the place asks for, as an argument, a
  returned value or a property that is written. Those that do come first.
- In a template of a language without PHP, as Twig, these are its filters, tests and
  functions, the variables and the members. `Text` is what is written there if that is not
  the name of the symbol, as `title` for `getTitle()`.
- `Word` is set where nothing declares what is offered: a key that an array is known to have,
  between the brackets behind it or after the dot of a template, the name of a tag of the
  template language, and what the tag of a component without a class takes.
- A third argument narrows them to the names that begin with it, whatever their case, with
  or without their namespace; pass what is typed so far.

### From one declaration to the next

- `Symbol.Lookup` and `Symbol.Member` find the member or function that a symbol is,
  `Symbol.Implementations` what is below a class or runs in place of a method, and
  `Symbol.Promised` where a method is asked for first. `Session.Whole` gives the whole
  declaration instead of the name, and `SymbolAround` the function that an offset is in.
- `hierarchy.Above` and `hierarchy.Under` give the classes directly around one,
  `hierarchy.Callers` and `hierarchy.Called` the calls to and from a function.

### What is reached

- `Session.Graph()` answers what is reached from given code: `From(entries...)` walks the
  uses, through closures, overriding methods, hooks, included files and the code of the
  files that are loaded, and gives each step with the one that led to it (`Way`) and the
  places where something unknown is used (`Open`), with the reason in `Use.Why`.
  Where only the name is unknown (`UnknownName`) and `Use.Class` is set, it can only be a method of
  that class or of one below it, and `MayReach` and `Graph.To` count it for these alone.
- A method called on a value without a type leads to every method of that name.
- The project is taken as installed: without its dependencies each call on an object of
  theirs is open, as `UnknownClass`.
- Code that no walk reaches is dead unless `MayReach` gives an open end that may lead to
  it, and a test needs to run again if its walk reaches the changed file.
- A class that is only named in a string is no use.

### Where values come from and go

- `Session.Flow()` follows values through the whole project.
- `Origins(path, expr, follow)` gives all that an expression may be or be made of, and
  `Reaches` the other way all that may get its value: through variables, parameters with
  named, spread, default and by-reference arguments, what functions return, yield and
  throw, properties, constants, globals, captured variables, included files and the items
  of arrays, by their key where that is known.
- Each `FlowStep` has its place and its `Kind`; `Way(step)` gives the steps to it, by the
  call that a function was entered by and no other.
- `FlowComputes` is a value that is made of the other, as `trim($x)` or `"a $x"` is:
  `follow` decides whether to go on from a step.
- `Open` has the places where something unknown may give or take the value, with the
  reason, each once; without one the answer is complete but for two things: what `$x`
  decides, as in `$x ? 1 : 2`, and what is written to a file, a database or the output
  buffer and read back.
- `unserialize()` may write the properties of the classes that `allowed_classes` lists, or
  of all that PHP can unserialize.
- The first question reads the file it is about, one that leaves it by a parameter or a
  property all files, and what was read stays for the next.
- `Inspection.ParameterAt(offset)` gives the function that has a parameter, and its place
  there.
