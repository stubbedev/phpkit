<?php

namespace Reference\ItemContainers;

use function PHPStan\dumpType;

/**
 * @param list<string>|false $lines
 * @param array<string>|string|int|false $either
 */
function read(array|false $lines, array|string|int|false $either, mixed $key, float|bool $number): void
{
    if (str_contains($lines[$key], 'a')) {
        dumpType($lines);
    }
    if ($lines[$number]) {
        dumpType($lines);
    }
    if (is_string($either[$key])) {
        dumpType($either);
    }
    if ($lines[$key] === null) {
        dumpType($lines);
    }
    if (isset($lines[$key])) {
        dumpType($lines);
    }
}

/** @param list<string>|false $lines */
function braces(array|false $lines, mixed $at, int $end): int
{
    $inside = false;
    $braces = 0;
    for (; $at < $end; ++$at) {
        if (!$inside) {
            $inside = str_contains($lines[$at], 'function (');
        }
        if ($inside) {
            $braces += substr_count($lines[$at], '{');
            $inside = $braces > 0;
        }
    }

    return $braces;
}
