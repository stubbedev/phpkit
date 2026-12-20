<?php

namespace Clean\Callables;

/** @param callable(int=): void $callback */
function optional(callable $callback): void
{
}

/** @param callable(int...): void $callback */
function variadic(callable $callback): void
{
}

/** @param callable(): void $callback */
function silent(callable $callback): void
{
}

/** @param callable(int): string $callback */
function widened(callable $callback): void
{
}

/** @param callable(float): string $callback */
function fractions(callable $callback): void
{
}

/** @param callable(int): int|float $callback */
function numbers(callable $callback): void
{
}

/** @param static-closure(int): int $callback */
function unbound(\Closure $callback): void
{
}

/**
 * @template T
 * @param callable(): T $make
 * @return T
 */
function produce(callable $make): mixed
{
    return $make();
}

function passes(): int
{
    optional(fn (int $value = 0) => null);
    variadic(fn (int ...$values) => null);
    silent(fn () => null);
    silent(function (): void {
    });
    widened(fn (float $value) => 'x');
    fractions(fn (float $value) => 'x');
    numbers('abs');
    unbound(static fn (int $value): int => $value);
    unbound(static function (int $value): int {
        return $value;
    });
    return produce(fn () => 1);
}
