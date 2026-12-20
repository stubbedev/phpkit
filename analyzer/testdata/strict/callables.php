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

/**
 * @template TValue
 */
final class Comparing
{
    /** @param TValue $value */
    public function take($value): void
    {
    }

    /** @return callable(TValue, TValue): bool */
    public function comparator(): callable
    {
        return fn ($left, $right): bool => $left === $right;
    }

    public function run(mixed $value): bool
    {
        $this->take($value);
        $compare = $this->comparator();
        return $compare($value, $value);
    }
}
