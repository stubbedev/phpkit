<?php

namespace Checks\InArray;

/**
 * @param list<int> $numbers
 * @param non-empty-list<int> $filled
 * @param array<int, 1|2> $small
 * @param list<int>|list<string> $either
 * @param list<callable> $callables
 * @param list<list<int>> $nested
 * @return list<bool>
 */
function members(array $numbers, array $filled, array $small, array $either, array $callables, array $nested, string $text, ?int $maybe, callable $callable): array
{
    return [
        in_array('a', $numbers, true),
        in_array($text, $numbers, true),
        in_array(null, $numbers, true),
        in_array($maybe, $numbers, true),
        in_array('a', $filled, true),
        in_array(3, $small, true),
        in_array(1, $small, true),
        in_array($text, $either, true),
        in_array('a', $numbers),
        !in_array(1.5, $numbers, true),
        in_array('strlen', $callables, true),
        in_array([], $nested, true),
        in_array(['a'], $nested, true),
        $callable === 'strlen',
        in_array(needle: $text, haystack: $numbers, strict: true),
        in_array(strict: true, haystack: $numbers, needle: $text),
        in_array($text, strict: true, haystack: $numbers),
    ];
}

/**
 * @param list<int> $numbers
 */
function narrowedByName(array $numbers, int|string $value): int
{
    if (in_array(haystack: $numbers, needle: $value, strict: true)) {
        return $value;
    }
    return 0;
}
