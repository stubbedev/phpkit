<?php

namespace Undeclared\RecountedKeys;

function spreadWithNames(string $name)
{
    $items = [1, 2];
    $items['s' . $name] = 3;
    $spread = [...$items, null];
    $merged = array_merge($items, [['x']]);

    return [$spread, $merged];
}

function spreadLists(array $names)
{
    $first = [1, 2];
    $both = [...$first, ...array_keys($names)];
    $merged = array_merge($first, [3]);

    return [$both, $merged];
}

function mergedOptions(string $name)
{
    $options = ['a' => 1, 'b' => 2];
    $merged = array_merge($options, ['b' => $name]);

    return [$merged, [...$options, 'c' => 3]];
}
