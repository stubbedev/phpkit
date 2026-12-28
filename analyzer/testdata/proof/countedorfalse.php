<?php

declare(strict_types=1);

namespace CountedOrFalse;

/** @param array<array-key, string> $values */
function keysCount(array $values): bool
{
    $next = 0;
    foreach (array_keys($values) as $key) {
        if ($next !== false && $key !== $next++) {
            $next = false;
        }
    }

    return $next === true;
}

function counted(int $rounds): int
{
    $next = 0;
    for ($round = 0; $round < $rounds; $round++) {
        if ($next !== false) {
            $next = $next >= 7 ? false : $next + 1;
        }
    }

    return $next === false ? -1 : $next;
}
