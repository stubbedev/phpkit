<?php

namespace Unresolvedstatic;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
class Coll
{
    /** @param iterable<TKey, TValue>|null $items */
    public function __construct(public readonly ?iterable $items = [])
    {
    }

    /** @return static<TKey, TValue> */
    public static function fromJson(string $json)
    {
        return new static(json_decode($json, true));
    }

    /** @return static<array-key, mixed> */
    public static function fromItems(mixed $items)
    {
        return new static($items);
    }
}
