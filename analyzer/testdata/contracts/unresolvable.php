<?php

namespace Unresolvable;

/**
 * @template T
 */
interface Holder
{
}

/**
 * @mixin int&string
 * @property int&string $bad
 * @property-read key-of<int> $bad2
 * @property int<5, 1> $bad3
 * @method int&string badReturn()
 * @method int badParam(int&string $x)
 * @method int badDefault(int<5, 1> $x)
 * @implements Holder<int&string>
 */
class Tags implements Holder
{
    /** @var int&string */
    public const BAD = 1;

    /** @var int<5, 1> */
    public const BAD_RANGE = 1;

    /** @phpstan-self-out self&int */
    public function selfOut(): void
    {
    }
}

/**
 * @mixin \stdClass&\DateTime
 * @extends Base<int<5, 1>>
 */
class MixesFine extends Base
{
    /**
     * @use GenericTrait<int&string>
     */
    use GenericTrait;
}

/**
 * @template T
 */
class Base
{
}

/**
 * @template T
 */
trait GenericTrait
{
}

/**
 * @template T
 * @param T $x
 * @return T&string
 */
function intersect(mixed $x): mixed
{
    return $x;
}

/**
 * @template T of array
 * @param T $x
 * @return key-of<T>
 */
function keys(array $x): mixed
{
    return $x;
}

/**
 * @template T of array
 * @template K
 * @param T $x
 * @param K $k
 * @return T[K]
 */
function offset(array $x, mixed $k): mixed
{
    return $x[$k];
}

/**
 * @template T of int
 * @param T $x
 * @return int<T, 1>|T
 */
function range(int $x): int
{
    return $x;
}

class Calls
{
    /**
     * @template T
     * @param T $x
     * @return T&string
     */
    public function m(mixed $x): mixed
    {
        return $x;
    }

    /**
     * @template T
     * @param T $x
     * @return T&string
     */
    public static function s(mixed $x): mixed
    {
        return $x;
    }

    /**
     * @template T
     * @param T $x
     * @return array<T&string>
     */
    public function nested(mixed $x): array
    {
        return [$x];
    }
}

/** @param callable(int): string $c */
function call0(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect(1));
}

/** @param callable(int): string $c */
function call1(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect('a'));
}

/** @param callable(int): string $c */
function call2(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect($m));
}

/** @param callable(int): string $c */
function call3(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect($i));
}

/** @param callable(int): string $c */
function call4(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect($o));
}

/** @param callable(int): string $c */
function call5(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($calls->m(1));
}

/** @param callable(int): string $c */
function call6(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($calls->m('a'));
}

/** @param callable(int): string $c */
function call7(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(Calls::s(1));
}

/** @param callable(int): string $c */
function call8(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($calls->nested(1));
}

/** @param callable(int): string $c */
function call9(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($c(1));
}

/** @param callable(int): string $c */
function call10(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect(...)(1));
}

/** @param callable(int): string $c */
function call11(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect([]));
}

/** @param callable(int): string $c */
function call12(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(intersect(null));
}

/** @param callable(int): string $c */
function call13(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($calls->m($calls));
}

/** @param callable(int): string $c */
function call14(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype($calls->nested('b'));
}

/** @param callable(int): string $c */
function call15(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(keys([]));
}

/** @param callable(int): string $c */
function call16(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(offset(['a' => 1], 'a'));
}

/** @param callable(int): string $c */
function call17(Calls $calls, callable $c, mixed $m, int $i, ?object $o): void
{
    echo \gettype(offset(['a' => 1], 'b'));
}

