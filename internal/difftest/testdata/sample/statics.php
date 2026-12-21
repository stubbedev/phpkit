<?php

namespace Sample;

class Tally
{
    public private(set) static int $total = 0;

    public protected(set) static int $limit = 0;

    public static function bump(): void
    {
        self::$total++;
        static::$limit = 2;
    }
}

final class Subtally extends Tally
{
    public static function reset(): void
    {
        self::$limit = 0;
        self::$total = 0;
    }
}

function tally(): int
{
    Tally::$total = 5;
    Tally::$limit = 6;
    return Tally::$total + Tally::$limit;
}
