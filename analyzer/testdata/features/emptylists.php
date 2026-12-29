<?php

namespace Features\EmptyLists;

use function PHPStan\dumpType;

function sorted(): void
{
    $items = [];
    usort($items, fn($x, $y) => 0);
    dumpType($items);
    $item = &$items[1];
    dumpType($items);
}

/** @param list<never> $items */
function given(array $items): void
{
    $item = &$items[1];
    dumpType($items);
}
