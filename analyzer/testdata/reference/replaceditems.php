<?php

namespace ReplacedItems;

class Node
{
    public int $n = 1;
}
class Leaf extends Node
{
    /** @var list<Leaf> */
    public array $leaves = [];

    public function own(): void
    {
        foreach ($this->leaves as &$leaf) {
            $leaf = new Node();
        }
    }
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function doubled(array $xs): array
{
    foreach ($xs as &$x) {
        $x *= 2;
    }

    return $xs;
}

/**
 * @param array<string, int> $xs
 * @return array<string, string>
 */
function texts(array $xs): array
{
    foreach ($xs as $k => &$x) {
        $x = $k . $x;
    }
    unset($x);

    return $xs;
}

/**
 * @param array{a: int, b: string} $xs
 * @return array{a: string, b: string}
 */
function shape(array $xs): array
{
    foreach ($xs as &$x) {
        $x = (string) $x;
    }

    return $xs;
}

/**
 * @param list<list<int>> $rows
 * @return list<list<string>>
 */
function nested(array $rows): array
{
    foreach ($rows as &$row) {
        foreach ($row as &$cell) {
            $cell = (string) $cell;
        }
        unset($cell);
    }

    return $rows;
}

/**
 * @param list<list<int>> $rows
 * @return list<non-empty-list<int>>
 */
function grown(array $rows): array
{
    foreach ($rows as &$row) {
        $row[] = 1;
    }

    return $rows;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function lastOne(array $xs): array
{
    foreach ($xs as &$x) {
        $x++;
    }
    $x = 'text';

    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function reused(array $xs): array
{
    foreach ($xs as &$x) {
        $x++;
    }
    unset($x);
    $x = 'text';

    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int|string>
 */
function some(array $xs): array
{
    foreach ($xs as &$x) {
        if ($x > 3) {
            $x = 'big';
            continue;
        }
        if ($x < 0) {
            $x = 'small';
            break;
        }
    }

    return $xs;
}

/** @param list<int> $xs */
function item(array $xs): int
{
    $n = 0;
    foreach ($xs as &$x) {
        $x = 'a';
        $n += strlen($x) + count($xs);
    }

    return $n;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function appended(array $xs): array
{
    foreach ($xs as &$x) {
        if (count($xs) < 9) {
            $xs[] = 'z';
        }
        $x = 1;
    }

    return $xs;
}

/**
 * @param array<string, int> $xs
 * @return array<string, int>
 */
function added(array $xs): array
{
    foreach ($xs as &$x) {
        $x = 1;
        $xs['new'] = 'z';
    }

    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<string>
 */
function rebound(array $xs): array
{
    foreach ($xs as &$x) {
        unset($x);
        $x = 'a';
    }

    return $xs;
}

/**
 * @param list<int> $xs
 * @param list<int> $ys
 * @return list<string>
 */
function elsewhere(array $xs, array $ys): array
{
    foreach ($xs as &$x) {
        $x = &$ys[0];
        $x = 'a';
    }

    return $xs;
}

/**
 * @param array{a: int, b?: int} $xs
 * @return array{a: string, b?: string}
 */
function optional(array $xs): array
{
    foreach ($xs as &$x) {
        $x = 'v' . $x;
    }

    return $xs;
}

/** @param list<int> $xs */
function changed(array &$xs): void
{
    $xs[] = 5;
}

/**
 * @param array<int, int|string> $xs
 * @return array<int, string>
 */
function passedOn(array $xs): array
{
    foreach ($xs as &$x) {
        if (is_int($x)) {
            $x = 'n' . $x;
        }
    }

    return $xs;
}

/** @param array<int, int|string> $xs */
function closed(array $xs): int
{
    foreach ($xs as &$x) {
        $f = function () use (&$x): void {
            $x = null;
        };
        $f();
    }

    return count(array_map(fn (int|string $v): string => (string) $v, $xs));
}

/**
 * @param array<string, int|string> $xs
 * @return array<string, int>
 */
function addedSameType(array $xs): array
{
    foreach ($xs as &$x) {
        $x = 1;
        $xs['new'] = 'z';
    }

    return $xs;
}

class Holder
{
    /** @var array<string, int|string> */
    public array $items = [];

    /** @return array<string, int> */
    public function all(): array
    {
        foreach ($this->items as &$x) {
            $x = 1;
        }

        return $this->items;
    }
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function appendedThenLeft(array $xs): array
{
    foreach ($xs as &$x) {
        $xs[] = 'z';
        $x = 1;
        break;
    }

    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function appendedUnreplaced(array $xs): array
{
    foreach ($xs as &$x) {
        if (count($xs) < 9) {
            $xs[] = 'z';
            continue;
        }
        $x = 1;
    }

    return $xs;
}
