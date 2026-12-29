<?php

namespace UnsetUnknownKeys;

/**
 * @param non-empty-array{a?: int, k?: int} $either
 * @param 'a'|'k' $key
 */
function onlyOne(array $either, string $key): bool
{
    unset($either[$key]);
    return $either === [];
}

/** @param non-empty-array{a?: int, ...<string>} $open */
function unlisted(array $open): bool
{
    unset($open['b']);
    return $open === [];
}

/**
 * @param list{0?: int, 1?: int} $pair
 * @param 0|1 $index
 */
function gap(array $pair, int $index): bool
{
    unset($pair[$index]);
    return array_is_list($pair);
}

/**
 * @param non-empty-list<int>&array{0?: int, 1?: int} $pair
 * @param 0|1 $index
 */
function gapInBoth(array $pair, int $index): bool
{
    unset($pair[$index]);
    return array_is_list($pair);
}

function eachOfThem(): bool
{
    $list = ['a' => 1, 'k' => 'v'];
    foreach ($list as $key => &$item) {
        $item = false;
        unset($list[$key]);
    }
    return $list === [];
}
