<?php

namespace Inspect\ArrayFlip;

/**
 * @template TKey of array-key
 * @template TValue
 * @param array<TKey, TValue> $map
 * @param list<int> $list
 * @param non-empty-array<string, int> $filled
 */
function flipped(array $map, array $list, array $filled): void
{
    $byValue = array_flip($map);
    $positions = array_flip($list);
    $names = array_flip($filled);
}
