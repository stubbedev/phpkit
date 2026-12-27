<?php

namespace DynamicGuards;

final class Known
{
    public int $x = 1;
}

/** @param 'x'|'y' $w */
function guarded(object $s, string $w): string
{
    if (!isset($s->{$w})) {
        return '';
    }
    $s->$w = 1;

    return gettype($s->{$w});
}

/** @param 'x'|'y' $w */
function known(Known $s, string $w): string
{
    return gettype($s->$w);
}
