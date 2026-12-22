<?php

namespace Features\Spread;

use function PHPStan\dumpType;

/**
 * @param array<string, int> $map
 * @param list<string> $list
 * @param array{a: int, b?: string} $shape
 * @param iterable<string, bool> $iter
 * @param array<int|string, float> $mixed
 */
function types(array $map, array $list, array $shape, iterable $iter, array $mixed): void
{
    dumpType([...['a' => 1], 'b' => 2]);
    dumpType([...['a' => 1], ...['a' => 'x']]);
    dumpType([...$map]);
    dumpType([...$list, 5]);
    dumpType([...$iter]);
    dumpType([...$mixed]);
    dumpType([...[5 => 'a', 6 => 'b']]);
}

function errors(int $i, ?array $n, \stdClass $o): void
{
    [...$i];
    [...$n];
    [...$o];
    const_(...['a' => 1]);
}

function const_(int $a): void
{
}

/**
 * @param array{0?: int, 1?: string} $optional
 * @param array{0: int, 1?: string} $tail
 */
function optionals(array $optional, array $tail): void
{
    dumpType([...$optional]);
    dumpType([...$tail, 'x']);
    dumpType(['x', ...$tail]);
}

function duplicates(): void
{
    $a = ['a' => 1, 'b' => 2, 'a' => 3];
    $b = [1 => 1, '1' => 2, true => 3];
    $c = [1, 2, 0 => 3];
    $d = [5 => 1, 2, 6 => 3];
    $f = ['a' => 1, 'b' => 2];
}
