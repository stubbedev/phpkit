<?php

function appended(int $key): array
{
    $items = [1, 2];
    unset($items[1]);
    unset($items[$key]);
    foreach ($items as $item) {
        $items[] = 5;
    }

    $result = $items;

    return $result;
}

function firstOf(string $key, bool $moved): array
{
    $items = ['a' => 1, 'k' => 'v'];
    if ($moved) {
        $items['s' . $key] = 1;
        unset($items['a']);
    }

    $result = [array_keys($items), array_key_first($items)];

    return $result;
}
