<?php

declare(strict_types=1);

namespace SpreadStringKeys;

/**
 * @param array<int[]> $untold
 * @param array<string, int[]> $named
 * @param list<int[]> $list
 * @param array<int, int[]> $numbered
 * @return int[]
 */
function merged(array $untold, array $named, array $list, array $numbered): array
{
    return [
        ...array_merge(...$untold),
        ...array_merge(...$named),
        ...array_merge(...array_values($named)),
        ...array_merge(...$list),
        ...array_merge(...$numbered),
        ...array_merge_recursive(...$untold),
        ...array_replace(...$list),
    ];
}

/**
 * @param int ...$values
 * @no-named-arguments
 */
function total(int ...$values): int
{
    return array_sum($values);
}

/**
 * @param int[] $untold
 * @param list<int> $list
 */
function totals(array $untold, array $list): int
{
    return total(...$untold) + total(...$list);
}
