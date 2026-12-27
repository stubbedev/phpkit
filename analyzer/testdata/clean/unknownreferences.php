<?php

namespace Clean\UnknownReferences;

final class Box
{
    public mixed $value = null;
    public int|string $typed = 1;
    public static mixed $shared = null;
    /** @var array<string, mixed> */
    public array $items = [];
}

function maybeProperty(callable $callable, Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = 1;
    $callable($box->value);

    return $some === 1;
}

function maybeTypedProperty(callable $callable, Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->typed;
    }
    $some = 1;
    $callable($box->typed);

    return $some === 1;
}

function maybeItemOfAProperty(callable $callable, Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->items['key'];
    }
    $some = 1;
    $callable($box->items['key']);

    return $some === 1;
}

/** @param array<string, mixed> $items */
function maybeItem(callable $callable, array $items, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$items['key'];
    }
    $some = 1;
    $callable($items['key']);

    return $some === 1;
}

function maybeItemOfTheWhole(callable $callable, mixed $items, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$items['key'];
    }
    $some = 1;
    $callable($items);

    return $some === 1;
}

function maybeVariable(callable $callable, int $number, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$number;
    }
    $some = 1;
    $callable($number);

    return $some === 1;
}

function property(callable $callable, Box $box): bool
{
    $some = &$box->value;
    $some = 1;
    $callable($box->value);

    return $some === 1;
}

/** @param array<string, mixed> $items */
function item(callable $callable, array $items): bool
{
    $some = &$items['key'];
    $some = 1;
    $callable($items['key']);

    return $some === 1;
}

function variable(callable $callable): bool
{
    $number = 0;
    $some = &$number;
    $some = 1;
    $callable($number);

    return $some === 1;
}

function throughAProperty(callable $callable, Box $box): bool
{
    $some = &$box->value;
    $some = 1;
    $callable($some);

    return $box->value === 1;
}

/** @param array<string, mixed> $items */
function throughAnItem(callable $callable, array $items): bool
{
    $some = &$items['key'];
    $some = 1;
    $callable($some);

    return $items['key'] === 1;
}

function throughAVariable(callable $callable): bool
{
    $number = 0;
    $some = &$number;
    $some = 1;
    $callable($some);

    return $number === 1;
}

function spreadItem(callable $callable): bool
{
    $number = 1;
    $list = [&$number];
    $callable(...$list);

    return $number === 1;
}

function storedInAProperty(callable $callable, Box $box): bool
{
    $number = 1;
    $callable($number);
    $box->value = $number;

    return $box->value === 1;
}

function storedInATypedProperty(callable $callable, Box $box): bool
{
    $number = 1;
    $callable($number);
    $box->typed = $number;

    return $box->typed === 1;
}

function storedInAStaticProperty(callable $callable): bool
{
    $number = 1;
    $callable($number);
    Box::$shared = $number;

    return Box::$shared === 1;
}

function storedInAnItem(callable $callable): bool
{
    $number = 1;
    $callable($number);
    $items = ['key' => $number];

    return $items['key'] === 1;
}

function added(callable $callable): bool
{
    $number = 1;
    $callable($number);
    $number += 1;

    return $number === 2;
}

function stepped(callable $callable): bool
{
    $number = 1;
    $callable($number);
    $number++;

    return $number === 2;
}

function chosen(callable $callable, bool $flag): bool
{
    $number = 1;
    $callable($number);
    $either = $flag ? $number : 1;

    return $either === 1;
}

function assignedThroughAProperty(callable $callable, Box $box): bool
{
    $number = 1;
    $callable($number);
    $some = &$box->value;
    $some = 1;
    $some = $number;

    return $box->value === 1;
}

/** @param array<int, int> $items */
function underAnotherKey(callable $callable, array $items, int $key): bool
{
    if ($items[$key] !== 1) {
        return false;
    }
    $callable($key);

    return $items[$key] === 1;
}

/** @param array{number: int, text: string} $items */
function underAnotherKeyOfAShape(callable $callable, array $items): bool
{
    $key = 'number';
    $callable($key);

    return is_int($items[$key]);
}
