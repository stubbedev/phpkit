<?php

namespace Inspect\ArrayPlus;

/**
 * @param array{a: int, b?: string} $first
 * @param array{b: bool, c: float} $second
 * @param list<int> $numbers
 * @param array<string, int> $map
 * @param array{int, string} $pair
 */
function added(array $first, array $second, array $numbers, array $map, array $pair): void
{
    $a = $first + $second;
    $b = $second + $first;
    $c = ['a' => 1] + ['a' => 'x', 'b' => 2];
    $d = [1, 2] + [3, 4, 5];
    $e = $pair + [9, 9, 9];
    $f = $first + $map;
    $g = $numbers + $numbers;
}
