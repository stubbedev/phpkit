<?php

namespace App\SpreadKeys;

final class Key
{
}

/**
 * @param iterable<Key, int> $objects
 * @param iterable<int> $unknown
 * @param \Traversable<float, int> $floats
 * @param iterable<int|null, int> $partly
 * @param array<int>|\Generator<Key, int> $either
 * @return list<array<int|string, int>>
 */
function refused(iterable $objects, iterable $unknown, \Traversable $floats, iterable $partly, array|\Generator $either): array
{
    return [[...$objects], [...$unknown], [...$floats], [...$partly], [...$either]];
}

/**
 * @template TKey
 * @param iterable<TKey, int> $values
 * @return array<int|string, int>
 */
function generic(iterable $values): array
{
    return [...$values];
}

/** @param iterable<Key, int> $objects */
function passed(iterable $objects): int
{
    return sum(...$objects) + sum(...[1, 2]);
}

function sum(int ...$values): int
{
    return array_sum($values);
}

/**
 * @template TKey of int|string
 * @param iterable<int, int> $counted
 * @param iterable<string, int> $named
 * @param \Generator<int|string, int> $either
 * @param iterable<TKey, int> $bounded
 * @param array<int> $array
 * @param \ArrayIterator<int, int> $iterator
 * @return list<array<int|string, int>>
 */
function accepted(iterable $counted, iterable $named, \Generator $either, iterable $bounded, array $array, \ArrayIterator $iterator): array
{
    return [[...$counted], [...$named], [...$either], [...$bounded], [...$array], [...$iterator], [...array_values($array)]];
}
