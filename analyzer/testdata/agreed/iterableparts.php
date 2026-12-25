<?php

namespace IterableParts;

/**
 * @template K of array-key
 * @template V
 * @param array<K, V>|\Traversable<K, V>|object $items
 * @return array<K, V>
 */
function from($items): array
{
    return is_array($items) ? $items : [];
}

/** @param iterable<string, int> $items */
function sum(iterable $items): string
{
    return array_sum(from($items));
}

/** @param iterable<string, int> $items */
function firstOf(iterable $items): string
{
    foreach (from($items) as $key => $item) {
        return $key === 'a' ? $key : $item;
    }

    return '';
}

/**
 * @template V
 * @param array<V>|\Countable $items
 * @return V|null
 */
function counted($items)
{
    return is_array($items) ? array_shift($items) : null;
}

/** @param iterable<int> $items */
function refused(iterable $items): ?string
{
    return counted($items);
}
