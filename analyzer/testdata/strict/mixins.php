<?php

namespace App\Strict;

/**
 * @template TValue
 *
 * @mixin TValue
 */
final class Forwarding
{
    /** @param list<mixed> $parameters */
    public function __call(string $method, array $parameters): mixed
    {
        return null;
    }
}

/**
 * @template TValue
 */
final class Holding
{
    /** @var Forwarding<TValue> */
    public Forwarding $each;

    /** @param Forwarding<TValue> $each */
    public function __construct(Forwarding $each)
    {
        $this->each = $each;
    }

    public function forwarded(): string
    {
        return $this->each->name();
    }
}
