<?php

namespace AccumulatedForms;

/** @param list<int> $items */
function nested(array $items)
{
    $all = array_reduce($items, fn ($carry, $item) => [$carry, $item], null);

    return $all;
}

/** @param list<int> $items */
function summed(array $items)
{
    $sum = array_reduce($items, fn ($carry, $item) => $carry + $item, 0);

    return $sum;
}

/** @param list<int> $items */
function joined(array $items)
{
    $text = array_reduce($items, fn ($carry, $item) => $carry . $item, '');

    return $text;
}
