<?php

declare(strict_types=1);

namespace SharedItems;

function replacedByWalk(int $first, string $second): bool
{
    $items = [$first, $second];
    foreach ($items as &$item) {
    }
    $found = false;
    foreach ($items as $item) {
        if (is_bool($item)) {
            $found = true;
        }
        $items = [];
        $item = true;
    }

    return $found;
}

/** @param list<int> $numbers */
function replacedInList(array $numbers): bool
{
    $last = 0;
    $numbers[] = &$last;
    $found = false;
    foreach ($numbers as $number) {
        if (is_string($number)) {
            $found = true;
        }
        $numbers = [];
        $last = 'x';
    }

    return $found;
}

/** @param list<int> $numbers */
function replacedAlone(array $numbers): int
{
    $sum = 0;
    foreach ($numbers as $number) {
        $sum += $number;
        $numbers = [];
    }

    return $sum;
}
