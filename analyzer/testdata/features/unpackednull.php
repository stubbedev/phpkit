<?php

namespace Features\UnpackedNull;

use function PHPStan\dumpType;

/**
 * @template T
 * @param T $value
 * @return T
 */
function first($value = 'none')
{
    return $value;
}

function two(int $a, int $b): int
{
    return $a + $b;
}

/**
 * @param non-empty-list<int>|null $n
 * @param array{int, int}|null $pair
 * @param non-empty-list<int> $sure
 */
function added(?array $n, ?array $pair, array $sure): void
{
    $l = [];
    array_push($l, ...$n);
    dumpType($l);
    dumpType(count($l));
    if ($l === []) {
        echo 'before 8.0';
    }
    $u = [];
    array_unshift($u, ...$pair);
    dumpType($u);
    $s = [];
    array_push($s, ...$sure);
    dumpType($s);
    dumpType([...$n]);
}

/**
 * @param non-empty-list<int> $sure
 * @param list<int> $list
 */
function repeated(array $sure, array $list): void
{
    $l = [];
    array_push($l, ...$list);
    dumpType($l);
    dumpType(count($l));
    $l = [];
    array_push($l, ...$sure);
    if (count($l) === 1) {
        echo 'one';
    }
    $l = ['a'];
    array_unshift($l, ...$sure);
    dumpType($l);
    $l = [];
    array_push($l, ...$sure);
    array_push($l, 'z');
    dumpType($l);
    if (count($list) < 3) {
        array_push($list, ...$sure);
        dumpType($list);
        dumpType(count($list));
    }
}

/**
 * @param non-empty-list<int>|null $n
 * @param array{int, int}|null $pair
 * @param non-empty-list<non-empty-list<int>>|null $each
 */
function passed(?array $n, ?array $pair, ?array $each): void
{
    dumpType(first(...$n));
    dumpType(two(...$pair));
    dumpType(max(1, 2, ...$n));
    dumpType(array_merge([], ...$each));
}

repeated([1, 2, 3], []);
try {
    added(null, null, [1]);
} catch (\Error $e) {
    echo $e->getMessage();
}
