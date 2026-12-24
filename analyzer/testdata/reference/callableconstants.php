<?php

namespace CallableConstants;

final class Named
{
    public static function make(int $i): string
    {
        return (string) $i;
    }

    public function inst(): int
    {
        return 1;
    }
}

class Open
{
    public static function make(int $i): string
    {
        return (string) $i;
    }
}

/** @phpstan-pure */
function pure(string $s): int
{
    return strlen($s);
}

/** @phpstan-impure */
function impure(string $s): int
{
    return random_int(0, strlen($s));
}

function none(): int
{
    return 1;
}

final class Fits
{
    /** @var callable */
    const PLAIN = 'strlen';
    /** @var callable-string */
    const TEXT = 'CallableConstants\Open::make';
    /** @var callable(string): int */
    const SIGNED = 'strlen';
    /** @var callable */
    const PAIR = [Named::class, 'make'];
    /** @var callable(int): string */
    const SIGNEDPAIR = [Named::class, 'make'];
    /** @var callable(int): string */
    const STATICNAME = 'CallableConstants\Open::make';
    /** @var callable(string): int */
    const SURPLUS = 'CallableConstants\none';
    /** @var array<string, callable(string): int> */
    const TABLE = ['a' => 'strlen', 'b' => 'mb_strlen'];
    /** @var array<string, callable> */
    const PAIRS = ['a' => [Named::class, 'make'], 'b' => 'trim'];
    /** @var array{a: callable(string): int, b: int} */
    const SHAPE = ['a' => 'strlen', 'b' => 1];
    /** @var array<string, array<string, callable(string): int>> */
    const DEEP = ['x' => ['a' => 'strlen']];
    /** @var list<callable(string): int>|null */
    const LISTED = ['strlen'];
    /** @var callable(string): int|false */
    const EITHER = 'strlen';
    /** @var iterable<callable(string): int> */
    const ITERATED = ['strlen'];
    /** @var pure-callable(string): int */
    const PURE = 'CallableConstants\pure';

    /** @var pure-callable(string): int */
    public $pure = 'strlen';
    /** @var pure-callable */
    public $plain = 'CallableConstants\pure';
}

final class Misfits
{
    /** @var callable */
    const GONE = 'no_such_function';
    /** @var callable(string): string */
    const RETURNS = 'strlen';
    /** @var callable(array<int>): int */
    const TAKES = 'strlen';
    /** @var callable(): int */
    const FEWER = 'strlen';
    /** @var callable(string, int): int */
    const MORE = 'strlen';
    /** @var \Closure(string): int */
    const CLOSED = 'strlen';
    /** @var callable */
    const INSTANCE = [Named::class, 'inst'];
    /** @var callable */
    const NOMETHOD = [Named::class, 'gone'];
    /** @var callable */
    const PERHAPS = 'CallableConstants\Open::gone';
    /** @var callable */
    const NOCLASS = ['CallableConstants\None', 'gone'];
    /** @var array<string, callable(string): int> */
    const TABLE = ['a' => 'strlen', 'b' => 'trim'];
    /** @var array{a: callable(string): int, b: float} */
    const SHAPE = ['a' => 'strlen', 'b' => 1];
    /** @var callable|int */
    const EITHER = 'no_such_function';
    /** @var pure-callable(string): int */
    const IMPURE = 'CallableConstants\impure';
    /** @var pure-callable */
    const PLAINIMPURE = 'CallableConstants\impure';

    /** @var pure-callable(string): int */
    public $impure = 'CallableConstants\impure';
    /** @var pure-callable */
    public $plain = 'CallableConstants\impure';
}
