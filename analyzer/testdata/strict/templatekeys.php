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
}
