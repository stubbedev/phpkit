<?php

namespace StaticGeneric;

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public mixed $value)
    {
    }

    /** @return static<T> */
    public function self(): static
    {
        return $this;
    }

    /** @return static<int> */
    public function fresh(): static
    {
        return new static(1);
    }

    /** @return static<T> */
    public function plain(): static
    {
        return new static($this->value);
    }

    /** @return static */
    public function bare(): static
    {
        return $this;
    }

    /**
     * @param static<T> $other
     * @return static<T>
     */
    public function other(self $other): static
    {
        return $other;
    }
}

/** @template T */
class Crate
{
    /** @param T $value */
    public function __construct(public mixed $value)
    {
    }

    /** @return static */
    public function bare(): static
    {
        return $this;
    }

    /** @return static<T> */
    public function viaBare(): static
    {
        return $this->bare();
    }

    /** @return static<T> */
    public function viaVar(): static
    {
        $fresh = new static($this->value);
        $self = $this;
        return rand(0, 1) === 1 ? $fresh : $self;
    }

    /** @return static<T>|null */
    public function maybe(): ?static
    {
        return rand(0, 1) === 1 ? $this : null;
    }
}

/** @template T */
final class Sealed
{
    /** @return static<T> */
    public function self(): static
    {
        return $this;
    }
}
