<?php

/**
 * @template TKey of array-key
 * @template TValue
 * @param callable(): array<TKey, TValue> $make
 * @return array<TKey, TValue>
 */
function keyedBy(callable $make): array
{
    return $make();
}

function narrowedClosureReturns(string $name): void
{
    $keyed = keyedBy(fn (): array => [$name => new stdClass()]);
    $nullable = function (): ?int { return 1; };
    $throwing = function (): int { throw new RuntimeException(); };
    $disjoint = fn (): string => 1;
}
