<?php

namespace Undeclared\BesideRest;

function writtenInOneBranch(int $key, ?string $text, bool $write)
{
    $items = ['a' => 1];
    $items[$key % 1000] = 2;
    if ($write) {
        $items[1] = $text;
    }

    $result = $items;

    return $result;
}

function writtenInLoop(int $key, ?string $text, array $given)
{
    $items = ['a' => 1];
    $items[$key % 1000] = 2;
    foreach ($given as $unused) {
        $items[1] = $text;
    }

    $result = $items;

    return $result;
}

function otherKey(int $key, ?string $text, bool $write)
{
    $items = ['a' => 1];
    $items[$key % 1000] = 2;
    if ($write) {
        $items['b'] = $text;
    }

    $result = $items;

    return $result;
}
