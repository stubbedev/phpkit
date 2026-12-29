<?php

namespace CompactedReferences;

function named()
{
    $items = [1, 2];
    $item = &$items[0];
    $all = compact('items');
    $item = 'text';
    $result = $all;

    return $result;
}

function nested()
{
    $items = [1, 2];
    $item = &$items[0];
    $all = compact([['items']]);
    $item = 'text';
    $result = $all;

    return $result;
}

function another()
{
    $items = [1, 2];
    $others = [3, 4];
    $item = &$items[0];
    $all = compact('others');
    $item = 'text';
    $result = $all;

    return $result;
}
