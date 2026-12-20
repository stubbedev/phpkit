<?php

namespace App\UnionFetches;

final class Widget
{
    public const LIMIT = 1;

    public static int $count = 0;
}

final class Gadget
{
    public const LIMIT = 2;

    public static int $count = 0;
}

class Open
{
    public const LIMIT = 3;

    public static int $count = 0;
}

/** @param class-string<Widget>|class-string<Gadget> $cls */
function constant(string $cls): string
{
    return $cls::LIMIT;
}

/** @param class-string<Widget>|class-string<Gadget> $cls */
function property(string $cls): string
{
    return $cls::$count;
}

function objects(Widget|Gadget $object): string
{
    return $object::LIMIT;
}

/** @param class-string<Widget>|class-string<Open> $cls */
function overridable(string $cls): string
{
    return $cls::LIMIT;
}

/** @param class-string<Open> $open */
function single(string $open): string
{
    return $open::LIMIT;
}

/** @param class-string<Widget>|class-string<Open> $cls */
function openProperty(string $cls): string
{
    return $cls::$count;
}
