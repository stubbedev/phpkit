<?php

namespace App\ArrayValues;

/**
 * @param list<int> $list
 * @param array<string, int> $map
 * @param array{} $empty
 * @param list<int>|array{} $maybeEmpty
 * @return list<list<int>>
 */
function renumbered(array $list, array $map, array $empty, array $maybeEmpty): array
{
    return [
        array_values($list),
        array_values($map),
        array_values($empty),
        array_values($maybeEmpty),
        array_values([1, 2]),
        array_values(['a' => 1]),
    ];
}
