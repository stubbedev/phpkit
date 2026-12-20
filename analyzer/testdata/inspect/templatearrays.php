<?php

namespace App\Inspect;

/**
 * @template TKey of array-key
 * @template TValue
 *
 * @param array<TKey, TValue> $items
 */
function templateArrays(array $items, bool $preserve): void
{
    $chunks = array_chunk($items, 2, $preserve);
    $kept = array_chunk($items, 2, true);
}
