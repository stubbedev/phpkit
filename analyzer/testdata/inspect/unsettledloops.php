<?php

namespace Inspect\UnsettledLoops;

/** @return array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string} */
function passedOn(int $steps): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = $i = $j = 0;
    while ($steps-- > 0) {
        $j = $i;
        $i = $h;
        $h = $g;
        $g = $f;
        $f = $e;
        $e = $d;
        $d = $c;
        $c = $b;
        $b = $a;
        $a = 'new';
    }

    return [$a, $b, $c, $d, $e, $f, $g, $h, $i, $j];
}

/** @return list<array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string}> */
function passedOnThroughout(): array
{
    return [passedOn(0), passedOn(4), passedOn(12)];
}

/** @return array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string} */
function passedOnByJumps(int $steps): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = $i = $j = 0;
    again:
    $j = $i;
    $i = $h;
    $h = $g;
    $g = $f;
    $f = $e;
    $e = $d;
    $d = $c;
    $c = $b;
    $b = $a;
    $a = 'new';
    if ($steps-- > 0) {
        goto again;
    }

    return [$a, $b, $c, $d, $e, $f, $g, $h, $i, $j];
}

/** @return list<array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string}> */
function passedOnByJumpsThroughout(): array
{
    return [passedOnByJumps(0), passedOnByJumps(4), passedOnByJumps(12)];
}

final class Relay
{
    public int|string $typed = 0;
    /** @var array<string, int|string|float> */
    public array $items = ['last' => 0];
}

/** @return array{int|string, int|string, int|string} */
function passedToProperty(Relay $relay, bool $refers, int $steps): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = 0;
    $surely = &$relay->typed;
    $maybe = 0;
    if ($refers) {
        $maybe = &$relay->typed;
    }
    $relay->typed = 0;
    while ($steps-- > 0) {
        $relay->typed = $h;
        $h = $g;
        $g = $f;
        $f = $e;
        $e = $d;
        $d = $c;
        $c = $b;
        $b = $a;
        $a = 'new';
    }

    return [$relay->typed, $surely, $maybe];
}

/** @return list<array{int|string, int|string, int|string}> */
function passedToPropertyThroughout(): array
{
    return [passedToProperty(new Relay(), true, 0), passedToProperty(new Relay(), true, 12), passedToProperty(new Relay(), false, 12)];
}

/** @return array{int|string|float, int|string|float, int|string|float} */
function passedToItem(Relay $relay, bool $refers, int $steps): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = 0;
    $surely = &$relay->items['last'];
    $maybe = 0;
    if ($refers) {
        $maybe = &$relay->items['last'];
    }
    $relay->items['last'] = 0;
    while ($steps-- > 0) {
        $relay->items['last'] = $h;
        $h = $g;
        $g = $f;
        $f = $e;
        $e = $d;
        $d = $c;
        $c = $b;
        $b = $a;
        $a = 'new';
    }
    $held = $relay->items['last'];
    $relay->items['last'] = 1.5;

    return [$held, $surely, $maybe];
}

/** @return list<array{int|string|float, int|string|float, int|string|float}> */
function passedToItemThroughout(): array
{
    return [passedToItem(new Relay(), true, 0), passedToItem(new Relay(), true, 12), passedToItem(new Relay(), false, 12)];
}

/**
 * @param array{first: int, second: int, ...<string, int>} $items
 * @return array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string}
 */
function passedOnBeyondKeys(array $items): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = 0;
    foreach ($items as $item) {
        $h = $g;
        $g = $f;
        $f = $e;
        $e = $d;
        $d = $c;
        $c = $b;
        $b = $a;
        $a = 'new';
    }

    return [$a, $b, $c, $d, $e, $f, $g, $h];
}

/** @return list<array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string}> */
function passedOnBeyondKeysThroughout(): array
{
    return [
        passedOnBeyondKeys(['first' => 1, 'second' => 2]),
        passedOnBeyondKeys(['first' => 1, 'second' => 2, 'c' => 3, 'd' => 4, 'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8, 'i' => 9, 'j' => 10, 'k' => 11, 'l' => 12]),
    ];
}

/** @return list<int|string> */
function passedOnDeepInside(int $n): array
{
    $seen = [];
    $x = $y = $z = 0;
    for ($p = 0; $p < $n; $p++) {
        for ($q = 0; $q < $n; $q++) {
            for ($r = 0; $r < $n; $r++) {
                for ($s = 0; $s < $n; $s++) {
                    for ($t = 0; $t < $n; $t++) {
                        for ($u = 0; $u < $n; $u++) {
                            for ($v = 0; $v < $n; $v++) {
                                $a = $x;
                                $b = $c = $d = $e = $f = 0;
                                for ($w = 0; $w < 6; $w++) {
                                    $seen[$p] = [$a, $b, $c, $d, $e, $f];
                                    $f = $e;
                                    $e = $d;
                                    $d = $c;
                                    $c = $b;
                                    $b = $a;
                                }
                                $a = $b = $c = $d = $e = $f = null;
                            }
                        }
                    }
                }
            }
        }
        $x = $y;
        $y = $z;
        $z = 'new';
    }

    return $seen[$n - 1] ?? [];
}

/** @return list<list<int|string>> */
function passedOnDeepInsideThroughout(): array
{
    return [passedOnDeepInside(1), passedOnDeepInside(4)];
}
