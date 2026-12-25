<?php

namespace OpenArguments;

/** @template T */
abstract class Option
{
}

/** @extends Option<mixed> */
final class None extends Option
{
}

/**
 * @template T
 * @extends Option<T>
 */
final class Some extends Option
{
    /** @param T $value */
    public function __construct(private $value)
    {
    }

    /** @param T $other */
    public function is($other): bool
    {
        return $this->value === $other;
    }

    /** @return T */
    public function get()
    {
        return $this->value;
    }
}

/**
 * @template S
 * @param S $given
 * @param S|null $value
 * @return Option<S>
 */
function open($given, $value, bool $none)
{
    if ($none) {
        return new None();
    }

    return new Some($value);
}

/** @return Option<int> */
function known(?int $value)
{
    return new Some($value);
}

/** @return Option<int> */
function other(string $value)
{
    return new Some($value);
}

/**
 * @template S
 * @param S $given
 * @param S|null $value
 * @return Option<S>
 */
function held($given, $value)
{
    $some = new Some($value);

    return $some;
}

/**
 * @template S
 * @param \ArrayAccess<int, S> $items
 * @return Option<S>
 */
function item(\ArrayAccess $items)
{
    return new Some($items[0]);
}
