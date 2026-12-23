<?php

namespace Enumstrings;

final class P
{
}

class It
{
    /**
     * @template I
     * @param class-string<I> $class
     */
    public function a($class): P
    {
        if (is_subclass_of($class, \BackedEnum::class)) {
            return $class;
        }
        return new P();
    }

    /**
     * @template I
     * @param class-string<I> $class
     */
    public function b($class): P
    {
        if (is_subclass_of($class, \BackedEnum::class)) {
            return $class::from(1);
        }
        return new P();
    }

    /**
     * @template I
     * @param class-string<I> $class
     */
    public function c($class): P
    {
        if (is_subclass_of($class, \BackedEnum::class)) {
            return (fn ($v) => $class::from($v))(...[]);
        }
        return new P();
    }
}
