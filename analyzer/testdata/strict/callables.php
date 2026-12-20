<?php

namespace App\Strict;

/**
 * @param list<mixed> $values
 * @return array<int, mixed>
 */
function strings(array $values): array
{
    return array_filter($values, 'is_string');
}

final class Filters
{
    /**
     * @template TKey of array-key
     * @template TValue
     * @param array<TKey, TValue> $array
     * @param callable(TValue, TKey): bool $callback
     * @return array<TKey, TValue>
     */
    public static function where(array $array, callable $callback): array
    {
        return array_filter($array, $callback, ARRAY_FILTER_USE_BOTH);
    }

    /**
     * @template TKey of array-key
     * @template TValue
     * @param array<TKey, TValue> $array
     * @param callable(TValue, TKey): bool $callback
     * @return array<TKey, TValue>
     */
    public static function reject(array $array, callable $callback): array
    {
        return self::where($array, fn ($value, $key): bool => !$callback($value, $key));
    }
}
