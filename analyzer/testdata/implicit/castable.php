<?php

namespace Implicit\Castable;

/**
 * @param list<\stdClass> $objects
 */
function castable(array $implicit, array $objects): void
{
    echo implode(',', $implicit);
    echo strtr('x', $objects);
    array_diff_uassoc($objects, $objects, fn (int $a, int $b): int => $a <=> $b);
}
