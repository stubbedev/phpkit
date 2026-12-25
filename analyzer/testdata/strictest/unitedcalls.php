<?php

namespace App\UnitedCalls;

final class Doubled
{
    public function __invoke(int $value): int
    {
        return $value * 2;
    }
}

/**
 * @param (\Closure(int): int)|(\Closure(string): int) $either
 * @param (\Closure(int): int)|Doubled $same
 */
function each(\Closure $either, \Closure|Doubled $same, float $value): int
{
    return $either($value) + $same($value) + $either(5) + $either('5') + $same(5);
}

/** @param (\Closure(int): int)|null $callback */
function perhaps(?\Closure $callback, ?int $value): int
{
    return $callback($value);
}

/** @param (\Closure(int): int)|(\Closure(int, int): int) $callback */
function counted(\Closure $callback): int
{
    return $callback() + $callback(1) + $callback(1, 2) + $callback(1, 2, 3);
}
