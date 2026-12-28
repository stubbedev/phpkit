<?php

namespace Undeclared\SharedItems;

function write(&$to, $value): void
{
    $to = $value;
}

function writtenOnTheWay()
{
    $items = ['a' => 1, 'k' => 'v'];
    $last = &$items[1];
    $seen = [];
    foreach ($items as $item) {
        $seen[] = $item;
        $last = [];
    }

    return [$item, $seen];
}

function writtenByACall()
{
    $items = ['a' => 1, 'k' => 'v'];
    $last = &$items['k'];
    $seen = [];
    foreach ($items as $item) {
        $seen[] = $item;
        write($last, 1.5);
    }

    return [$item, $seen];
}

/** @param list<int> $items */
function writtenAmongMany(array $items)
{
    $items[] = 1;
    $first = &$items[0];
    foreach ($items as $item) {
        if ($item === 'text') {
            return $item;
        }
        $first = 'text';
    }

    return $item;
}

function unshared()
{
    $items = ['a' => 1, 'k' => 'v'];
    $seen = [];
    foreach ($items as $item) {
        $seen[] = $item;
        $items['k'] = [];
    }

    return [$item, $seen];
}

function referredAndNotWritten()
{
    $items = ['a' => 1, 'k' => 'v'];
    $last = &$items['k'];
    $seen = [];
    foreach ($items as $item) {
        $seen[] = $item;
    }

    return [$item, $seen, $last];
}
