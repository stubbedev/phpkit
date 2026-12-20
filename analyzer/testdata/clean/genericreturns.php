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

    /**
     * @param Bag<TKey, TValue> $other
     * @return Bag<int, TValue>
     */
    public function rekeyed(Bag $other): Bag
    {
        $this->intKeyed($other);
        return $other;
    }

    /** @param Bag<int, TValue> $other */
    public function intKeyed(Bag $other): void
    {
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 * @param Bag<TKey, TValue> $bag
 * @return Bag<string, TValue>
 */
function stringKeyed(Bag $bag): Bag
{
    return $bag;
}
