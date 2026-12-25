<?php

namespace UnsignedCallables;

/**
 * @template T
 */
class Box
{
    /** @param callable(T): T $change */
    public function change(callable $change): void
    {
    }

    public function changed(callable $change, \Closure $closure): void
    {
        $this->change($change);
        $this->change($closure);
    }
}

/**
 * @param Box<int> $box
 * @param array<int> $numbers
 */
function given(Box $box, array $numbers, callable $callable, \Closure $closure): void
{
    $box->change($callable);
    usort($numbers, $callable);
    array_reduce($numbers, $closure, 0);
    array_map($callable, $numbers);
    array_walk($numbers, $callable);
}

/**
 * @template T
 *
 * @param T $value
 * @param callable(T): mixed $callback
 */
function called(mixed $value, callable $callback): void
{
    $callback($value);
}

function calls(callable $callback): void
{
    called(1, $callback);
}
