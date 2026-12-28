<?php

namespace Undeclared\FractionalKeys;

function truncated()
{
    $items = [];
    $items[1.7] = 'a';
    $items[-1.7] = 'b';
    $result = [$items, $items[1]];

    return $result;
}

/** @param 1|2 $key */
function perhapsMoved(int $key, bool $write)
{
    $items = ['a' => 1];
    if ($write) {
        $items[1] = 'x';
    }
    $items[] = 0;
    $items[$key] = 'y';
    $result = $items;

    return $result;
}
