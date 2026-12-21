<?php
namespace Illuminate\Support;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 * @implements \Illuminate\Support\Enumerable<TKey, TValue>
 */
class Collection implements Enumerable
{
    /** @return \ArrayIterator<TKey, TValue> */
    public function getIterator(): \ArrayIterator
    {
        return new \ArrayIterator([]);
    }
}
