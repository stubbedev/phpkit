<?php

namespace HandedOnReferences;

function merged()
{
    $items = [1, 2];
    $item = &$items[0];
    $all = array_merge($items, [3]);
    $item = 'text';
    $result = $all;

    return $result;
}

function reversed()
{
    $items = [1, 2];
    $item = &$items[0];
    $all = array_reverse($items);
    $item = 'text';
    $result = $all;

    return $result;
}

function iterated()
{
    $items = [1, 2];
    foreach ($items as &$item) {
    }
    $all = array_values($items);
    $item = 'text';
    $result = $all;

    return $result;
}

function spread()
{
    $items = [1, 2];
    $item = &$items[0];
    $all = [0, ...$items];
    $item = 'text';
    $result = $all;

    return $result;
}

function copied()
{
    $items = [1, 2];
    $all = array_merge($items, [3]);
    $items[0] = 'text';
    $result = $all;

    return $result;
}
