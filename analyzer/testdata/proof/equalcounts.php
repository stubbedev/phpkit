<?php

declare(strict_types=1);

namespace EqualCounts;

/**
 * @param list<int> $a
 * @param list<int> $b
 * @return list<int>
 */
function sums(array $a, array $b): array
{
    if (count($a) !== count($b)) {
        return [];
    }
    $o = [];
    for ($i = 0; $i < count($a); $i++) {
        $o[] = $a[$i] + $b[$i];
    }
    return $o;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function same(array $a, array $b): bool
{
    if (count($a) === count($b)) {
        for ($i = 0; $i < count($a); $i++) {
            if ($a[$i] !== $b[$i]) {
                return false;
            }
        }
        return true;
    }
    return false;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function counted(array $a, array $b): int
{
    $n = count($a);
    if ($n !== count($b)) {
        throw new \LogicException();
    }
    $o = 0;
    for ($i = 0; $i < $n; $i++) {
        $o ^= $a[$i] ^ $b[$i];
    }
    return $o;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function least(array $a, array $b): int
{
    $n = min(count($a), count($b));
    $o = 0;
    for ($i = 0; $i < $n; $i++) {
        $o ^= $a[$i] ^ $b[$i];
    }
    return $o;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 * @return list<int>
 */
function added(array $a, array $b): array
{
    assert(count($a) === count($b));
    for ($i = 0; $i < count($a); $i++) {
        $a[$i] = $a[$i] ^ $b[$i];
    }
    return $a;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 * @return list<int>
 */
function grows(array $a, array $b): array
{
    if (count($a) !== count($b)) {
        return $a;
    }
    $a[] = 1;
    for ($i = 0; $i < count($a); $i++) {
        $a[$i] = $b[$i];
    }
    return $a;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function longer(array $a, array $b): int
{
    if (count($a) < count($b)) {
        return 0;
    }
    $o = 0;
    for ($i = 0; $i < count($a); $i++) {
        $o ^= $b[$i];
    }
    return $o;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function shorter(array $a, array $b): int
{
    if (count($a) > count($b)) {
        return 0;
    }
    $o = 0;
    for ($i = 0; $i < count($a); $i++) {
        $o ^= $b[$i];
    }
    return $o;
}

/**
 * @param array<int, int> $a
 * @param list<int> $b
 */
function holes(array $a, array $b): int
{
    if (count($a) !== count($b) || count($a) === 0) {
        return 0;
    }
    $a[0] = 1;
    $o = 0;
    for ($i = 0; $i < count($a); $i++) {
        $o ^= $b[$i];
    }
    return $o;
}

/**
 * @param list<int> $a
 * @param list<int> $b
 */
function shrinks(array $a, array $b): int
{
    if (count($a) !== count($b)) {
        return 0;
    }
    array_pop($b);
    $o = 0;
    for ($i = 0; $i < count($a); $i++) {
        $o ^= $b[$i];
    }
    return $o;
}

function letters(string $a, string $b): int
{
    if (strlen($a) !== strlen($b)) {
        return 0;
    }
    $o = 0;
    for ($i = 0; $i < strlen($a); $i++) {
        $o += $a[$i] === $b[$i] ? 1 : 0;
    }
    return $o;
}
