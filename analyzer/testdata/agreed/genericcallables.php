<?php

namespace Agreed\Genericcallables;

/**
 * @template K of array-key
 * @template V
 */
class Items
{
    /** @param array<K, V> $items */
    public function __construct(private array $items)
    {
    }

    /** @return array<K, V> */
    public function all(): array
    {
        return $this->items;
    }

    /**
     * @template M
     * @param callable(V, K): M $callback
     * @return Items<K, M>
     */
    public function map(callable $callback): Items
    {
        throw new \LogicException();
    }

    /**
     * @template MK of array-key
     * @template MV
     * @param iterable<MK, MV> $items
     * @return Items<MK, MV>
     */
    public static function make(iterable $items): Items
    {
        throw new \LogicException();
    }

    /**
     * @template G of array-key
     * @template W
     * @param Items<G, array<int, W>> $grouped
     * @return Items<G, Items<int, W>>
     */
    public function regrouped(Items $grouped): Items
    {
        return $grouped->map($this->make(...));
    }
}

/**
 * @template T
 * @param T $value
 * @return list<T>
 */
function wrap(mixed $value): array
{
    return [$value];
}

/**
 * @param Items<int, string> $words
 * @param Items<string, array<int, float>> $rows
 * @param list<int> $numbers
 */
function mapped(Items $words, Items $rows, array $numbers, float $size): void
{
    \Agreed\shown($words->map(wrap(...)));
    \Agreed\shown($rows->map(Items::make(...)));
    \Agreed\shown((new Items(['x' => $numbers]))->map(Items::make(...)));
    \Agreed\shown(array_map(wrap(...), $numbers));
    $wrap = wrap(...);
    \Agreed\shown($wrap($size));
    \Agreed\shown($words->map($wrap));
}

/** @param callable(int): list<int> $callback */
function takesInts(callable $callback): void
{
}

/** @param callable(int): list<string> $callback */
function takesStrings(callable $callback): void
{
}

function passed(): void
{
    takesInts(wrap(...));
    takesStrings(wrap(...));
}
