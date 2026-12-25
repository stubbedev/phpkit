<?php

namespace PsalmStrict\TemplateKeys;

use Closure;
use Generator;
use IteratorAggregate;
use Traversable;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 *
 * @implements IteratorAggregate<TKey, TValue>
 */
final class Items implements IteratorAggregate
{
    /** @param array<TKey, TValue>|(Closure(): Generator<TKey, TValue>) $items */
    public function __construct(private array|Closure $items)
    {
    }

    /** @return Items<int, TValue> */
    public function values(): Items
    {
        return new Items(array_values($this->all()));
    }

    /** @return array<TKey, TValue> */
    public function all(): array
    {
        return $this->items instanceof Closure ? iterator_to_array(($this->items)()) : $this->items;
    }

    /** @return Traversable<TKey, TValue> */
    #[\Override]
    public function getIterator(): Traversable
    {
        yield from $this->all();
    }

    /** @return Traversable<array-key, TValue> */
    public function anyKeys(): Traversable
    {
        yield from $this->all();
    }

    /** @return Traversable<TKey, TValue> */
    public function sameKeys(): Traversable
    {
        return $this->anyKeys();
    }

    /** @return Items<TKey, TValue> */
    public function keyed(): Items
    {
        return $this->values();
    }

    /**
     * @template TOther of array-key
     *
     * @param array<TOther, TValue> $others
     *
     * @return Items<TKey|TOther, TValue>
     */
    public function with(array $others): Items
    {
        return (new Items(function () use ($others) {
            yield from $this->all();
            yield from $others;
        }))->values();
    }

    /** @return Items<TKey, TValue> */
    public function copied(): Items
    {
        return new Items(function () {
            yield from $this->all();
        });
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Page
{
    /** @param Items<TKey, TValue> $items */
    public function __construct(public Items $items)
    {
    }

    public function renumber(): void
    {
        $this->items = $this->items->values();
    }

    /** @param Items<TKey, TValue> $items */
    public function replace(Items $items): void
    {
        $this->items = $items;
    }
}
