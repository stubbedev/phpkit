# Extensions and plugins

## Extensions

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
| `Variables` | `Variables(dst, path) iter.Seq2[string, Type]` | variables that a template may find set |
| `Contracts` | `Contracted(Callee) bool` | functions whose unused parameters a contract requires |
| `Checks` | `CheckCall(Call)` | issues on a call |
| `Guards` | `Guards(Call, AssertKind) []Guard` | facts that hold where the call's condition does |
| `Declarations` | `CheckDeclaration(Declaration)` | issues on each class, method and function |
| `Holders` | `Holds(Call) Holding`, `RunsItems(Call) ItemCode` | which items a collection has that a method of another gives, and whether the method may run code of the items |
| `Passings` | `PassesItems(Call, lambda) (param, bool)` | the parameter of a lambda that always is a collection with items |
| `Givings` | `GivesNew() bool`, `GivesItemsOf(Call) string` | methods that give what their docblocks say, though PHP is not told, and the class of the items that they lead to, which later calls get as `Call.Items` |
| `Forwardings` | `Forwards(Call) (Forwarded, bool)` | where `__call` or `__callStatic` passes a call on, and what that gives |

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
- The `App` of a framework lists what was found, in a fixed order; see
  [below](#what-each-app-lists).
- `Plugin.Reads(src)`, where a plugin has it, tells whether discovery reads a
  source with that text. Keep the answer per file and leave the others out of
  `Project.Sources`; serve text already in memory through `Project.Host.FS`.
- `Facts.Aliases` names classes of `Declared` whose `@phpstan-type` aliases every
  docblock may use without an import. `larastan` gives `view-string`,
  `model-property<T>`, `collection-of<T>`, `builder-of<T>` and `relation-of<T, K>` this
  way. A collection or builder that a model has of its own is not told apart from that
  of Eloquent.
- `Facts.Told` has a sum of each single fact that a change may concern alone, such
  as what is known of one model. `extension.Facts` keeps such facts by name, gives
  the sums with `SumsInto`, and notes who asks with `Of`. After a change only those
  are analysed again. What a plugin makes of a file and does not tell so is summed
  up with `hostfs.Reader.Made`, and a change of that has the project opened anew.
  `Session.Outdated` tells a process that keeps a project open when that is due.
- `Facts.Environment` has patterns of the files that set up the project on one
  machine, such as `.env`, which version control mostly leaves out. `SetUpBy`
  adds them to a plugin, and `Session.Environment` gives those of all plugins.

### What each App lists

| Plugin | Found in the project |
| --- | --- |
| `laravel` | `Bindings`, `ContextualBindings`, `Facades`, `Model`, `Migrations` |
| `symfony` | `Services`, `Parameters`, `Commands`, `Forms`, `Handlers` |
| `doctrine` | `Entities` with their fields and associations |
| `cakephp` | `Tables` with their associations, `Columns` |
| `codeigniter` | `Models`, `Columns` |
| `yii` | `Components`, `Definitions`, `Identities`, `Behaviors`, `Relations` |
| `laminas` | `Entries` of each manager of services |
| `nette` | `Services` |
| `drupal` | `Extensions`, `Services`, `EntityTypes`, `Hooks`, `HookMethods`, `ImplementsHook` |
| `magento` | `Preferences`, `ExtensionAttributes` |
| `wordpress` | `Hooks` |

```go
p, err := plugins.Read(root)
if err != nil {
	return err
}
app, err := symfony.Discover(p)
if err != nil {
	return err
}
for service := range app.Services() {
	fmt.Println(service.ID, service.Class)
}
```

### Names in strings

A framework names things in strings, as `config('app.name')` does. A plugin
gives them in `Facts.Names`: which files hold names of a kind, and which
parameters of calls and attributes take one.

| | `laravel` | `symfony` |
| --- | --- | --- |
| Config keys | `config/`, with what the framework ships; what `config([...])` and `Config::set()` add | |
| Guards, disks, stores, connections, mailers, channels | the config keys below `auth.guards.` and the like, as `s3` is `filesystems.disks.s3` | |
| Services | `bind()`, `singleton()`, `alias()` and their kin, with the bindings of the framework | YAML, XML and PHP in `config/`, `#[AsAlias]`, a `ContainerBuilder`, the configuration of bundles |
| Parameters | | as services |
| Routes | the `Route` facade with groups, resources and files that a group, `withRouting()` or a provider loads | `#[Route]`, YAML, XML and PHP in `config/`, and what these import |
| Middleware | aliases and groups of `bootstrap/app.php`, the kernel and the router, with those of the framework | |
| Abilities | `Gate::define()` and the methods of policies | |
| Views | `resources/views/` | from the plugin `twig`: `templates/` |
| Components | classes, templates, and those of Livewire as `livewire:counter` | |
| Translations | `lang/`, PHP and JSON | `translations/`, YAML and XLIFF |
| Environment | `.env`, `.env.example` | `.env*` |

```go
use, ok, err := s.NameAt(path, offset)         // the name written there, and its kind
names, err := s.Names(use.Kind)                // all of that kind, with their places
those, err := s.NamesFor(path, use)            // those that may stand there
places, err := s.NameUses(ctx, use.NameKey)    // the strings that use it
```

A macro and a block (`naming.Macro`, `naming.Block`) are known only within some
templates, so two of the same text may be two names. `NameKey.Within` tells them
apart: it is the template that has the name first, and says nothing else.
`NamesFor` follows what the place imports, extends and uses, `NameUses` gives the
uses of that one name, and `RenameAt` renames it in all templates, or only what one
template calls it, as `field` in `{% from 'forms.twig' import input as field %}`. A
plugin gives such names in `naming.Names.Parts`.

A name that a constant or a case of an enum holds counts as if it was written, where it
is given and where it is used. `NameUse.Above` is what a call puts before the name:
`filesystems.disks.` in `Storage::disk('s3')`.

Names follow the files of the session, and other files as they are on disk. A file tells
with `naming.Said` what it includes below a prefix, and which names there may be
besides (`Open`), as of `Route::name($prefix)`. Files of packages are `Packaged`: they are
read once somebody asks for all names, or a name is not found in the project.

A `naming.Check` has a session report a name that nothing gives: `laravel-unknown-route`,
`laravel-unknown-config`, `laravel-unknown-translation`, `laravel-unknown-middleware`,
`laravel-unknown-binding` and `symfony-unknown-route`. Whatever may add names and cannot
be read, in the project or in a package, ends that for the names it may add. A
question such as `Route::has()` is no error, nor is a config key with a default. An
analyzer without a session does not report these.

A computed name is read as far as the code tells: by what its variables are set to, the
arrays that loops go through, constants, properties, the cases of an enum and what
methods return. What is known of it at the beginning is all that it opens. A class that is
bound in the container opens nothing.

Not known are:

- names that a class gives by a property, constant or method which another class overrides,
  unless the class is abstract: those of the declaration are taken
- abilities that nothing gives, as policies are found in too many ways, and texts without a
  translation in Symfony, where a text is its own translation
- services that an extension of the container of Symfony adds while it is built; the compiled
  container tells of these, and `symfony-unknown-service` goes by it
- routes of a Symfony loader of the project's own, or of a kernel that computes what it
  imports: no route is reported then
- the view of a Livewire component without `render()` where `livewire.view_path` is not
  `resources/views/livewire`

### What frameworks run

`Facts.Calls` tells what the framework runs without a call being written. The rules of
`plugins/calling` say it in data, and one reader finds it in each file:

```go
calling.Rules{
	Registering: []calling.Registering{{ // Event::listen(OrderPlaced::class, SendReceipt::class)
		Kind: calling.Event, Classes: []string{"Acme\\Events"}, Functions: []string{"listen"},
		On: 0, Handler: 1, Methods: calling.Methods{First: []string{"handle", "__invoke"}},
	}},
	Triggering: []calling.Triggering{{ // Event::dispatch(new OrderPlaced())
		Kind: calling.Event, Classes: []string{"Acme\\Events"}, Functions: []string{"dispatch"}, Of: calling.None,
	}},
	Conventions: []calling.Convention{{ // class Import extends Command
		Kind: calling.Command, Base: "Acme\\Command", Methods: calling.Methods{Each: []string{"run"}},
	}},
}
```

- `Registering` are calls and attributes that give something to run, `Triggering` those that make
  it run. The two meet in a `Subject`: the class of an event, the name of a command.
- `Marking` are attributes on what runs, as `#[AsEventListener]`.
- `Own` are the namespaces of the framework: a method that a class has in place of one of theirs may
  run at any time, and is given as a `Hook` where no other rule tells more. So is a property in place
  of one of theirs, which they read. Whatever reaches the class reaches these too.
- `Conventions` are classes whose methods run by what the class is: by itself, as an object of it is
  made, or as a container gives one.
- `Holding` are the properties and methods that list what to run, as `$listen` or
  `getSubscribedEvents()`. `Wraps` tells that methods run around those of other classes, as the
  plugins of Magento do, and `Hidden` has the methods behind properties and other calls.
- `Code` reads what no rule can say, and `Files` what is not PHP, as services in YAML.
- A kind is one of a closed set; `calling.Kind` has them all. What a rule cannot resolve becomes a
  `Gap` with the reason. `Gap.Class` tells that it can only be a method of that class or of one below
  it, as `$unknown->toJson()` may be of any model: the place is open for these, and for nothing else.
- `naming.Tag.Base` does the same for the tag of a component that nothing is known to stand for.

`Graph.To`, `Graph.Calls` and `Graph.Entries` of a session [give the
answers](session.md#what-a-tool-can-ask).

### Tests

A plugin for a library that runs tests gives a `tests.Runner` in `Facts.Tests`.
It says what the project tells the library (`Settings`: suites, bootstrap,
source), finds the tests of a file (`Open`, `Find`), and writes and reads the
ID that a test has in reports. `Session.Tests` lends the tests in all analysed
files, with their data, groups, dependencies, hooks and what they say they
cover, and `Session.TestsIn` those in one file. `Test.Filter` is what `--filter`
matches a test by: for Pest that is its description and not its method. What only
running the tests tells is listed in `Table.Unread`.

```go
err := s.Tests(func(runner tests.Runner, found tests.Table) {
	for _, test := range found.Tests {
		fmt.Println(runner.Write(test.ID), test.File)
	}
})
```

`Runner.Only` gives the commands that run what is chosen and no other test: a file,
a class, a test or one of its sets of data. `Test.Choice` chooses a test that was
found, and `tests.Choose` makes a choice of a file and an ID. Where the library cannot be
told to run only that, the error is `tests.ErrInexact`:

- Codeception, for an example or an environment
- Pest before 4, for a set of data
- PHPSpec before 9, for a method that shares its lines with one inherited from another
  file, and in a class with a trait

A test that needs another is skipped by PHPUnit unless both are chosen.

```go
commands, err := runner.Only([]tests.Choice{test.Choice()})
```

`Runner.All` gives the command that runs every test, and names the other runners whose
tests it runs as well: Pest runs those of PHPUnit. `Layout.BinDir` of `composer` is the
directory that has the programs.

### Templates

A template is a file of the session like any other: a plugin gives the
languages in `Facts.Templates`, each with a `lexer.Func` that reads a source as
tokens of PHP at their places in it. What the template only implies is an empty
token. So issues, types, completion, references and renaming work in templates
and point at the template itself.

`laravel` reads Blade, in `resources/views/`, in the directories of the project that a
provider registers, and wherever Composer autoloads:

| In the template | Read as |
| --- | --- |
| `{{ $a }}` | an echo of a function `{{`, which takes what `e()` does |
| `{!! $a !!}` | an echo |
| `@if`, `@foreach`, `@isset`, `@php`, `@use` and the like | the PHP they stand for |
| `@include('a')`, `@can('b')` and others that call Laravel | a call of a function of that name |
| `<x-card :title="$a" :$b>` | the expressions |

A variable that a template does not set may come from outside, so it is no
undefined one. Its type is that of

- a `@var` in the template
- what every call that renders the template passes, where it is known: the array
  given to `view()`, `View::make()`, `@include`, a `Content` of a mail and the
  like, `->with()`, the variables of the template that includes this one, and
  the attributes and slots of `<x-card>` with what `@props` has for the others
- the public properties and methods of a component's class, and the public
  properties that a mailable or a Livewire component adds
- those that Laravel sets: `$errors`, `$loop`, `$__env` and `$app`, in
  `views/components` `$slot` and `$attributes`, and the services of `@inject`

Literals are passed as their general type, as other code may render the template
with a computed name. After a change of what renders a template, `Change.Files`
names the template too.

Directives that the application adds with `Blade::directive()` and `Blade::if()`
are read too. Fixes and refactorings are not offered in templates.

What `<x-card>` has is a `naming.Component`. Its name is given by a template, by a
class, or by what a provider or package registers: `Blade::component()` and its
kin, `loadViewComponentsAs()`, `loadViewsFrom()` and `View::addNamespace()`.

`twig` reads Twig, in the directories that a `FilesystemLoader` is given, those of
`config/packages/twig.yaml` and those of bundles:

| In the template | Read as |
| --- | --- |
| `{{ a.b }}` | an `ast.TemplateUse`: an item, a property, a constant or a method `b`, `getB`, `isB` or `hasB` |
| `a\|f(b)`, `f(b)`, `a is t` and operators that PHP does not have | an `ast.TemplateUse` of what they run |
| `{% if %}`, `{% for %}`, `{% set %}`, operators as in PHP | the PHP they stand for |
| `{% include %}`, `{% extends %}` and other tags | an `ast.TemplateUse` with the expressions in them |

What a filter, function, test or operator runs is what the extensions of the
project and its packages register, with `new TwigFilter()` and its kin or with
`#[AsTwigFilter]`, or else what Twig declares itself. An extension gives
that to the analyzer as an `analyzer.TemplateExtension`, so another language can
say the same of its own.

Variables are those that a call passes which renders the template, as for Blade:
of `Environment::render()`, `{% include %}` with its scope, `with` and `only`, and
with `symfony` of `$this->render()`, `#[Template]` and `TemplatedEmail`. To them come
`loop`, `_self`, `_context`, `_charset`, the globals and `app`. A type that
`{% types %}` or `{# @var order \App\Order #}` declares wins over what is passed, if
it is written as in PHPDoc.
`shopware` adds the tags and functions that Shopware has for these, such as
`{% sw_include %}` and `sw_source()`. A function of an extension whose parser makes the
node of `block()`, as that of `sw_block()` does, gives a block as `block()` does.

The call of a macro is a function without a name, which gives a text. In a macro
only its parameters, `varargs`, the globals and what Twig sets are defined. What
`{% import %}`, `{% from %}`, `{% extends %}`, `{% use %}` and `{% embed %}` do is
known of a tag of the application too, by what its class tells the parser of Twig.
A template whose name is computed has unknown macros and blocks.

`twig-unknown-template`, `twig-unknown-macro` and `twig-unknown-block` report what
Twig throws for: a name that no template has which could give it. Nothing is reported
where one of those is computed or found by a loader of the application, nor of a
name that the template asks for with `is defined` or `??`.

A global that code adds with `addGlobal()` counts if the `Environment` is one that
the code is given, as a parameter or a property with that type. Its type is that of
the value: one that is written there, a new object, or a typed parameter or property. So do those
that `getGlobals()` of an extension returns; one that not every array of it has may be
null. What a template is rendered with takes the place of a global.

With `symfony/ux-twig-component` the templates have components:

| In the template | Read as |
| --- | --- |
| `<twig:Alert type="a" :order="b" {{ ...c }}>` | HTML, and the expressions |
| `{{ component('Alert', {type: 'a'}) }}` | an `ast.TemplateUse` of a function |
| `{% component Alert with {type: 'a'} %}` | an `ast.TemplateUse` with the expressions in it |
| `{% props type = 'a', label %}` | an `ast.TemplateUse` with an array of the defaults |

`Alert` is a `naming.Component` as that of Blade is, given by a class with
`#[AsTwigComponent]` or `#[AsLiveComponent]`, or by a template without a class. How
they are named is read from `config/packages/twig_component.yaml`. What a tag
encloses extends the template of the component, so its blocks are those of that. A
template with a class has its public properties, what `#[ExposeInTemplate]` exposes,
`this`, `computed`, `outerScope` and `attributes`; one without has what is passed, with
what `{% props %}` has for the others. `ExposeInTemplate(destruct: true)` gives the items
that the type of its array names, and `FromMethod` the templates that the method
returns if each is written there. What stands in the tag outside of any block is the
block `content`, which has no name in the template that could be renamed.

What is not known yet: a template that `FromMethod` computes, the types of what
`outerScope` has, and that what is set around the tag is passed to the template.

A tool that reads a Laravel app and needs no analyzer uses
`plugins/laravel/discovery` alone, which does not link it.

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
| `laravel` | unknown views; auth users, Eloquent builders, scopes, relations (also untyped ones, from the model their body names), `Attribute` accessors, model events, model columns from the migrations (with those `loadMigrationsFrom()` registers; `app.Migrations()` gives them) with their casts (`$casts`, `casts()`, or with the option `ParseModelCastsMethod` only the first array it returns), the same on a class with the model as `@mixin`, factories, macros, facades bound in providers and what `app('key')`, `make('key')` and `$app['key']` return, as Larastan; the option `ReportUnknownBuilderMethods` reports a method an Eloquent builder with a known model does not know, unless the sources may add one to a builder at run time (a macro of that name, a `mixin()`, a macro whose name or call the code computes) or declare a query builder of their own; it is off by default because Laravel also runs files that are not among the sources; `app.Facades()` lists the facades it resolved and `app.FacadeRootNamed(class)` the root of one, `app.Concrete(abstract)` names the class the container builds, `laravel.CastType(arena, cb, cast, column)` types a cast, with a zero `Column` when none is known |
| `symfony` | container services, parameters, console input, forms, messenger; unknown options and private services |
| `twig` | what `.` finds, filters, functions and tests, variables of templates; unknown templates, macros and blocks |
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
| `pest` | the tests of a file: `it()`, `test()`, `describe()`, datasets, hooks, `tests/Pest.php` |
| `codeception` | the tests of Cest classes, Cepts, `.feature` files and PHPUnit classes, the suites of `codeception.yml` and `*.suite.yml` |
| `phpspec` | the examples of `ObjectBehavior` classes and of `.spec.php` files, the suites of `phpspec.yml` |
| `behat` | the scenarios of `.feature` files, the hooks of contexts, the suites of `behat.php` and `behat.yml` |
| `assert` | narrowing after webmozart/assert and beberlei/assert |
| `scripts` | nothing; it tells what Composer runs and adds binaries without an extension to the sources |

What each of the frameworks runs, the graph of a session has as well:

| Package | Runs |
| --- | --- |
| `laravel` | routes with their middleware and form requests, commands, schedules, events, jobs, mails, notifications, policies, validation, broadcasts, model hooks, accessors, scopes, casts and relations, views and components, what the container builds and fills, pipelines, what a response is made of; Livewire components with the actions in their views, MCP servers and the data classes of laravel-data |
| `symfony` | routes, commands, listeners, message handlers, schedules, voters, validators, forms, normalizers, services with their factories and calls, Twig extensions |
| `doctrine` | lifecycle callbacks by attribute, annotation and XML, entity listeners, subscribers, migrations, fixtures |
| `wordpress` | actions, filters, shortcodes, REST routes, widgets, activation, templates |
| `drupal` | hooks by name and attribute, routes, forms, access checks, services, permissions, subscribers |
| `magento` | plugins, observers, jobs, consumers, web API, controllers, blocks, patches, preferences |
| `cakephp` | actions, callbacks of tables, behaviors and components, finders, accessors, mails, events, commands |
| `codeigniter` | routes, filters, events, model callbacks, accessors, seeds |
| `yii` | actions, events, behaviors, inline validators, getters behind properties, relations that a query names |
| `laminas` | actions, middleware, module classes, events, routes of Mezzio |
| `nette` | presenters, signals, components, handlers of events, injection, services in NEON |
| `phpunit` | tests, what runs around them and what gives them data; the methods that a double is told about |
| `mockery` | the methods that an expectation is of |
| `scripts` | scripts, binaries and files of `composer.json`, Composer plugins |

`symfony.Container(path)` reads that compiled container in place of the one in
`var/cache/dev`. With `symfony.VaryingContainer()`, `has()` and
`hasParameter()` stay `bool` instead of what that one container answers.
Without a compiled container, services come from the configuration and from code of
the project that registers them with a `ContainerBuilder`, also where it computes their
ids: `setDefinition($entity . '.repository', new Definition(Repository::class))` tells
the class of `get('product.repository')`.
