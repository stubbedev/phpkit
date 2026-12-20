<?php

namespace App\Inspect;

/**
 * @template TKey of array-key
 * @template TValue
 *
 * @param array<TKey, TValue> $items
 * @param list<TValue> $values
 */
function templateArrays(array $items, array $values, bool $preserve): void
{
    $chunks = array_chunk($items, 2, $preserve);
    $kept = array_chunk($items, 2, true);
    $combined = array_combine($values, $values);
}
