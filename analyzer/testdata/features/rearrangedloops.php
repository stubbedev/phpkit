<?php

namespace Features\RearrangedLoops;

use function PHPStan\dumpType;

final class Held
{
    /** @var array<int|string> */
    public array $items = [1, 'x'];

    public function add(): void
    {
        $this->items[] = 'x';
    }
}

/** @param array<int|string> $items */
function appended(array $items): void
{
    foreach ($items as $item) {
        if (!is_int($item)) {
            return;
        }
        $items[] = 'x';
    }
    dumpType($items);
}

/** @param array<int|string> $items */
function writtenBefore(array $items): void
{
    foreach ($items as $at => $item) {
        if (!is_int($item)) {
            return;
        }
        $items[$at - 1] = 'x';
    }
    dumpType($items);
}

/** @param array<int|string> $items */
function settled(array $items): void
{
    foreach ($items as $at => $item) {
        if (!is_int($item)) {
            $items[$at] = 1;
        }
    }
    dumpType($items);
}

/** @param array<int|string> $items */
function onlyTested(array $items): void
{
    foreach ($items as $item) {
        if (!is_int($item)) {
            return;
        }
    }
    dumpType($items);
}

/** @param array<int|string> $items */
function reached(array $items): void
{
    foreach ($items as &$item) {
        if (!is_int($item)) {
            return;
        }
        if (count($items) < 5) {
            $items[] = 'x';
        }
    }
    unset($item);
    dumpType($items);
}

function addedByMethod(Held $held): void
{
    foreach ($held->items as $item) {
        if (!is_int($item)) {
            return;
        }
        $held->add();
    }
    dumpType($held->items);
}
