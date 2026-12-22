<?php

namespace App\PropertyLending;

/** @param array<int, int> $into */
function fill(array &$into): void
{
    $into = [1];
}

/** @param array<int, int> ...$into */
function fillAll(array &...$into): void
{
    foreach ($into as &$one) {
        $one = [1];
    }
}

/**
 * @param array<int, int> $of
 * @param array<int, int> ...$rest
 */
function total(array $of, array ...$rest): int
{
    return count($of) + count($rest);
}

final class Lent
{
    /** @var array<int, int> */
    private array $filled;
    /** @var array<int, int> */
    private array $qualified;
    /** @var array<int, int> */
    private array $named;
    /** @var array<int, int> */
    private array $sorted;
    /** @var array<int, int> */
    private array $variadic;
    /** @var array<int, int> */
    private array $counted;
    /** @var array<int, int> */
    private array $rest;
    private string $measured;

    public function run(): int
    {
        fill($this->filled);
        \App\PropertyLending\fill($this->qualified);
        fill(into: $this->named);
        sort($this->sorted);
        fillAll($this->filled, $this->variadic);

        return total($this->counted, $this->rest) + strlen($this->measured);
    }
}
