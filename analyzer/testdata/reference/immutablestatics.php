<?php

namespace ImmutableStatics;

/** @psalm-immutable */
class Cache
{
    /** @var array<string, int> */
    public static array $sizes;
    /**
     * @readonly
     * @var array<string, int>
     */
    public static array $marked;

    public static function size(string $s): int
    {
        self::$sizes = [];
        self::$marked = [];
        self::$marked[$s] = 1;

        return self::$sizes[$s] ??= strlen($s);
    }
}

function outside(string $s): int
{
    Cache::$marked = [];
    unset(Cache::$marked[$s]);

    return Cache::$sizes[$s] ??= strlen($s);
}
