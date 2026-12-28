<?php

namespace Missableitems;

final class C
{
    public int $v = 1;

    public function go(): string
    {
        return 'a';
    }
}

enum Suit
{
    case A;
    case B;
}

/**
 * @param list<C> $list
 * @param array<string, C> $map
 */
function instances(array $list, array $map, int $n, string $s): void
{
    if ($list[$n] instanceof C) { echo 1; }
    if (!$map[$s] instanceof C) { echo 2; }
    if (is_a($list[$n], C::class)) { echo 3; }
    if (is_subclass_of($list[$n], C::class)) { echo 4; }
}

/**
 * @param list<C> $list
 * @param list<int> $ints
 * @param list<true> $flags
 */
function identities(array $list, array $ints, array $flags, int $n): void
{
    if ($list[$n] === null) { echo 1; }
    if (null !== $ints[$n]) { echo 2; }
    if ($flags[$n] === true) { echo 3; }
    if ($ints[$n] === 'x') { echo 'never'; }
    if (is_string($ints[$n])) { echo 'never'; }
}

/**
 * @param list<C> $list
 * @param list<int> $ints
 * @param list<true> $flags
 */
function kinds(array $list, array $ints, array $flags, int $n): void
{
    if (is_object($list[$n])) { echo 1; }
    if (is_int($ints[$n])) { echo 2; }
    if (is_null($ints[$n])) { echo 3; }
    if (is_bool($flags[$n])) { echo 4; }
}

/**
 * @param list<C> $list
 * @param list<int<1, 5>> $ints
 * @param list<'a'|'b'> $texts
 */
function truths(array $list, array $ints, array $texts, int $n, bool $other): void
{
    if ($list[$n]) { echo 1; }
    if (!$ints[$n]) { echo 2; }
    if ($other || $list[$n]) { echo 3; }
    if ($texts[$n] && $other) { echo 4; }
    echo $list[$n] ? 5 : 6;
    if ($ints[$n] > 0) { echo 7; }
    if ($ints[$n] < 9) { echo 'always'; }
    if ($ints[$n] == 7) { echo 'never'; }
    if (in_array($texts[$n], ['a', 'b'], true)) { echo 8; }
    if (empty($list[$n])) { echo 9; }
    if (isset($list[$n])) { echo 10; }
}

/** @param array<string, C> $map */
function guarded(array $map, string $key): string
{
    $c = $map[$key];
    if ($c === null) {
        throw new \Exception($key);
    }
    return $c->go();
}

/** @param array<string, C> $map */
function fallbacks(array $map, string $key): ?string
{
    $c = $map[$key];
    $d = $c ?? new C();
    $e = $c ?: new C();
    if (!isset($c)) { return $d->go() . $e->go(); }
    return $c->go();
}

/** @param array<string, C> $map */
function safely(array $map, string $key): ?string
{
    $c = $map[$key];
    return $c?->go();
}

/** @param array<string, C> $map */
function looked(array $map, string $key)
{
    return $map[$key];
}

/** @param array<string, C> $map */
function handedOn(array $map, string $key): void
{
    if (looked($map, $key) === null) { echo 2; }
    $held = $c = $map[$key];
    if ($held === null || $c === null) { echo 3; }
    if (($d = $map[$key]) !== null) { echo $d->v; }
    if ($map[$key]->v === null) { echo 4; }
    if (($key === 'a' ? $map[$key] : new C()) === null) { echo 5; }
}

/**
 * @param array<string, Suit> $suits
 * @param array<string, 'a'|'b'> $texts
 */
function matched(array $suits, array $texts, string $key): ?int
{
    $r = match ($suits[$key]) {
        Suit::A => 1,
        Suit::B => 2,
        default => null,
    };
    if ($r === null) { return 0; }
    $t = $texts[$key];
    switch ($t) {
        case 'a':
            return 1;
        case 'b':
            return 2;
        default:
            if ($t === null) { return 3; }
            return 4;
    }
}

/**
 * @param list<array{C, int}> $pairs
 * @param list<C> $list
 */
function destructured(array $pairs, array $list, int $n): ?C
{
    [$c, $i] = $pairs[$n];
    if ($c === null) { return null; }
    [$first, $second] = $list;
    if ($second instanceof C) { return $second; }
    return $first;
}

/** @param list<C> $list */
function looped(array $list): int
{
    $i = 0;
    while (($c = $list[$i++]) !== null) { echo $c->v; }
    do { $c = $list[$i--]; } while ($c);
    return $i;
}

/**
 * @param list<C> $list
 * @param array<string, C> $map
 */
