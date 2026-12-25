<?php

/**
 * @template TKey of array-key
 * @template TValue
 *
 * @param array<TKey, TValue> $typed
 *
 * @return array<TKey, TValue>
 */
function untypedKeys(array $typed, mixed $other, bool $useOther): array
{
    return $useOther && is_array($other) ? $other : $typed;
}

/**
 * @template TKey of array-key
 *
 * @param array<TKey, int> $typed
 *
 * @return array<string, int>
 */
function namedKeys(array $typed, array $other, bool $useOther): array
{
    return $useOther ? $other : $typed;
}

/**
 * @template TKey of array-key
 *
 * @param array<TKey, int> $typed
 *
 * @return array<array-key, int>
 */
function anyKeys(array $typed, array $other, bool $useOther): array
{
    return $useOther ? $other : $typed;
}

/**
 * @param array<string, int> $typed
 *
 * @return array<string, int>
 */
function knownKeys(array $typed, array $other, bool $useOther): array
{
    return $useOther ? $other : $typed;
}
