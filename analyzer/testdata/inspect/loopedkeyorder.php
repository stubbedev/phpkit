<?php

namespace Inspect\LoopedKeyOrder;

/**
 * @param array{a: int<0, 1>, b: int} $counts
 * @return array{int|string, list<int|string>}
 */
function lastCounted(array $counts, int $steps): array
{
    while ($steps-- > 0) {
        $counts['a']++;
    }

    return [array_key_last($counts), array_keys($counts)];
}

/** @return array{int|string, list<int|string>} */
function lastCountedInOtherOrder(): array
{
    return lastCounted(['b' => 0, 'a' => 0], 3);
}

/** @return array{int|string, list<int|string>} */
function lastPicked(bool $first, int $steps): array
{
    if ($first) {
        $picked = ['a' => 0, 'b' => 0];
    } else {
        $picked = ['b' => 0, 'a' => 0];
    }
    while ($steps-- > 0) {
        $picked['a']++;
    }

    return [array_key_last($picked), array_keys($picked)];
}

/** @return list<array{int|string, list<int|string>}> */
function lastPickedInBothOrders(): array
{
    return [lastPicked(true, 3), lastPicked(false, 3)];
}
