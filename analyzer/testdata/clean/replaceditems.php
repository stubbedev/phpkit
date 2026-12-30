<?php

declare(strict_types=1);

namespace ReplacedItems;

/** @return array<int, bool|int|string> */
function replaced(int $at, bool $value): array
{
    $items = [$at, 'x'];
    $item = &$items[$at];
    $items[$at] = $value;
    echo array_is_list($items) ? "a list\n" : "no list\n";

    return [...$items, $item];
}

/** @return array<int, array<int, bool|int>> */
function replacedWithin(int $at, bool $value): array
{
    $items = [[1], [2]];
    $item = &$items[1][$at];
    $item = 4;
    $items[1][$at] = $value;
    echo array_is_list($items[1]) ? "a list\n" : "no list\n";

    return $items;
}

replaced(1, true);
replaced(5, true);
replacedWithin(0, true);
replacedWithin(5, true);
