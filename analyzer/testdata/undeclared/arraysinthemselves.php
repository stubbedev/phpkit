<?php

namespace Undeclared\ArraysInThemselves;

function copied()
{
    $items = ['a' => 1, 'k' => 'v'];
    $item = &$items['k'];
    $item = $items;
    $result = [$item, $items];

    return $result;
}

function reversed()
{
    $items = ['a' => 1, 'k' => 'v'];
    $item = &$items['k'];
    $item = array_reverse($items);
    $result = $item;

    return $result;
}

function within()
{
    $items = [1, 2];
    $item = &$items[1];
    $item = [$items, 3];
    $result = $items;

    return $result;
}

function anotherItem()
{
    $items = [1, 2];
    $item = &$items[1];
    $items[0] = $item;
    $item = [3];
    $result = $items;

    return $result;
}

function withoutTheReference()
{
    $items = ['a' => 1, 'k' => 'v'];
    $item = &$items['k'];
    $item = ['b' => $items['a']];
    $result = $items;

    return $result;
}

function added()
{
    $items = ['a' => ['b' => 1]];
    $item = &$items['a'];
    $item += $items;
    $result = $items;

    return $result;
}
