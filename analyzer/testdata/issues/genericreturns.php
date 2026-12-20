<?php

namespace App\GenericReturns;

/**
 * @template TKey of array-key
 * @template TValue
 */
class Bag
{
    /**
     * @param Bag<TKey, TValue> $other
     * @return Bag<TKey, int>
     */
    public function valuesAsInts(Bag $other): Bag
    {
        return $other;
    }

    /**
     * @param Bag<int|string, int> $other
     * @return Bag<int, int>
     */
    public function plainUnionKey(Bag $other): Bag
    {
        return $other;
    }
}
