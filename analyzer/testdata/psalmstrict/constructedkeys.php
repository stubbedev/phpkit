<?php

declare(strict_types=1);

/**
 * @template TKey of array-key
 * @template TItem
 */
final class KeyedItems
{
    /** @param array<TKey, TItem> $items */
    public function __construct(public readonly array $items)
    {
    }

    /** @return TKey|null */
    public function firstKey(): int|string|null
    {
        return array_key_first($this->items);
    }

    /** @return self<int, TKey> */
    public function keys(): self
    {
        return $this;
    }
}

final class ConstructedKeys
{
    /**
     * @param array<string> $words
     * @return KeyedItems<int, string>
     */
    public function constructed(array $words): KeyedItems
    {
        return new KeyedItems($words);
    }

    /**
     * @param array<string> $words
     * @return KeyedItems<int, string>
     */
    public function held(array $words): KeyedItems
    {
        $items = new KeyedItems($words);

        return $items;
    }

    /**
     * @param array<string> $words
     * @return KeyedItems<array-key, string>
     */
    public function anyKey(array $words): KeyedItems
    {
        return new KeyedItems($words);
    }

    /**
     * @param list<string> $words
     * @return KeyedItems<int, string>
     */
    public function listed(array $words): KeyedItems
    {
        return new KeyedItems($words);
    }

    /**
     * @param array<mixed> $items
     * @return KeyedItems<int, string>
     */
    public function unknown(array $items): KeyedItems
    {
        return new KeyedItems($items);
    }

    /**
     * @param KeyedItems<array-key, string> $items
     * @return KeyedItems<int, string>
     */
    public function handedOn(KeyedItems $items): KeyedItems
    {
        return $items;
    }
}
