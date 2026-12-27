<?php

declare(strict_types=1);

namespace SameItems;

final class Box
{
    /** @var array<mixed> */
    public array $items = [];
}

function change(mixed &$value): void
{
    $value = 5;
}

/** @param array<mixed> $items */
function itemOfUnknownKey(array $items, string $key): bool
{
    $some = &$items[$key];
    $some = 1;
    change($items['key']);

    return $some === 1;
}

/** @param array<mixed> $items */
function unknownKeyWritten(array $items, string $key): bool
{
    $some = &$items['key'];
    $some = 1;
    change($items[$key]);

    return $some === 1;
}

/** @param array<mixed> $items */
function assigned(array $items, string $key): bool
{
    $some = &$items[$key];
    $some = 1;
    $items['key'] = 5;

    return $some === 1;
}

/** @param array<mixed> $items */
function throughAnother(array $items, string $key): bool
{
    $some = &$items[$key];
    $other = &$items['key'];
    $some = 1;
    $other = 5;

    return $some === 1;
}

function ofProperty(Box $box, string $key): bool
{
    $some = &$box->items[$key];
    $some = 1;
    change($box->items['key']);

    return $some === 1;
}

/** @param array<mixed> $items */
function sameKey(array $items): bool
{
    $some = &$items['key'];
    $some = 1;
    change($items['key']);

    return $some === 1;
}

/** @param array<mixed> $items */
function anotherKey(array $items): bool
{
    $some = &$items['key'];
    $some = 1;
    change($items['other']);

    return $some === 1;
}

/** @param array<string, array<mixed>> $rows */
function anotherKeyWithin(array $rows, string $key): bool
{
    $some = &$rows[$key]['key'];
    $some = 1;
    $rows['row']['other'] = 5;

    return $some === 1;
}

/** @param array<mixed> $rows */
function throughOuter(array $rows): bool
{
    $some = &$rows['row']['key'];
    $row = &$rows['row'];
    $some = 1;
    $row['key'] = 5;

    return $some === 1;
}

/** @param array<string, array<mixed>> $rows */
function throughOuterOfUnknownKey(array $rows, string $key): bool
{
    $some = &$rows['row']['key'];
    $row = &$rows[$key];
    $some = 1;
    change($row['key']);

    return $some === 1;
}
