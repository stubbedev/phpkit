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

namespace UnitedCases;

class Upper { public function getName(): string { return 'a'; } }

class Lower { public function getname(): string { return 'b'; } }

function united(Upper|Lower $any): string { return $any->getName() . $any->getname(); }

function neither(Upper|Lower $any): string { return $any->GETNAME(); }

function single(Upper $one): string { return $one->getname(); }
