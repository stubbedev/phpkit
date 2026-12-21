<?php

namespace Inspect\KeySort;

/**
 * @param list<int> $numbers
 * @param non-empty-list<string> $words
 * @param array{a: int, b: string} $shape
 * @param array<string, int> $map
 */
function sorted(array $numbers, array $words, array $shape, array $map): void
{
    asort($numbers);
    $a = $numbers;
    uasort($words, fn (string $x, string $y): int => $x <=> $y);
    $b = $words;
    ksort($shape);
    $c = $shape;
    natsort($map);
    $d = $map;
}
