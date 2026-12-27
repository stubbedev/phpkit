<?php

declare(strict_types=1);

namespace ShrinkingLists;

/** @param array<string, int> $parts */
function shortest(array $parts, int $most): string
{
    $previous = INF;
    $shown = '';

    while (count($parts) > $most && ($count = count($names = array_keys($parts))) > 1) {
        $index = min($count, $previous - 1) - 2;

        if ($index < 0) {
            break;
        }

        $shown .= $names[$index];
        array_pop($parts);
        $previous = $count;
    }

    return $shown;
}
