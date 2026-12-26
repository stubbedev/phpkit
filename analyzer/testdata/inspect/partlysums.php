<?php

namespace Inspect\PartlySums;

/**
 * @param array<string, string>|false $texts
 * @param array<string, int>|bool $numbers
 * @param array{a: 1}|bool $first
 * @param array{b: 2}|bool $second
 */
function sums(mixed $any, array|false $texts, array|bool $numbers, array|bool $first, array|bool $second, array|int $rows, array|float $other): void
{
    $right = $any + $texts;
    $left = $texts + $any;
    $both = $texts + $numbers;
    $shapes = $first + $second;
    $either = $rows + $other;
    $unknown = $any + $any;
}

/** @param non-empty-array<string, string> $texts */
function arrays(mixed $any, array $texts, array|int $rows): void
{
    $right = $any + $texts;
    $left = $rows + $texts;
}

/** @param array<string, string>|false $texts */
function items(mixed $any, array|false $texts): void
{
    $sum = $any + $texts;
    if (is_array($sum)) {
        foreach ($sum as $item) {
            $value = $item;
        }
    }
}

sums(['a' => 1.5], ['b' => 'text'], ['a' => 1], ['a' => 1], ['b' => 2], ['c'], ['d']);
sums(1.5, false, true, true, true, 2, 1.5);
sums(3, false, false, false, true, 2, 1.5);
arrays(['a' => 1.5], ['b' => 'text'], [7]);
items(['a' => 1.5], ['b' => 'text']);
items(2, false);
