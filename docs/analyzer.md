# The analyzer

```go
cfg := analyzer.Configure(analyzer.DefaultLevel)
cfg.Severities[analyzer.UnusedVariable] = analyzer.Warning
cfg.Strict |= analyzer.StrictFloats
a := analyzer.New(cb, cfg)
for _, issue := range a.File(analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}).Issues() {
	fmt.Println(issue.Span, issue.Code, issue.Message())
}
```

[rules.md](rules.md) lists every rule with the level that turns it on and what PHPStan and
Psalm call it.

## Choosing rules

| Call or field | Turns on |
| --- | --- |
| `Configure(level)` | PHPStan's levels 0 to 10; `DefaultLevel` is 8. Infers undeclared types |
| `Severities[code]` | one rule, as `Info`, `Warning` or `Error`; `Off` turns it off |
| `EnableStrictRules()` | what phpstan-strict-rules reports |
| `EnablePsalmRules()` | what only Psalm reports, such as missing types on closures |
| `EnableProofRules()` | what the analyzer otherwise takes on trust; see [below](#proof-rules) |
| `Strict` | single ways to be stricter, such as `StrictFloats` |
| `Features` | single behaviours, such as `BleedingEdge` for PHPStan's |
| `Pragmas` | whose comments suppress issues |
| `Analysed` | the files whose classes the methods of a trait are analysed for |

No level includes the strict, Psalm or proof rules.

### Features

| Feature | Does |
| --- | --- |
| `BleedingEdge` | everything PHPStan's bleeding edge does; its parts can be set one by one |
| `FeatureStaticVariablesFromUsages` | types a `static` variable from what the body assigns to it, not `mixed` |
| `FeatureReportLoopOverwrites` | reports a value that only the next round of a loop overwrites |
| `FeatureInferUndeclared` | reads bodies for types nobody declared; see [below](#inference) |
| `FeatureFixVersion` | takes `PHP_VERSION_ID` and `version_compare()` to be of the configured version, and so finds branches that it never runs |
| `FeatureFollowFilled` | reads the body of a function that is declared to return an array for whether it ever returns an empty one, and those of all that may take its place in a subtype; `Holders` of [extensions](extensions.md) tell the same of objects |

### Hints

These point at likely mistakes. No level or group of rules turns them on.

| Rule | Reports |
| --- | --- |
| `SwappedArguments` | two arguments named exactly as each other's parameters: `tree($node, $index, $size)` for `tree($node, $size, $index)`. Not where the function also makes the call in the right order, or where a name such as `reverse` says it is meant |
| `ChangedBehaviour` | a call that does something else since a version of PHP: `range()` since 8.3, `ksort()` and `krsort()` of integer and text keys since 8.2 |
| `ExponentialPattern` | a literal pattern that takes exponentially long on an input, which the message gives. PHP gives up on it and `preg_match()` returns `false` |
| `OpenTransaction` | a transaction that a `catch` rolls back for exceptions only, while code within it may throw an `Error` |

## Inference

`FeatureInferUndeclared` reads bodies for the types that neither native declarations nor
docblocks give. `Configure` turns it on; clear it for reports from declared types alone.

What it finds:

- what functions and methods return, what private properties hold and what private methods
  are passed;
- what an `include` of a known file returns and leaves in its variables;
- what a call returns by what it passes, for `return [$value]`, `return $callback()`,
  `return $value->name`, `return new $class()` or `return $a + $b`. Bodies over 4 KiB or
  with static variables are not read again for each kind of arguments;
- that a variable passed to a call which returned had a value its native parameter takes;
- `FailingArgument`: a call that passes what the body surely throws an `Error` for, also
  for PHP's own functions (`builtins.RefusedBy`).

When it counts:

- only where the body is certain to run, so not for a method that a subclass may override;
- for an object of a known class, as that class runs the method, unless more than 16
  classes extend the one that declares it;
- a union that inference joins itself passes where one of its members does. With the proof
  rules every member has to.

What it does not see: what `Reflection`, `unserialize` and `PDO::FETCH_CLASS` write into
private properties.

A session gives the analyzers what they need for this. Without one:

| Field | Is for |
| --- | --- |
| `Load` | bodies in other files. What it returns must be the scan that the codebase holds; an empty `Input` says that only the declarations count |
| `Inferences` | keeping what was found over changes, until `Forget` is told which files are analyzed again |
| `Asked` | being told which files what is found in a file, or inferred from it, rests on, and for what |
| `Input.Asks` | what the code of a file asked the codebase for; `Codebase.Changed` tells whether any of it is another now |

The first run over code without types takes about twice the work.

## Proof rules

`EnableProofRules` reports what is not shown to hold, and turns on every `Strictness`, so
`mixed` is reported wherever it is used. It turns inference off, as an inferred type is no
declaration to prove from; set the feature afterwards to have both.

| About | Reports |
| --- | --- |
| Integers and floats | arithmetic that can overflow to a float, floats cast to `int` out of range, operands of `**` that may not be numbers |
| Arrays and strings | reads of offsets nothing shows to exist, writes before the start of a string, text keys PHP may turn into integers |
| Iterators | what one gives past its end |
| Docblocks | `@var` tags the value does not bear out, returns a conditional `@return` may not allow |
| Builtins | results that can be `null` or `false` although their type says otherwise, also where PHPStan lets them pass |
| Errors | every `Error` a call or operator can throw that nothing catches or declares (`codex.Accepting` has the values each builtin takes), and exceptions no `@throws` declares |
| Calls | through a `callable` or `Closure` without a signature; method, property and variable names known only at run time |
| Classes | properties left unset, readonly properties that may be written twice, `new` on a string or on a `class-string` whose class may be abstract or have another constructor |

### What counts as proof

- A bound, an `isset`, a `count` comparison or a comparison with another integer.
- PHP's own types. Code that only a docblock keeps from running, as after a method with
  `@return never`, is analysed with the types PHP keeps to.

### What is known of a property

| Property | Is known until |
| --- | --- |
| readonly, or private and written by no reachable method | the end |
| private, or protected in a final class without a parent | something writes it; it stays set, and keeps its items, where no code of the class unsets it or takes any out |
| any other | code runs that may write it: a call that is not `@phpstan-pure` and can do more than read, an iteration of an object, a `yield`, or a write to the same property of what may be the same object |

### What is still taken on trust

- `Reflection`, `unserialize`, a closure bound to the class, and `array_walk()` or
  `ArrayObject` over an object do not write its properties.
- Code outside of a class does not call its constructor, destructor, `__clone()`,
  `__wakeup()` or `__unserialize()` by name on an object that lives on.
- In a function that assigns more than sixteen references, the destructor of what is
  written over through one of them does not write the same place.
- What PHP runs by itself writes nothing that matters where it runs. Registering a handler
  that may write is reported: `spl_autoload_register`, `set_error_handler`, `ob_start`,
  `header_register_callback`, `register_tick_function`, `pcntl_signal`.
- The keys of an array do not reach `PHP_INT_MAX`, after which `$list[] = $item` throws.
  It is reported where the array is known to have that key.
- File functions are not reported for the `ValueError` of an empty path or one with a NUL
  byte.

## How it compares

Each rule has a Psalm-style name (`ParseCode`) and maps to PHPStan's identifiers
(`PHPStanIdentifiers`) and Psalm's issue types (`PsalmIssueTypes`). CI compares each of them
over the Laravel and Symfony corpus:

| With | Precision | Recall |
| --- | --- | --- |
| PHPStan 2.4, level max, strict rules, bleeding edge | 100 % | 99.9 % |
| Psalm 7, errorLevel 1 | 100 % | 98.4 % |

Levels 5, 8 and 9 are compared too, for what each level turns on. Where a tool is wrong,
`internal/difftest/testdata` has the PHP that shows it, and the report does not count.

## Asking about a file

`File` gives the issues. `Inspect(in, arena)` also records what follows and costs more:

| Method | Gives |
| --- | --- |
| `TypeOf(node)`, `TypeAt(offset)` | the type of an expression. A text that a function builds has its `Prefix()` |
| `NativeTypeOf(node)` | the type with every docblock ignored, `mixed` where PHP's own say nothing |
| `Enforced(node)` | whether PHP itself enforces the type of a parameter, property or call |
| `OffsetExists(fetch)` | whether a read finds its offset on every array it reads |
| `VariablesAt(offset)` | the variables in scope |
| `Paths` | narrowed paths such as `$job->handler` or `$list[$key]` at a statement, named without the `$` |
| `Callees(node)` | the methods a written call runs, for each class of the object |
| `Issue.RestsOnPHPDoc()` | whether only a docblock shows it; without these the issues are those of `treatPhpDocTypesAsCertain: false` |

[What code uses](session.md#what-code-uses) has the rest. It is worked out when it is first
asked for, by an analyzer that `Config.Lend` gives or a new one; `InspectUses` does it at
once, and `InspectUnchecked` too, which asks no check of calls for issues.

- An `Analyzer` serves one goroutine: make one for each over the same codebase.
- `Issues()` is valid until the next call of the analyzer.
- `Input.Scan` must be the scan that the codebase holds for the file.
- The methods of a trait are analysed once for each class that uses it.

## Suppressing issues

| Tool | Comments |
| --- | --- |
| PHPStan | `@phpstan-ignore-line`, `@phpstan-ignore-next-line`, `@phpstan-ignore argument.type` |
| Psalm | `@psalm-suppress PossiblyNullReference` |
| mago | `@mago-expect analysis:undefined-variable` |

A baseline filters known issues:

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
