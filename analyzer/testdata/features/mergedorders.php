<?php

namespace Features\MergedOrders;

use function PHPStan\dumpType;

function listOrRecord(int $kind, int $at, bool $filled, ?int $number): void
{
    $items = ['a' => 1, 'k' => 'v'];
    $items[1] = $number;
    if (!$filled) {
        $items[$at] = $number;
    }
    switch ($kind) {
        case 7:
            $items = [1, 2, 3];
            break;
    }
    dumpType($items);
}
