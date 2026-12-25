<?php

namespace App\ThisArguments;

/**
 * @template T of bool
 * @template-covariant C
 */
class Switched
{
    /** @var T */
    public $on;

    /** @param T $on */
    public function __construct($on)
    {
        $this->on = $on;
    }

    /** @return self<true, C> */
    public function on()
    {
        return $this;
    }

    /** @return Switched<true, C> */
    public function held(): self
    {
        $same = $this;

        return $same;
    }

    /** @return self<T, C> */
    public function same()
    {
        return $this;
    }

    /** @return self<bool, mixed> */
    public function widest()
    {
        return $this;
    }

    /**
     * @template S of bool
     * @param S $on
     * @return self<S, C>
     * @phpstan-self-out self<S, C>
     */
    public function turned($on)
    {
        return $this;
    }
}

/** @extends Switched<false, int> */
final class Off extends Switched
{
    /** @return Switched<true, int> */
    public function wrong()
    {
        return $this;
    }

    /** @return Switched<false, int> */
    public function right()
    {
        return $this;
    }
}
