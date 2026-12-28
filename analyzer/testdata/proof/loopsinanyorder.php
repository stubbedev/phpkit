<?php

function firstKey(bool $moved): bool
{
    $items = ['a' => 1, 'k' => 'v'];
    if ($moved) {
        unset($items['a']);
        $items['a'] = 2;
    }
    foreach ($items as $key => $item) {
        return $key === 'a';
    }
}

function lastItem(bool $moved): bool
{
    $items = ['a' => 1, 'k' => 'v'];
    if ($moved) {
        unset($items['a']);
        $items['a'] = 2;
    }
    foreach ($items as $item) {
        $last = $item;
    }

    return $last === 'v';
}

/** @param array{a: int, ...<string, int>} $items */
function firstOfMore(array $items): bool
{
    foreach ($items as $key => $item) {
        return $key === 'a';
    }
}

function inOrder(): bool
{
    $items = ['a' => 1, 'k' => 'v'];
    foreach ($items as $key => $item) {
        return $key === 'a';
    }
}
