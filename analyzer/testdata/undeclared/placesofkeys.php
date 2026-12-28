<?php

namespace Undeclared\PlacesOfKeys;

function countedAnew(bool $first, bool $named)
{
    $items = [];
    if ($first) {
        $items[0] = 1;
    }
    if ($named) {
        $items['name'] = 2;
    }
    $spread = [...$items, 'x'];
    $merged = array_merge($items, ['x']);
    $front = array_key_first($spread);
    $same = array_key_first($merged);

    return [$spread, $merged, $front, $same];
}

function givenAgain(bool $named)
{
    $items = [];
    if ($named) {
        $items['name'] = 1;
    }
    $items['other'] = 2;
    $spread = [...$items, 'name' => 3];
    $merged = array_merge($items, ['name' => 3]);
    $replaced = array_replace($items, ['name' => 3]);
    $front = array_key_first($spread);
    $same = array_key_first($merged);
    $equal = array_key_first($replaced);

    return [$spread, $merged, $replaced, $front, $same, $equal];
}

function eitherOrder(bool $turned)
{
    $items = $turned ? ['b' => 1, 'a' => 2] : ['a' => 1, 'b' => 2];
    $spread = [...$items, 3];
    $front = array_key_first($spread);

    return [$spread, $front];
}

function knownOrder(int $first)
{
    $spread = [...[$first, 'name' => 2], 3];
    $front = array_key_first($spread);
    $replaced = [...['a' => 1, 'b' => 2], 'a' => 3];
    $same = array_key_first($replaced);

    return [$spread, $front, $replaced, $same];
}
