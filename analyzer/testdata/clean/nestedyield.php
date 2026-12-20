<?php

namespace NestedYield;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
class Lazy
{
    public function __construct(callable $source)
    {
    }

    /** @return static */
    protected function passthru(): static
    {
        return $this;
    }

    /**
     * @template TPadValue
     * @param TPadValue $value
     * @return static<int, TValue|TPadValue>
     */
    public function pad(int $size, $value)
    {
        if ($size < 0) {
            return $this->passthru();
        }
        return new static(function () use ($value) {
            yield $value;
        });
    }
}
