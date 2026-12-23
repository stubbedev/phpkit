<?php

namespace Staticarguments;

/**
 * @template TKey of array-key
 *
 * @template-covariant TValue
 */
class Col
{
    /** @param iterable<TKey, TValue> $i */
    final public function __construct(iterable $i = [])
    {
    }

    /**
     * @template M
     * @param callable(TValue, TKey): M $f
     * @return static<TKey, M>
     */
    public function map(callable $f)
    {
        throw new \Exception();
    }

    /** @return static<int, mixed> */
    public function collapse()
    {
        throw new \Exception();
    }

    /** @return static<int, TValue> */
    public function values()
    {
        throw new \Exception();
    }

    /**
     * @template FK of array-key
     * @template FV
     * @param callable(TValue, TKey): (Col<FK, FV>|array<FK, FV>) $f
     * @return static<FK, FV>
     */
    public function flatMap(callable $f)
    {
        return $this->map($f)->collapse();
    }

    /**
     * @template FK of array-key
     * @template FV
     * @param callable(TValue, TKey): (Col<FK, FV>|array<FK, FV>) $f
     * @return static<FK, FV>
     */
    public function flatMap2(callable $f)
    {
        return $this->collapse();
    }

    /**
     * @template FV
     * @param FV $f
     * @return static<TKey, FV>
     */
    public function f3($f)
    {
        return $this->values();
    }

    /**
     * @template FV
     * @param FV $f
     * @return static<int, FV>
     */
    public function f4($f)
    {
        return $this->collapse();
    }
}

class Sub extends Col
{
}
