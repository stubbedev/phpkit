<?php

namespace App\UnitedCalls;

final class Doubled
{
    public function __invoke(int $value): int
    {
        return $value * 2;
    }
}

/** @param (\Closure(int): int)|null $callback */
function perhaps(?\Closure $callback, ?int $value, int $known): void
{
    $callback($value);
    $callback($known);
}

/**
 * @param (\Closure(int): int)|(\Closure(string): int) $either
 * @param (\Closure(int): int)|Doubled $same
 * @param (\Closure(int): int)|string $named
 * @param (\Closure(int): int)|(\Closure(int|string): int) $wider
 */
function each(\Closure $either, \Closure|Doubled $same, \Closure|string $named, \Closure $wider, float $value): int
{
    return $either(5) + $either('5') + $either($value) + $same($value) + $named($value) + $wider($value) + $wider(5) + $same(5);
}

/**
 * @template TValue
 * @param TValue|(\Closure(TValue): bool) $test
 */
function unknown($test, mixed $value): void
{
    var_dump($test instanceof \Closure ? $test($value) : $test);
}

/**
 * @param (callable(int): int)|(\Closure(int<1, max>): int) $counts
 */
function wider(callable $counts, int $count, ?string $text): int
{
    return $counts($count) + $counts($text);
}
