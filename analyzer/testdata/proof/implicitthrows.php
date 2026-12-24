<?php

namespace ImplicitThrows;

/** @implements \IteratorAggregate<int, int> */
final class Loud implements \ArrayAccess, \IteratorAggregate, \Countable, \JsonSerializable
{
    public int $declared = 1;
    /** @throws \Error */ public function __toString(): string { throw new \Error('a'); }
    /** @throws \TypeError */ public function __get(string $n): int { throw new \TypeError($n); }
    public function __set(string $n, int $v): void { throw new \ValueError($n); }
    public function __isset(string $n): bool { throw new \UnhandledMatchError($n); }
    public function __unset(string $n): void { throw new \ArithmeticError($n); }
    /** @throws \TypeError */ public function offsetGet(mixed $o): int { throw new \TypeError(); }
    /** @throws \ValueError */ public function offsetSet(mixed $o, mixed $v): void { throw new \ValueError(); }
    /** @throws \UnhandledMatchError */ public function offsetExists(mixed $o): bool { throw new \UnhandledMatchError(); }
    /** @throws \ArithmeticError */ public function offsetUnset(mixed $o): void { throw new \ArithmeticError(); }
    /** @throws \Error */ public function getIterator(): \ArrayIterator { throw new \Error(); }
    /** @throws \Error */ public function count(): int { throw new \Error(); }
    /** @throws \Error */ public function jsonSerialize(): mixed { throw new \Error(); }
    /** @throws \Error */ public function __clone() { throw new \Error(); }
    /** @throws \Error */ public function __invoke(): int { throw new \Error(); }
    /** @throws \Error */ public function __call(string $n, array $a): int { throw new \Error(); }
    /** @throws \Error */ public static function __callStatic(string $n, array $a): int { throw new \Error(); }
}

function reported(Loud $o): void
{
    $o == 'a';
    $o < 'b';
    trim($o);
    $o->x ?? 1;
    isset($o->x);
    isset($o->x->y);
    empty($o->x);
    $o->x += 1;
    $o->x++;
    $o->x ??= 1;
    $o['a'] ?? 1;
    isset($o['a']['b']);
    $o['a'] += 1;
    ['a' => $a] = $o;
    foreach ($o as $v) {
    }
    [...$o];
    count($o);
    json_encode($o);
    clone $o;
    $o();
    $o->nope();
    Loud::nope();
    [$o, 'missing']();
    call_user_func($o);
}

function silent(Loud $o, \ArrayObject $array): void
{
    echo $o->declared;
    $o->declared = 2;
    isset($o->declared);
    $o === 'a';
    $o == null;
    $o == $o;
    foreach ($array as $v) {
    }
    echo $array['a'];
    try {
        echo $o;
        echo $o->x;
        echo $o['a'];
        count($o);
    } catch (\Error) {
    }
}

/** @throws \Error */
function declares(Loud $o): string
{
    return (string) $o;
}

final class Steps implements \Iterator
{
    /** @throws \TypeError */ public function key(): int { throw new \TypeError(); }
    /** @throws \ValueError */ public function current(): int { throw new \ValueError(); }
    public function next(): void {}
    public function valid(): bool { return true; }
    public function rewind(): void {}
}

/** @return \Generator<int, int> */
function delegated(Steps $s): \Generator
{
    yield from $s;
}

function stepped(Steps $s): void
{
    foreach ($s as $v) {
    }
    foreach ($s as $k => $v) {
    }
}

function guarded(int $n): void
{
    try {
        throw new \TypeError();
    } catch (\Error) {
    }
    try {
        throw new \TypeError();
    } finally {
        return;
    }
    $f = static fn () => throw new \Error();
}

final class Reads
{
    /** @var array<string, int> */
    private array $data = [];

    public function __get(string $name): int
    {
        if (!isset($this->data[$name])) {
            throw new \Error($name);
        }
        return $this->$name;
    }

    public function own(): int
    {
        return $this->other;
    }
}

function guards(): void
{
    guarded(1);
}

final class Made
{
    public function __construct(int $n)
    {
        throw new \ValueError();
    }

    public static function make(): self
    {
        throw new self::$x;
    }
}

function makes(): void
{
    new Made(1);
}

function closures(): void
{
    $f = function (): void {
        throw new \Error();
    };
    $f();
    array_map(static fn (int $x): int => throw new \TypeError(), [1]);
}

interface Quiet
{
    public function run(): void;
}

final class NotQuiet implements Quiet
{
    /** @throws \Error */
    public function run(): void
    {
        throw new \Error();
    }
}

function viaInterface(Quiet $q): void
{
    $q->run();
}

final class Hooked
{
    public int $x {
        /** @throws \Error */
        get => throw new \Error();
        /** @throws \Error */
        set => throw new \Error();
    }
}

function hooks(Hooked $h): void
{
    echo $h->x;
    $h->x = 1;
}

/** @property int $known */
class Magic
{
    /** @throws \OutOfBoundsException */
    public function __get(string $name): int
    {
        throw new \OutOfBoundsException($name);
    }

    /** @throws \BadMethodCallException */
    public function __call(string $name, array $arguments): int
    {
        throw new \BadMethodCallException($name);
    }

    public function documentedProperty(): int
    {
        return $this->known + $this->unknown;
    }

    public function guardedCall(): int
    {
        if (!method_exists($this, 'later')) {
            return 0;
        }

        return $this->later() + (method_exists($this, 'other') ? $this->other() : $this->never());
    }

    public function createdCallable(): \Closure
    {
        return $this->later(...);
    }
}

class Forwards
{
    /** @throws \BadMethodCallException */
    public function __call(string $name, array $arguments): int
    {
        throw new \BadMethodCallException($name);
    }

    /** @throws \OutOfBoundsException */
    public static function __callStatic(string $name, array $arguments): int
    {
        throw new \OutOfBoundsException($name);
    }

    public function onThis(): int
    {
        return self::missing();
    }

    public static function onNothing(): int
    {
        return self::missing();
    }
}

final class Guarded
{
    public function __construct(private Magic $magic)
    {
    }

    public function run(int $value): int
    {
        if (method_exists($this->magic, 'prepare')) {
            $value = $this->magic->prepare($value);
        }

        return $value;
    }
}
