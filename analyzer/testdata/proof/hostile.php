<?php

declare(strict_types=1);

namespace Hostile;

class Shape
{
    protected int $size;

    public function __construct()
    {
        $this->init();
    }

    protected function init(): void
    {
        $this->size = 1;
    }

    public function size(): int
    {
        return $this->size;
    }
}

class Lazy extends Shape
{
    protected function init(): void
    {
    }
}

function uninitializedByOverride(): int
{
    return (new Lazy())->size();
}

final class Magic
{
    /** @var array<string, int> */
    private array $data = [];

    public function __get(string $name): int
    {
        return $this->data[$name];
    }
}

function magicMissing(Magic $m): int
{
    return $m->missing;
}

final class Cloned
{
    public function __construct(public ?Cloned $inner)
    {
    }

    public function depth(): int
    {
        return $this->inner->depth() + 1;
    }
}

function nullInner(): int
{
    return (new Cloned(null))->depth();
}

/** @param list<int> $l */
function listHole(array $l): int
{
    return $l[0];
}

/** @param non-empty-list<int> $l */
function listTail(array $l): int
{
    array_shift($l);
    return $l[0];
}

/** @param array<int, int> $a */
function maxEmpty(array $a): int
{
    return max($a);
}

function randomRange(int $a, int $b): int
{
    return random_int($a, $b);
}

function chunked(int $n): int
{
    return count(array_chunk([1], $n));
}

function modZero(int $a, int $b): int
{
    return $a % $b;
}

function shifted(int $a, int $b): int
{
    return $a << $b;
}

function divided(int $a, int $b): int
{
    return intdiv($a, $b);
}

function matched(int $a): int
{
    return match ($a) {
        1 => 2,
    };
}

enum Suit: string
{
    case Hearts = 'h';
}

function enumFrom(string $s): Suit
{
    return Suit::from($s);
}

function stringOffset(string $s): string
{
    return $s[0];
}

function substrCount(string $needle): int
{
    return substr_count('a', $needle);
}

function classFrom(string $name): object
{
    return new $name();
}

/** @param class-string<Shape> $name */
function shapeFrom(string $name): Shape
{
    return new $name(1);
}

abstract class Base
{
}

/** @param class-string<Base> $name */
function baseFrom(string $name): Base
{
    return new $name();
}

function recursion(int $n): int
{
    return recursion($n + 1);
}

/** @param \Closure(): int $f */
function calls(\Closure $f): int
{
    return $f();
}

function callsWrong(): int
{
    return calls(fn(): string => 'text');
}

function namedArguments(): int
{
    return listHole(...['x' => [1]]);
}

/** @param array<string, mixed> $args */
function spreadUnknown(array $args): string
{
    return strtoupper(...$args);
}

function sprintfMissing(string $format): string
{
    return sprintf($format, 1);
}

function arrayToString(): string
{
    $x = [1];
    return implode(',', [$x]) . "$x[1]";
}

function dateFrom(string $s): \DateTimeImmutable
{
    return new \DateTimeImmutable($s);
}

function jsonShape(string $s): string
{
    $d = json_decode($s, true);
    return $d['name'];
}

function envVar(): string
{
    return getenv('MISSING');
}

function superglobal(): string
{
    return $_GET['name'];
}

function sortedFlags(): int
{
    $a = [3, 1];
    return array_search(9, $a, true);
}

function iteratorEmpty(): int
{
    return (new \ArrayIterator([]))->current();
}

function finallyReturn(): int
{
    $x = 1;
    try {
        $x = 'text';
        throw new \RuntimeException('');
    } catch (\RuntimeException) {
        return $x;
    }
}

function thrownBefore(): int
{
    try {
        $y = strlen('a');
        may();
        $z = 1;
    } catch (\RuntimeException) {
        return $z;
    }
    return $y;
}

/** @throws \RuntimeException */
function may(): void
{
    throw new \RuntimeException('');
}

function switched(string $s): int
{
    switch ($s) {
        case 'a':
            $r = 1;
            break;
    }
    return $r;
}

final class Stat
{
    public static ?string $s = 'a';

    public static function reset(): void
    {
        self::$s = null;
    }
}

function staticReset(): int
{
    if (Stat::$s !== null) {
        Stat::reset();
        return strlen(Stat::$s);
    }
    return 0;
}

final class Tree implements \IteratorAggregate
{
    public ?Tree $left = null;

    public function getIterator(): \Iterator
    {
        return new \ArrayIterator([1]);
    }
}

/** @return \Iterator<int, string> */
function treeItems(): \Iterator
{
    return (new Tree())->getIterator();
}

function treeItem(): int
{
    foreach (treeItems() as $item) {
        return strlen($item);
    }
    return 0;
}

final class Late
{
    public readonly int $n;

    public function read(): int
    {
        return $this->n;
    }
}

function lateRead(): int
{
    return (new Late())->read();
}

final class Text
{
    public function __toString(): string
    {
        throw new \LogicException('');
    }
}

function textual(): string
{
    return 'a' . new Text();
}

function inverted(float $f): int
{
    return (int) round($f);
}

function castedArray(object $o): int
{
    return count((array) $o['x']);
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function identity(mixed $value): mixed
{
    return 'text';
}

function throughTemplate(): int
{
    return identity(1);
}

/** @param array{a?: int} $a */
function optionalKey(array $a): int
{
    return $a['a'];
}

function splitName(string $s): string
{
    [$first, $last] = explode(' ', $s);
    return $last;
}

function varArgs(int ...$n): int
{
    return $n[0];
}

function bigShift(): int
{
    return 1 << -1;
}

function absent(): int
{
    return constant('Hostile\MISSING');
}
