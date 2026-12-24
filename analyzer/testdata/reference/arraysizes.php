<?php

namespace ArraySizes;

/** @param list<string> $key_parts */
function popped(array $key_parts): string
{
    while (count($key_parts) > 3 && end($key_parts) === ']') {
        array_pop($key_parts);
        $key = array_pop($key_parts);
        array_pop($key_parts);
        if ($key === null) {
            return 'a';
        }
    }

    return 'b';
}

/** @param list<string> $k */
function p1(array $k): int
{
    if (count($k) > 3) {
        array_pop($k);
        $x = array_pop($k);
        if ($x === null) {
            return 1;
        }
    }
    if (count($k) >= 2) {
        array_shift($k);
        $y = array_shift($k);
        if ($y === null) {
            return 1;
        }
    }

    return 2;
}

/** @param array<string, int> $k */
function p2(array $k): int
{
    if (count($k) === 3) {
        array_pop($k);
        echo count($k);
        $k['a'] = 1;
        echo count($k);
    }

    return 2;
}

/** @param list<int> $k */
function sizes(array $k, int $by): int
{
    if (count($k) > 2) {
        array_pop($k);
        if ($by > 3) {
            array_pop($k);
        }
        array_pop($k);

        return $k === [] ? 1 : 2;
    }
    if (count($k) === 2) {
        array_push($k, ...[]);
        array_pop($k);
        array_pop($k);

        return $k === [] ? 3 : 4;
    }
    foreach ([1, 2] as $_) {
        array_shift($k);
    }

    return array_pop($k) === null ? 5 : 6;
}

/** @param array<int, int> $k */
function drains(array $k): int
{
    while (count($k) > 1) {
        array_pop($k);
    }

    return $k === [] ? 1 : 2;
}
