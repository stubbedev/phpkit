<?php

declare(strict_types=1);

namespace JoinedKeys;

/**
 * @template K
 * @template V
 * @param array<K, V> $values
 * @param V $value
 * @return array<K|int, V>
 */
function added(array $values, mixed $value): array
{
    $values[] = $value;

    return $values;
}

/**
 * @template K
 * @template L
 * @param array<K|L, int> $values
 * @return array<K|L, int>
 */
function both(array $values): array
{
    return $values;
}

/** @param array<int, string> $values */
function numbered(array $values): void
{
    echo count($values);
}

/** @param array<string> $values */
function keyed(array $values): void
{
    echo count($values);
}

/**
 * @template K
 * @param array<K|int, string> $values
 */
function given(array $values): void
{
    keyed($values);
    numbered($values);
    echo count(array_keys($values));
}

/**
 * @template K
 * @template V
 * @param array<K|int, V> $values
 * @return array<K, V>
 */
function lost(array $values): array
{
    return $values;
}
