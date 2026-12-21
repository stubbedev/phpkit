<?php

namespace StaticNew;

/** @template T */
class Box
{
    /** @param T $v */
    public function set($v): void
    {
    }

    /** @return static<int> */
    public static function unbound(): static
    {
        $b = new static();
        $b->set(1);
        return $b;
    }

    /** @return Box<int> */
    public static function toExact(): Box
    {
        return new static();
    }
}

/**
 * @template T of int
 * @template U = string
 */
class Bounded
{
    /** @return static<int, string> */
    public static function bounds(): static
    {
        return new static();
    }

    /** @return static<1, string> */
    public static function narrower(): static
    {
        return new static();
    }
}

/** @template T */
class Typed
{
    /** @param T $value */
    public function __construct(public $value)
    {
    }

    /** @return static<int> */
    public static function bound(): static
    {
        return new static(1);
    }

    /** @return static<string> */
    public static function mismatched(): static
    {
        return new static(1);
    }
}

/** @template T */
class Untyped
{
    public function __construct(public int $count)
    {
    }

    /** @return static<int> */
    public static function unbound(): static
    {
        return new static(1);
    }
}
