<?php

namespace Inspect\CreatedItems;

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 */
function created(array $items, string $key): array
{
    $some = &$items[$key];

    return [$some, $items];
}

/** @param array{a?: int, b: int} $items */
function createdOptional(array $items): array
{
    $first = &$items['a'];
    $second = &$items['b'];

    return [$first, $second, $items];
}

/** @param 'a'|'z' $key */
function createdWithin(string $key): array
{
    $items = ['a' => ['n' => 1]];
    $some = &$items[$key]['n'];

    return [$some, $items];
}

/** @param array{n: int}|null $items */
function createdInNull(?array $items): array
{
    $some = &$items['n'];

    return [$some, $items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 */
function written(array $items, string $key): array
{
    $some = &$items[$key];
    $some = 3;

    return [$some, $items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 */
function counted(array $items, string $key): array
{
    $some = &$items[$key];
    if ($some === null) {
        $some = 0;
    }
    $some++;

    return [$some, $items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 */
function released(array $items, string $key): array
{
    $some = &$items[$key];
    unset($some);
    $some = 3;

    return [$some, $items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 * @param 'b'|'y' $other
 */
function createdTwice(array $items, string $key, string $other): array
{
    $first = &$items[$key];
    $second = &$items[$other];
    $first = 3;

    return [$second, $items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 * @param 'b'|'y' $other
 */
function clearedMeanwhile(array $items, string $key, string $other, bool $flag): array
{
    $some = &$items[$key];
    if ($flag) {
        $items[$other] = null;
    }
    $some = 3;

    return [$items];
}

/**
 * @param non-empty-array<'a'|'b', int> $items
 * @param 'a'|'z' $key
 */
function tested(array $items, string $key): array
{
    if (!isset($items[$key])) {
        return [];
    }
    $some = &$items[$key];

    return [$some, $items];
}

/** @param non-empty-list<'a'|'z'> $path */
function testedOnTheWay(array $path): array
{
    $tree = [];
    $current = &$tree;
    foreach ($path as $key) {
        if (!isset($current[$key])) {
            $current[$key] = [];
        }
        $current = &$current[$key];
    }

    return [$tree];
}

final class Counts
{
    /** @var array<'a'|'z', int> */
    public array $counts = [];

    /** @param 'a'|'z' $key */
    public function created(string $key): array
    {
        $count = &$this->counts[$key];

        return [$count, $this->counts];
    }

    /** @param 'a'|'z' $key */
    public function written(string $key): array
    {
        $count = &$this->counts[$key];
        $count = 3;

        return [$count, $this->counts];
    }
}

/** @param 'a'|'z' $key */
function heldByAnother(Counts $counts, string $key): array
{
    $all = &$counts->counts;
    $some = &$counts->counts[$key];

    return [$all, $some];
}

/**
 * @param array{a: array{n: int}} $rows
 * @param 'n'|'z' $key
 */
function heldOnTheWay(array $rows, string $key): array
{
    $row = &$rows['a'];
    $some = &$rows['a'][$key];

    return [$row, $some];
}
