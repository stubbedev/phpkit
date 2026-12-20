<?php

namespace App\UnionPurity;

final class Widget
{
    public static int $count = 0;

    /** @phpstan-pure */
    public static function pure(): int
    {
        return 1;
    }

    public static function impure(): void
    {
        self::$count++;
    }
}

final class Gadget
{
    public static int $count = 0;

    /** @phpstan-pure */
    public static function pure(): int
    {
        return 2;
    }

    public static function impure(): void
    {
        self::$count++;
    }
}

/** @param class-string<Widget>|class-string<Gadget> $cls */
function onlyPure(string $cls): void
{
    $cls::pure();
}

/** @param class-string<Widget>|class-string<Gadget> $cls */
function onlyImpure(string $cls): void
{
    $cls::impure();
}

/** @param class-string<Widget> $one */
function singlePure(string $one): void
{
    $one::pure();
}

/** @param Widget|Gadget $object */
function objectPure(object $object): void
{
    $object::pure();
}

/** @param Widget|Gadget $object */
function objectImpure(object $object): void
{
    $object::impure();
}
