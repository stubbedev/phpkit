<?php

namespace App\TemplateKeyReturns;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
class Bag
{
    /**
     * @template TOther
     * @param TOther $other
     * @return static<TKey, TOther>
     */
    public function other($other)
    {
        return $this;
    }

    /** @return static<TKey, int> */
    public function ints()
    {
        return $this;
    }
}
