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

trait Tallies
{
    public private(set) static int $tally = 0, $spread
        = 0;
}

trait Unattached
{
    public private(set) static int $unattached = 0;
}

class Tallied
{
    use Tallies;

    public public(set) static int $open = 0;

    private(set) static int $implied = 0;

    public private(set) int $own = 0;

    protected static int $guarded = 0;
}

final class Retallied extends Tallied
{
}

final class Tallying
{
    use Tallies;
}

enum Suit
{
    use Tallies;
}

function tally(Retallied $child): void
{
    Retallied::$tally = 1;
    Retallied::$open = 2;
    Retallied::$implied = 3;
    $child->own = 4;
    echo Retallied::$guarded;
}

$anonymous = new class {
    public protected(set) static int $nameless = 0;
};

abstract class OtherwiseInvalid
{
    final private private(set) static int $sealed = 0;

    abstract public private(set) static int $unhooked;

    public private(set) static int $hooked { get => 1; }

    final public private(set) static int $kept = 0;
}
