<?php

namespace App\OpaqueTemplatesClean;

/** @template T */
final class Box
{
    /** @param T $value */
    public function __construct(private $value)
    {
    }

    /** @param T $value */
    public function set($value): void
    {
        $this->value = $value;
    }

    /** @return T */
    public function get()
    {
        return $this->value;
    }

    /**
     * @template U of T
     * @param U $value
     */
    public function narrower($value): void
    {
        $this->set($value);
    }

    /** @return static */
    public function copy()
    {
        return new static($this->value);
    }

    /** @param T $value */
    public function forward($value): void
    {
        $this->set($value);
        $this->value = $this->get();
    }
}

final class Caller
{
    /** @param Box<int> $box */
    public function receiver(Box $box): int
    {
        $box->set(1);
        return (new Box(5))->get() + $box->get();
    }
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function identity($value)
{
    return $value;
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function twice($value)
{
    return identity(identity($value));
}

/** @template T super int */
final class Floor
{
    /** @return T */
    public function least()
    {
        return 1;
    }
}

final class FloorUser
{
    /** @param Floor<int|string> $floor */
    public function within(Floor $floor): void
    {
    }

    /** @param list<int|string> $values */
    public function mixed(array $values): void
    {
        $this->mixed(floored('x'));
    }
}

/**
 * @template T super int
 * @param T $value
 * @return list<T>
 */
function floored($value): array
{
    return [$value];
}
