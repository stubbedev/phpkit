<?php

namespace Proof\HalfArrays;

/** @param array{k: 'leaf'|array{m: 1}} $rows */
function writtenWhereArray(array $rows): bool
{
    $found = 1;
    if (is_array($rows['k'])) {
        $found = &$rows['k']['m'];
    }
    $found = 2;

    return is_array($rows['k']) && $rows['k']['m'] === 1;
}

/** @param array{k: 'leaf'|array{m: 1}} $rows */
function keptWhereText(array $rows): bool
{
    $found = 1;
    if (is_array($rows['k'])) {
        $found = &$rows['k']['m'];
    }
    $found = 2;

    return $rows['k'] === 'leaf';
}
