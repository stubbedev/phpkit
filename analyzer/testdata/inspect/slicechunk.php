<?php

namespace Inspect;

final class Slices
{
    public const ZERO = 0;
    public const LAST = -1;
    public const NONE = 0;
}

/**
 * @param non-empty-list<int> $filled
 * @param list<int> $list
 * @param non-empty-array<string, int> $map
 * @param int<1, max> $positive
 */
function slices(array $filled, array $list, array $map, int $n, int $positive): void
{
    $head = array_slice([1, 2], 0, -1);
    $constants = array_slice([1, 2], Slices::ZERO, Slices::LAST);
    $tail = array_slice([1, 2], 1);
    $past = array_slice([1, 2], 2);
    $keyed = array_slice([1, 2], 1, 1, true);
    $named = array_slice(['a' => 1, 5 => 2, 7 => 3], 1);
    $fromEnd = array_slice([1, 2, 3], -2, 1);
    $bothEnds = array_slice([1, 2, 3], -2, -1);
    $reversedEmpty = array_slice([1, 2, 3], -3, -4);
    $mixedKeys = array_slice(['a' => 1, 3 => 2, 'b' => 3], 0, 3);
    $unknownOffset = array_slice([1, 2, 3], $n);
    $first = array_slice($filled, 0, 1);
    $all = array_slice($filled, 0);
    $toNull = array_slice($filled, 0, null);
    $bounded = array_slice($filled, 0, $positive);
    $rest = array_slice($filled, 1);
    $lastOne = array_slice($filled, -1);
    $keptList = array_slice($filled, 0, 1, true);
    $none = array_slice($filled, 0, 0);
    $listHead = array_slice($list, 0, 1);
    $mapHead = array_slice($map, 0, 1);
    $mapAll = array_slice($map, 0);
    $zero = array_chunk($filled, 0);
    $constantZero = array_chunk($filled, Slices::NONE);
    $negative = array_chunk($filled, -3);
    $pairs = array_chunk($filled, 2);
}
