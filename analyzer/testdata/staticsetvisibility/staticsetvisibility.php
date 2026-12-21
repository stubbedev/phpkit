<?php

namespace StaticSetVisibility;

class Counter
{
    public private(set) static int $total = 0;

    public protected(set) static int $limit = 0;

    public static function bump(): void
    {
        self::$total++;
        static::$limit = 2;
    }
}

final class Child extends Counter
{
    public static function reset(): void
    {
        self::$limit = 0;
        self::$total = 0;
    }
}

function outside(): void
{
    Counter::$total = 5;
    Counter::$limit = 6;
    echo Counter::$total + Counter::$limit;
}
