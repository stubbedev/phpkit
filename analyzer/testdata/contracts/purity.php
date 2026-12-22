<?php

namespace Purity;

class Printed
{
    public function __toString(): string
    {
        echo 1;

        return 'a';
    }
}

class Quiet
{
    /** @phpstan-pure */
    public function __toString(): string
    {
        return 'a';
    }
}

final class Unsure
{
    public function __toString(): string
    {
        return 'a';
    }
}

class Hooked
{
    public int $noisy {
        get {
            echo 1;

            return 1;
        }
    }

    public int $quiet {
        get => 1;
    }

    /** @phpstan-pure */
    public int $tagged {
        get => 1;
    }

    public int $taggedHook {
        /** @phpstan-pure */
        get {
            echo 1;

            return 1;
        }
    }

    public int $stored = 1 {
        set {
            echo $value;
            $this->stored = $value;
        }
    }

    /** @phpstan-pure */
    public function a(): int
    {
        return $this->noisy;
    }

    /** @phpstan-pure */
    public function b(): int
    {
        return $this->quiet;
    }

    /** @phpstan-pure */
    public function c(): int
    {
        return $this->taggedHook;
    }
}

/** @phpstan-pure */
function concat(Printed $p): string
{
    return 'a' . $p;
}

/** @phpstan-pure */
function interpolated(Printed $p): string
{
    return "a{$p}";
}

/** @phpstan-pure */
function cast(Printed $p): string
{
    return (string) $p;
}

/** @phpstan-pure */
function quietly(Quiet $p): string
{
    return 'a' . $p;
}

/** @phpstan-pure */
function unsurely(Unsure $p): string
{
    return 'a' . $p;
}

/** @phpstan-pure */
function maybeString(Unsure|string $p): string
{
    return (string) $p;
}

/** @phpstan-pure */
function stringable(\Stringable $p): string
{
    return (string) $p;
}

/** @phpstan-pure */
function compared(Unsure $p): bool
{
    return 'a' == $p;
}

/** @phpstan-pure */
function readsHook(Hooked $h): int
{
    return $h->noisy;
}

/** @phpstan-pure */
function readsQuiet(Hooked $h): int
{
    return $h->quiet;
}

/** @phpstan-pure */
function readsTagged(Hooked $h): int
{
    return $h->tagged;
}

/** @phpstan-pure */
function writesNew(): int
{
    $h = new Hooked();
    $h->stored = 2;

    return $h->stored;
}

/** @phpstan-pure */
function called(): int
{
    return (function (): int {
        echo 1;

        return 1;
    })();
}

/** @phpstan-pure */
function calledArrow(): int
{
    return (fn (): int => print(1))();
}

/** @phpstan-pure */
function calledQuiet(): int
{
    return (fn (): int => 1)();
}

/** @phpstan-pure */
function calledVariable(): int
{
    $f = fn (): int => print(1);

    return $f();
}

/** @phpstan-pure */
function unknownCallee(callable $f): int
{
    return (int) $f();
}

/** @phpstan-pure */
function unknownClosure(\Closure $f): int
{
    return (int) $f();
}

/** @phpstan-pure */
function byName(string $f): int
{
    return (int) $f();
}

/** @phpstan-pure */
function missing(): int
{
    return \doesNotExist();
}

/** @phpstan-pure */
function missingClass(): object
{
    return new \DoesNotExist();
}

/** @phpstan-pure */
function dynamicClass(string $c): object
{
    return new $c();
}

/** @phpstan-pure */
function dynamicMethod(Quiet $q, string $m): mixed
{
    return $q->$m();
}

/** @phpstan-pure */
function mixedMethod(mixed $q): mixed
{
    return $q->foo();
}

/** @phpstan-pure */
function voidEcho(): void
{
    echo 1;
}

/** @phpstan-pure */
function voidNothing(): void
{
}

/** @phpstan-pure */
function voidParam(int $a): void
{
    $a = 1;
}

/** @phpstan-pure */
function voidThrows(int $a): void
{
    if ($a) {
        throw new \Exception();
    }
}

/** @phpstan-pure */
function voidAsserts(mixed $a): void
{
    \assert($a !== null);
}

class Voids
{
    /** @phpstan-pure */
    public function a(): void
    {
    }

    /** @phpstan-pure */
    public function __construct()
    {
    }

    /** @phpstan-pure */
    public function b(): void
    {
        echo 1;
    }
}

function idle(): void
{
    \strlen('a');
}

function idleNew(): void
{
    new \stdClass();
}

function idleUnset(int $a): void
{
    unset($a);
}

function idleAssign(): void
{
    $a = 1;
}

function idleNested(): void
{
    $a = [];
    $a['x']['y'] = 1;
}

function idleCall(): void
{
    quietly(new Quiet());
}

/** @phpstan-pure */
function guarded(): int
{
    if (\function_exists('nope')) {
        return nope();
    }

    return 1;
}

/** @phpstan-pure */
function nullableCall(?Quiet $q): ?string
{
    return $q?->__toString();
}

/** @phpstan-pure */
function unionCall(Quiet|Printed $q): string
{
    return $q->__toString();
}

/** @phpstan-pure */
function objectCall(object $q): mixed
{
    return $q->foo();
}

/** @phpstan-pure */
function classStringNew(string $c): object
{
    /** @var class-string<Quiet> $c */
    return new $c();
}

/** @phpstan-pure */
function staticUnknown(string $c): mixed
{
    return $c::make();
}

/** @phpstan-pure */
function staticMissing(): mixed
{
    return Quiet::make();
}

/** @phpstan-pure */
function staticMissingClass(): mixed
{
    return \Nope::make();
}

/** @phpstan-pure */
function missingMethod(Quiet $q): mixed
{
    return $q->make();
}

/** @phpstan-pure */
function implicitArgument(Unsure $u): int
{
    return \strlen($u);
}

/** @phpstan-pure */
function joined(Unsure $u): string
{
    return \implode(',', [$u]);
}

/** @phpstan-pure */
function mixedConcat(mixed $u): string
{
    return 'a' . $u;
}

function idleUnsetOffset(array $a): void
{
    unset($a['b']);
}

function idleConcat(Unsure $u): void
{
    $a = 'a' . $u;
}

function idleQuiet(Quiet $u): void
{
    $a = 'a' . $u;
}

function idleUnsetProperty(\stdClass $u): void
{
    unset($u->a);
}

/** @phpstan-pure */
function exceptionString(\Exception $u): string
{
    return 'a' . $u;
}

class Magic
{
    public function __call(string $name, array $args): mixed
    {
        return 1;
    }
}

/** @phpstan-pure */
function magicCall(Magic $m): mixed
{
    return $m->foo();
}

/** @phpstan-pure */
function templated(\SimpleXMLElement $m): string
{
    return (string) $m;
}

/** @phpstan-pure */
function unsetWithin(array $a): array
{
    unset($a['x']);

    return $a;
}
