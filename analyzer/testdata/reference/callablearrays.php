<?php

namespace Callablearrays;

class It
{
    /**
     * @template TK of array-key
     * @template TV
     * @param  array<TK, TV>|(callable&array<mixed>)  $source
     * @return \Traversable<TK, TV>
     */
    protected function a($source)
    {
        return new \ArrayIterator($source);
    }

    /**
     * @template TK of array-key
     * @template TV
     * @param  array<TK, TV>|array<int, mixed>  $source
     * @return \Traversable<TK, TV>
     */
    protected function b($source)
    {
        return new \ArrayIterator($source);
    }

    /**
     * @template TK of array-key
     * @param \Traversable<TK|array-key, mixed> $x
     * @return \Traversable<TK, mixed>
     */
    protected function c($x)
    {
        return $x;
    }

    /**
     * @template TK of array-key
     * @template TV
     * @param \Traversable<TK, mixed> $x
     * @return \Traversable<TK, TV>
     */
    protected function d($x)
    {
        return $x;
    }

    /**
     * @template TK of array-key
     * @param \Traversable<array-key, mixed> $x
     * @return \Traversable<TK, mixed>
     */
    protected function e($x)
    {
        return $x;
    }

    /**
     * @template TK of array-key
     * @template TV
     * @param  array<TK, TV>|(callable(): int) $source
     * @return \Traversable<TK, TV>
     */
    protected function f($source)
    {
        if (is_array($source)) {
            return new \ArrayIterator($source);
        }
        throw new \Exception();
    }
}
