<?php

declare(strict_types=1);

namespace IterableKeys;

/**
 * @template K of array-key
 * @template V
 * @param array<K, V>|object $values
 */
function bound(array|object $values): void
{
    echo gettype($values);
}

/** @param array<int, mixed>|object $values */
function numbered(array|object $values): void
{
    echo gettype($values);
}

/** @param array<mixed>|null $values */
function nullable(?array $values): void
{
    echo gettype($values);
}

/**
 * @template K
 * @template V
 * @param iterable<K, V> $values
 */
function ruledOut(iterable $values): void
{
    if ($values instanceof \Traversable) {
        return;
    }
    bound($values);
    numbered($values);
    nullable($values);
}

/**
 * @template K
 * @template V
 * @param iterable<K, V> $values
 */
function whole(iterable $values): void
{
    bound($values);
    numbered($values);
}

/**
 * @template K
 * @template V
 * @param iterable<K, V> $values
 */
function checked(iterable $values): void
{
    if (is_array($values)) {
        bound($values);
        nullable($values);
    }
}

/**
 * @template K
 * @template V
 * @param array<K, V> $values
 * @return array<K, V>
 */
function documented(array $values): array
{
    bound($values);
    nullable($values);
    foreach ($values as $key => $value) {
        echo gettype($key), gettype($value);
    }

    return $values;
}
