<?php

declare(strict_types=1);

namespace WrittenItems;

/** @param array<mixed> $items */
function replaceAll(array &$items): void
{
    foreach ($items as $key => $_) {
        $items[$key] = 'w';
    }
}

function byFunction(): int
{
    $b = 1;
    $items = [&$b];
    replaceAll($items);

    return strlen($b);
}

function byWalk(): int
{
    $b = 1;
    $items = [&$b];
    array_walk($items, function (mixed &$value): void {
        $value = 'k';
    });

    return strlen($b);
}

function afterLoop(): int
{
    $items = [1, 2];
    foreach ($items as &$b) {
        $b = 5;
    }
    array_walk($items, function (mixed &$value): void {
        $value = 'k';
    });

    return strlen($b);
}

function byItem(): int
{
    $items = [1, 2];
    $b = &$items[0];
    $b = 5;
    replaceAll($items);

    return strlen($b);
}
