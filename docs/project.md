# Finding code and configuration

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
- `Load` gives `ErrNoManifest` for a directory without a `composer.json`, and
  `Bare` loads it as a project without rules and packages. `project.Root`, and
  with it a session, does so by itself.
- `Locate` finds the project root and vendor dir the same way without reading
  the maps, for `Installed` or when only the layout is needed.
- `PHPVersion` gives the version of PHP that a `composer.json` is for: that of
  `config.platform`, and else the lowest that it requires.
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

## The settings of PHPStan and Psalm

```go
set, err := settings.Read(composer.OSHost(), root)
if err != nil {
	return err
}
opened, err := session.Open(project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP84}, set.Config(analyzer.DefaultLevel), set.Plugin())
if err != nil {
	return err
}
return opened.Check(ctx, func(path, src string, issues []analyzer.Issue) {
	for _, issue := range set.Filter(path, issues) {
		fmt.Println(path, issue.Message())
	}
})
```

- `Read` takes `phpstan.neon` with its includes and baselines, or `psalm.xml`
  with its baseline where there is none. `PHPStan` and `Psalm` read one of them.
- `Config` gives the level, the strict rules, the rules of Psalm and the
  severities. The levels of Psalm become the PHPStan level that reports about
  as much. With `customRulesetUsed` and no level PHPStan runs none of the rules
  it comes with (`OwnRules`), and neither does this configuration.
- `Plugin` gives the session the `typeAliases` of PHPStan. Put it after other plugins, whose
  aliases it then goes before.
- `Filter` leaves out the files that the tool does not look at, and the issues
  that it ignores, up to the count of a baseline.
- What is ignored is told by the PHPStan identifier or the issue type of Psalm,
  with the file. The tools word their messages in their own way, so an entry
  that has only a pattern for the message matches the messages of phpkit.
- `Accept` gives what to write into the baseline for one more issue of a rule in
  a file to be known. PHPStan and Psalm tell apart some of what is one rule in
  phpkit, so it gives an entry for each identifier or issue type that it may be.
- `Unread` lists what could not be followed: identifiers without a rule,
  conditions on methods or variables, and configuration written in PHP.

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

`plugins/laravel/discovery` reads what a Laravel app registers, without the
analyzer. No file declares `Route`, `DB` and the other facade aliases. Index the
declarations the installation's `Aliases` builds from the app's config, as the
Laravel plugin does in a session:

```go
app := discovery.Project{FS: fsys, Autoload: autoload, Env: os.LookupEnv, Packages: packages}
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
index.Set(discovery.Path, aliasTable)
```

`packages` is what `composer.Installed` read, and `installed.Dir` the
`laravel/framework` directory. `ConfiguredAliases` is `config('app.aliases')`
alone, `app.Providers()`, which needs no framework, the service providers package discovery registers (from the
manifest at `discovery.PackagesCachePath` when it exists, which is
`bootstrap/cache/packages.php` unless `APP_PACKAGES_CACHE` moves it;
`ConfigCachePath`, `ServicesCachePath`, `RoutesCachePath` and `EventsCachePath`
resolve the other bootstrap cache files the same way), `ConfigPaths(name)` the
project's and the framework's configuration file, `DefaultProviders`
`ServiceProvider::defaultProviders()`, and `discovery.ModelOf` a class's table,
key, timestamp settings, fillable, guarded, casts and relations.
`Model.Casts` and `Model.MethodCasts` hold the last cast the class itself writes for
each attribute. When an entry cannot be evaluated (`...self::BASE`),
`Unread.Has(FieldCasts)` or `PartialMethodCasts` is set: an unread entry may replace a
listed cast written before it, or add others.
`discovery.ReadMigrations` reads `database/migrations` as Larastan's schema
aggregator does (or whichever directories it is given), and `Migrations.Schema`
gives each column's type and nullability; `Environment.LoadedMigrations` gives
the paths a `loadMigrationsFrom()` call registers, and `Migrations.WithUnread`
makes the schema unknown where a path cannot be told; `discovery.DefaultTable` names a model's table as Eloquent does.
