<?php

namespace GenericReturns;

/**
 * @template TKey of array-key
 * @template TValue
 */
class Bag
{
    /** @return Bag<string, TValue> */
    public function keyedByString(): Bag
    {
        return $this;
    }

    /** @return Bag<TKey, int> */
    public function ofInts(): Bag
    {
        $self = $this;
        return $self;
    }

    /**
     * @param static<TKey, TValue> $other
     * @return Bag<int, TValue>
     */
    public function lateStatic(Bag $other): Bag
    {
        return $other;
    }
}
