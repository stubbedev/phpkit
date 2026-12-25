<?php

declare(strict_types=1);

namespace PsalmStrict\ListKeys;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Items
{
    /** @param array<TKey, TValue> $items */
    public function __construct(private array $items) {}

    /** @param array<TKey, TValue> $items */
    public function replace(array $items): void
    {
        $this->items = $items;
    }

    /** @param iterable<TKey, list<TValue>> $items */
    public function nested(iterable $items): int
    {
        return iterator_count(new \ArrayIterator(is_array($items) ? $items : iterator_to_array($items)));
    }

    /**
     * @param list<TValue> $list
     * @param non-empty-list<TValue> $filled
     */
    public function lists(array $list, array $filled): void
    {
        $this->replace($list);
        $this->replace($filled);
        $this->replace(array_values($this->items));
        $this->replace($this->items);
        $this->replace([]);
        $this->nested(array_map(static fn (mixed $item): array => [$item], $this->items));
        $this->nested([$list]);
    }

    /** @param array<TKey, list<TValue>> $grouped */
    public function grouped(array $grouped): int
    {
        return $this->nested($grouped);
    }
}

/**
 * @template TKey of array-key
 *
 * @param array<TKey, string> $items
 *
 * @return TKey|null
 */
function firstKey(array $items): int|string|null
{
    return array_key_first($items);
}

/** @param list<string> $names */
function inferred(array $names): int|string|null
{
    return (new Items($names))->grouped([$names]) + (int) firstKey($names);
}
