<?php

namespace RefusedAppends;

/** @param array<string, list<int>> $items */
function read(array $items, object $holder): void
{
    $items['a'][] ??= 1;
    $holder->list[] ??= 1;
    $items[][0] ??= 1;
    echo $items[] ?? 1;
    var_dump(isset($items[]), isset($items[][0]), empty($items[]));
    unset($items[]);
    unset($items[][0]);
}

/** @param array<int, list<int>> $items */
function written(array $items): void
{
    $items[] = [1];
    $items[][] = 1;
    [$items[]] = [[1]];
    foreach ([[1]] as $items[]) {
    }
    $last = &$items[];
    $last = [2];
    sort($items[]);
    echo count($items);
}
