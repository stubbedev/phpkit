<?php

namespace ClassNameCases;

final class Shut {}
class Open {}

function matched(Shut $o): int
{
    return match ($o::class) {
        shut::class => 1,
        Shut::class => 2,
    };
}

function matchedOpen(object $o): int
{
    return match ($o::class) {
        Open::class => 1,
        open::class => 2,
        default => 3,
    };
}

function switched(Shut $o): int
{
    switch ($o::class) {
        case shut::class:
            return 1;
    }
    return $o instanceof Shut ? 2 : 3;
}

function same(Shut $o): int
{
    if ($o::class === shut::class) {
        return 1;
    }
    return $o instanceof Shut ? 2 : 3;
}

function other(Shut $o): int
{
    return $o::class !== shut::class ? 1 : 2;
}

function loose(Shut $o): int
{
    return $o::class == shut::class ? 1 : 2;
}

function listed(Shut $o): int
{
    return \in_array($o::class, [shut::class], true) ? 1 : 2;
}

function searched(Shut $o): int
{
    return \array_search($o::class, [shut::class, Shut::class], true) === 1 ? 1 : 2;
}

function made(): int
{
    $o = new shut;
    return match ($o::class) {
        Shut::class => 1,
    };
}

/** @param shut $o */
function documented(object $o): int
{
    return match ($o::class) {
        Shut::class => 1,
    };
}
