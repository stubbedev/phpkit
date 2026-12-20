<?php

namespace StaticGenericKept;

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public mixed $value)
    {
    }

    /** @return static<T> */
    public function copy(): static
    {
        return new static($this->value);
    }

    /** @return static<T> */
    public function chained(): static
    {
        return $this->copy();
    }

    /** @return static<T> */
    public function cloned(): static
    {
        return clone $this;
    }

    /** @return static<T> */
    public function viaOther(): static
    {
        $other = $this->copy();
        return $other->copy();
    }

    /** @return static<T> */
    public function viaStatic(): static
    {
        return static::make($this->value);
    }

    /**
     * @template U
     * @param U $value
     * @return static<U>
     */
    public static function make(mixed $value): static
    {
        return new static($value);
    }

    /** @return static<T> */
    public function narrowed(object $o): static
    {
        if ($o instanceof static) {
            return $o;
        }
        return $this->copy();
    }

    /** @return static<T> */
    public function fluent(): static
    {
        return $this->copy()->copy();
    }
}
