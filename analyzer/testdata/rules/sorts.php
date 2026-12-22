<?php

namespace Rules\Sorts;

/**
 * @param list<int> $list
 * @param array<int, string> $map
 * @param array{int} $one
 * @param array{int, 2?: int} $few
 * @param array{0?: int} $maybe
 * @param array{a: int} $keyed
 * @param non-empty-list<int> $full
 */
function sorts(array $list, array $map, array $one, array $few, array $maybe, array $keyed, array $full, int $flags): void
{
    $empty = [];
    sort($empty);
    $empty = [];
    ksort($empty);
    ksort($list);
    ksort($list, SORT_NUMERIC);
    ksort($list, SORT_STRING);
    ksort($list, SORT_REGULAR);
    ksort($list, $flags);
    ksort($list, flags: SORT_NUMERIC);
    ksort($full);
    krsort($full);
    sort($one);
    rsort($one);
    usort($one, static fn (int $a, int $b): int => $a <=> $b);
    shuffle($one);
    asort($one);
    uasort($one, static fn (int $a, int $b): int => $a <=> $b);
    ksort($one);
}

/**
 * @param array<int, string> $map
 * @param array{int, 2?: int} $few
 * @param array{0?: int} $maybe
 * @param array{a: int} $keyed
 */
function others(array $map, array $few, array $maybe, array $keyed): void
{
    sort($map);
    ksort($map);
    sort($few);
    asort($maybe);
    sort($maybe);
    asort($keyed);
    sort($keyed);
    natsort($keyed);
    NATCASESORT($keyed);
    uksort($keyed, static fn (string $a, string $b): int => $a <=> $b);
    arsort($keyed);
    if (count($map) === 1) {
        asort($map);
    }
}

/** @param list<int>|array{int} $u */
function unions(array $u): void
{
    ksort($u);
    asort($u);
}
