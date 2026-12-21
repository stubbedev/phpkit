<?php

namespace StaticGenericPlain;

/** @template T */
class Box
{
    /** @param static<T> $box */
    public function takes($box): void
    {
    }

    /** @param static $other */
    public function passes($other, object $o): void
    {
        $this->takes($other);
        if ($o instanceof static) {
            $this->takes($o);
        }
    }

    /** @return static<T> */
    public function fresh(): static
    {
        return new static();
    }

    /** @return static<int> */
    public static function ints(): static
    {
        return new static();
    }
}
