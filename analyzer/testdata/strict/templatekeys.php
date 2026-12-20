<?php

namespace App\Strict;

final class TemplateKeys
{
    /** @param array<string, int> $counts */
    public static function named(array $counts): int
    {
        return count($counts);
    }

    /** @param array<array-key, int> $counts */
    public static function keyed(array $counts): int
    {
        return count($counts);
    }

    /**
     * @template TKey
     *
     * @param array<TKey, int> $counts
     */
    public static function anyKeys(array $counts): int
    {
        return self::keyed($counts) + self::named($counts);
    }

    /**
     * @template TKey of array-key = array-key
     * @template TValue = mixed
     *
     * @param array<TKey, TValue>|\Traversable<TKey, TValue>|object $items
     * @return array<TKey, TValue>
     */
    public static function from($items): array
    {
        return [];
    }

    /**
     * @template TKey
     * @template TValue
     *
     * @param iterable<TKey, TValue> $items
     */
    public static function size($items): int
    {
        return self::counted(self::from($items));
    }

    /** @param array<array-key, mixed> $items */
    private static function counted(array $items): int
    {
        return count($items);
    }
}
