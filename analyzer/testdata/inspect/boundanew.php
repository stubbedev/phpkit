<?php

namespace Inspect\BoundAnew;

/**
 * @param list<non-empty-list<string>> $names
 * @param list<int> $values
 */
function nested(array $names, array $values): array
{
    $rows = [];
    foreach ($values as $value) {
        $row = [];
        foreach ($names as $name) {
            $at = &$row;
            foreach ($name as $part) {
                $at[$part] ??= [];
                $at = &$at[$part];
            }
            $at = $value;
        }
        $rows[] = $row;
    }

    return $rows;
}

function eitherOf(bool $left): array
{
    $sides = ['left' => 1, 'right' => 'r'];
    $count = 0;
    foreach ([1, 2] as $step) {
        $at = &$count;
        $at = $step;
        $at = &$sides['left'];
        $count = 2.5;
        if ($left) {
            $at = &$sides['right'];
        }
        $copy = $sides;
        $copy['left'] = 3;
    }

    return [$sides, $count];
}

function writtenThroughCopies(int $number, string $text): array
{
    $items = [1, 2];
    foreach ([$number, $text] as $given) {
        foreach ([1, 2] as $_) {
            $copy = $items;
            $copy[1] = 99;
        }
        $given = &$items[1];
    }

    return $items;
}
