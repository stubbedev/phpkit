<?php

namespace Undeclared\PartsReferred;

function toOneItem(int $number)
{
    $items = [1];
    $first = &$items[0];
    $second = &$items[0];
    [$first, $second] = [[1], $number];
    $result = [$first, $second, $items];

    return $result;
}

function toOneVariable(int $number)
{
    $second = 0;
    $first = &$second;
    ['a' => $first, 'b' => $second] = ['a' => 'x', 'b' => $number];
    $result = [$first, $second];

    return $result;
}

function apart(int $number)
{
    $items = [1, 2];
    $first = &$items[0];
    $second = &$items[1];
    [$first, $second] = [[1], $number];
    $result = [$first, $second, $items];

    return $result;
}
