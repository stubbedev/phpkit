<?php

namespace Issues\StaticThis;

class Open
{
    /** @return static */
    public function copy()
    {
        return $this;
    }

    public function native(): static
    {
        return $this;
    }

    /** @return $this */
    public function mine()
    {
        return $this;
    }

    /** @return $this */
    public function viaCopy()
    {
        return $this->copy();
    }

    /** @return $this */
    public function viaNative()
    {
        return $this->native();
    }

    /** @return $this */
    public function viaMine()
    {
        return $this->mine();
    }

    /** @return static */
    public function chained()
    {
        return $this->mine()->copy();
    }
}

final class Closed
{
    /** @return static */
    public function copy()
    {
        return $this;
    }

    /** @return $this */
    public function viaCopy()
    {
        return $this->copy();
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
class Pairs
{
    /** @return static<array-key, mixed> */
    public function widened()
    {
        return $this->copy();
    }

    /** @return static<TKey, TValue> */
    public function spelled()
    {
        return $this->copy();
    }

    /** @return static<array-key, mixed> */
    public function made()
    {
        return static::make();
    }

    /** @return static */
    public function bare()
    {
        return static::make();
    }

    /** @return Pairs<array-key, mixed> */
    public function named()
    {
        return $this->copy();
    }

    /** @return static */
    public function copy()
    {
        return $this;
    }

    /** @return static */
    public static function make()
    {
        throw new \LogicException();
    }
}
