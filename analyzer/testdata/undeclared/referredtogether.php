<?php

function byLoop(int $first, string $second): array
{
    $items = [$first, $second];
    foreach ($items as &$item) {
        echo $item;
    }
    $last = &$items[1];
    $items = [];
    $item = 5;
    $result = [$item, $last];

    return $result;
}

function byKey(string $text): array
{
    $items = ['a' => $text, 'b' => $text];
    $one = &$items['a'];
    $other = &$items['a'];
    unset($items);
    $other = 5;
    $result = [$one, $other];

    return $result;
}

function apart(string $text): array
{
    $items = ['a' => $text, 'b' => $text];
    $one = &$items['a'];
    $other = &$items['b'];
    unset($items);
    $other = 5;
    $result = [$one, $other];

    return $result;
}
