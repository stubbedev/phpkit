<?php

namespace Checks\FailingCalls;

/**
 * @param array{'a', 1?: 'b'} $optional
 * @param array{'a', 'b'}|array{'c'} $either
 * @param list<int> $list
 * @param non-empty-list<int> $filled
 * @param array{x: 1, ...<string, int>} $open
 * @param int<min, -1> $negative
 * @return array<mixed>
 */
function called(array $optional, array $either, array $list, array $filled, array $open, int $negative, int $number): array
{
    return [
        array_combine(['a'], [1, 2]),
        array_combine([], ['x' => 1]),
        array_combine(values: [1], keys: ['a', 'b']),
        array_combine($optional, [1, 2, 3]),
        array_combine($either, [1, 2, 3]),
        array_combine(['a', 'b', 'c'], $optional),
        array_combine([], $filled),
        array_combine($filled, []),
        array_combine(['a', 'b'], [1, 2]),
        array_combine([], []),
        array_combine($optional, [1]),
        array_combine($either, [1]),
        array_combine($list, [1]),
        array_combine(['a', 'b'], $filled),
        array_combine([], $open),
        array_combine(...[['a'], [1, 2]]),
        array_fill(0, -1, 'a'),
        array_fill(0, $negative, 'a'),
        array_fill(0, 0, 'a'),
        array_fill(0, $number, 'a'),
        str_repeat('a', -1),
        str_repeat('a', $negative),
        str_repeat('a', 0),
        str_repeat('a', $number),
    ];
}
