<?php

namespace Undeclared\CopiedItems;

function spread(?string $name)
{
    $items = [];
    $last = &$items[1];
    $all = [...$items, $last];
    $last = [];

    return [$all, $items];
}

function merged()
{
    $items = ['a' => 1];
    $last = &$items['a'];
    $all = array_merge($items, ['b' => 2]);
    $last = 'text';

    return [$all, $items];
}

function added()
{
    $items = ['a' => 1];
    $last = &$items['a'];
    $before = $items + ['b' => 2];
    $after = ['b' => 2] + $items;
    $last = 'text';

    return [$before, $after];
}

function covered()
{
    $items = ['a' => 1, 'b' => 2];
    $last = &$items['a'];
    $all = ['a' => 1.5] + $items;
    $last = 'text';

    return $all;
}

function unreferred()
{
    $items = ['a' => 1];
    $last = $items['a'];
    $all = [...$items, 'b' => 2];
    $last = 'text';

    return [$all, $last];
}

function putInPlaceOfItself(float $value)
{
    $items = ['a' => 1];
    $last = &$items['b'];
    $items = $items;
    $last = $value;
    $items = [...$items, 1];
    $before = $items;
    $last = 'text';

    return [$before, $items];
}

function passedOn()
{
    $items = ['a' => 1, 'b' => 2];
    $last = &$items['b'];
    $values = array_values($items);
    $end = array_slice($items, 1);
    $turned = array_reverse($items);
    $last = 'text';

    return [$values, $end, $turned];
}
