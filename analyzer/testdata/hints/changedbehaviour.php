<?php

namespace ChangedBehaviour;

/** @return list<array<mixed>> */
function ranges(int $number): array
{
    return [
        range('1', '3'),
        range('a', '5'),
        range('1.5', 3),
        range('a', 'e', 2.0),
        range(1, 5, -1),
        range('a', 5),
        range('a', ''),
        range('aa', 'cc'),
        range('1', 'a', 1.5),
        range('a', 'e'),
        range('10', '12'),
        range(1, 5),
        range('5', 10),
        range(1, $number),
        range(5, 1, -1),
    ];
}

/**
 * @param array<int|string, int> $either
 * @param array<int, int> $numbers
 * @param array<string, int> $texts
 * @param array<int|numeric-string, int> $numeric
 */
function sorts(array $either, array $numbers, array $texts, array $numeric): void
{
    $moved = ['b' => 1, 1 => 2];
    ksort($moved);
    $equal = ['a' => 1, 0 => 2];
    krsort($equal);
    $below = [0 => 1, 'a' => 2];
    krsort($below);
    $numbered = ['5abc' => 1, 4 => 2, 6 => 3];
    ksort($numbered);
    $longer = ['10x' => 1, 9 => 2, 'b' => 3];
    ksort($longer);
    $negative = ['a' => 1, -1 => 2];
    ksort($negative);
    $flagged = ['b' => 1, 1 => 2];
    ksort($flagged, SORT_STRING);
    ksort($either);
    krsort($either, SORT_REGULAR);
    ksort($either, SORT_NUMERIC);
    ksort($numbers);
    ksort($texts);
    ksort($numeric);
}
