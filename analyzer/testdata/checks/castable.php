<?php

namespace Checks\Castable;

final class Text
{
    public function __toString(): string
    {
        return '';
    }
}

/**
 * @template T
 * @param list<\stdClass> $objects
 * @param list<Text> $texts
 * @param list<int|array<int>> $intsOrArrays
 * @param list<object> $plain
 * @param list<\GMP> $numbers
 * @param list<\SimpleXMLElement> $elements
 * @param list<float> $floats
 * @param array<int, array<mixed>|T> $nested
 * @param array{a: list<int>} $left
 * @param array{b: int} $right
 * @param list<callable> $callables
 * @param list<callable-string> $names
 */
function castable(array $objects, array $texts, array $intsOrArrays, array $plain, array $numbers, array $elements, array $floats, array $nested, array $left, array $right, int $flags, array $callables, array $names): void
{
    echo implode(',', $objects);
    echo implode(',', $texts);
    echo implode(',', $intsOrArrays);
    echo implode(',', $plain);
    echo implode(',', $numbers);
    echo join($objects);
    array_diff($texts, $objects);
    array_diff_assoc($left, $right);
    array_combine($objects, $texts);
    array_unique($objects);
    array_unique($objects, SORT_REGULAR);
    array_unique($elements, SORT_NUMERIC);
    sort($objects);
    sort($objects, SORT_STRING | SORT_FLAG_CASE);
    sort($objects, $flags);
    rsort($floats, SORT_NUMERIC);
    sort($nested, $flags);
    echo strtr('x', $objects);
    echo implode(separator: ',', array: $objects);
    echo implode(array: $objects, separator: ',');
    array_combine(values: $texts, keys: $objects);
    array_intersect($texts, arrays: $objects);
    array_fill_keys(value: 1, keys: $objects);
    sort(flags: SORT_STRING, array: $objects);
    echo implode(',', $callables);
    echo implode(',', $names);
    sort($callables, SORT_NUMERIC);
    sort($names, SORT_NUMERIC);
}
