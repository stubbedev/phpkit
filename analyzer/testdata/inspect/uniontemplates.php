<?php

namespace UnionTemplates;

class Item
{
}

/**
 * @template K of array-key = array-key
 * @template V
 * @param array<K, V>|V|null $value
 * @return list<V>
 */
function items($value): array
{
    return [];
}

/**
 * @template K of array-key = array-key
 * @template V
 * @param array<K, V>|V|null $value
 * @return ($value is null ? 'null' : ($value is array ? 'array' : 'other'))
 */
function kind($value): string
{
    return 'null';
}

/**
 * @template R
 * @template V = never
 * @param R $reason
 * @return array{V, R}
 */
function rejected($reason): array
{
    throw new \Exception();
}

/**
 * @template T
 * @param iterable<array-key, T>|T $either
 * @param T $any
 * @param iterable<int, string> $iterable
 */
function inferred($either, $any, mixed $mixed, $iterable, ?Item $item, callable $callback): void
{
    $items = [items($either), items($any), items($mixed), items($iterable), items($item)];
    $kinds = [kind($either), kind($any), kind($mixed), kind($iterable), kind($item), kind($callback)];
    $defaulted = rejected(1);
}