function ordinary(array $list, array $map, int $n, string $key): string
{
    if (!$list[$n]) { echo 'none'; }
    if (!$map[$key] instanceof C) { $map[$key] = new C(); }
    $total = $list[$n]->v + $list[$n + 1]->v;
    foreach ($list as $item) { $total += $item->v; }
    return $list[$n]->go() . $map[$key]->go() . $total;
}

/**
 * @param list<C> $list
 * @param array{a: C, b?: C} $shape
 */
function present(array $list, array $shape, int $n): void
{
    if ($shape['a'] instanceof C) { echo 1; }
    foreach ($list as $k => $item) {
        if ($list[$k] instanceof C) { echo 2; }
    }
    for ($i = 0; $i < count($list); $i++) {
        if ($list[$i] instanceof C) { echo 3; }
    }
    if (isset($list[$n]) && $list[$n] instanceof C) { echo 4; }
    if ($list[$n] instanceof C) {
        if ($list[$n] !== null) { echo 5; }
    }
    if ($list !== []) {
        if ($list[0] instanceof C) { echo 6; }
    }
    $list[$n] = new C();
    if ($list[$n] instanceof C) { echo 7; }
    $c = $list[7];
    if (!$c) { return; }
    if ($c instanceof C) { echo 8; }
    if ($c === null) { echo 9; }
}

final class Keeping
{
    public string $text = '';

    public static int $number = 0;

    /** @var string */
    public $untyped = '';

    /** @param array<string, string> $data */
    public function keep(array $data, string $key): void
    {
        $this->text = $data[$key];
        if (!is_string($this->text)) {
            echo 'never';
        }
        $this->untyped = $data[$key];
        if (!is_string($this->untyped)) {
            echo 'missing';
        }
    }

    /** @param array<string, int> $data */
    public function count(array $data, string $key): void
    {
        self::$number = $data[$key];
        if (self::$number === null) {
            echo 'never';
        }
    }

    /** @param array<string, string> $data */
    public function returned(array $data, string $key): string
    {
        return $data[$key];
    }

    /** @param array<string, string> $data */
    public function asked(array $data, string $key): bool
    {
        return $this->returned($data, $key) === null;
    }

    /** @param array<string, string> $data */
    public function cast(array $data, string $key): bool
    {
        return (string) $data[$key] === null || $data[$key] . 'x' === null;
    }
}

/** @param array<string, mixed> $server */
function converted(array $server, string $key): void
{
    if (null !== $server[$key]) {
        $server[$key] = (int) $server[$key];
    }
    if ($server[$key] === null) {
        echo 'was null';
    }
    \strlen($server[$key]);
}

/** @param array<string, mixed> $values */
function mixedItem(array $values, string $key): void
{
    $value = $values[$key];
    if ($value !== null) {
        $value = 1;
    }
    if (!is_int($value)) {
        echo 'was null';
    }
    \strlen($value);
}

/** @param list<null> $nulls */
function nothingBut(array $nulls, int $n): void
{
    $value = $nulls[$n];
    if (rand(0, 1) === 1) {
        $value = 1;
    }
    \strlen($value);
}

/** @param array<string, C> $map */
function byClosure(array $map, string $key): int
{
    $find = fn(string $k) => $map[$k];
    if ($find($key) === null) { return 1; }
    $search = function (string $k) use ($map) { return $map[$k]; };
    $found = $search($key);
    if ($found instanceof C) { return 2; }
    $other = $key === 'a' ? $find : $search;
    if ($other($key)) { return 3; }
    if ((fn() => $map[$key])() === null) { return 4; }
    return 5;
}

/** @param array<string, C> $map */
function byTypedClosure(array $map, string $key): int
{
    $strict = fn(string $k): C => $map[$k];
    if ($strict($key) === null) { return 1; }
    $made = fn(string $k) => new C();
    if ($made($key) === null) { return 2; }
    return 3;
}

/** @param list<C> $list */
function callables(array $list, int $n): void
{
    if (is_callable([$list[$n], 'go'])) { echo 1; }
    if (is_callable([new C(), 'go'])) { echo 'always'; }
    if (is_callable([$list[$n], 'missing'])) { echo 'never'; }
}

/** @param array<int, C> $map */
function silenced(array $map, int $n): int
{
    if (@$map[$n] === null) { return 1; }
    $kept = @$map[$n];
    if ($kept !== null) { return 2; }
    if (!@$map[$n] instanceof C) { return 3; }
    if (@new C() === null) { return 4; }
    return 5;
}
