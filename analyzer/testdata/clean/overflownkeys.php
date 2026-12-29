<?php

namespace App\OverflownKeys;

/** @param array-key $key */
function joined(int $number, $key, bool $keyed): string
{
    $next = $number + 1;
    if ($keyed) {
        $next = $key;
    }
    return is_float($next) ? 'float' : 'key';
}

/** @param array<int> $items */
function lastKey(int $number, array $items): string
{
    $at = $number;
    $at++;
    foreach ($items as $key => $_) {
        $at = $key;
    }
    return is_float($at) ? 'float' : 'key';
}
