<?php

namespace App\Callables;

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

/** @param callable(float): string $callback */
function fractions(callable $callback): void
{
}

/** @param callable(int): int $callback */
function numbers(callable $callback): void
{
}

/** @param \Closure(int): int $callback */
function closure(\Closure $callback): void
{
}

function described(string $text): int
{
    return strlen($text);
}

/** @param static-closure(int): int $callback */
function unbound(\Closure $callback): void
{
}

/**
 * @template T
 * @param callable(): T $make
 * @param callable(T): void $sink
 * @return T
 */
function produce(callable $make, callable $sink, int $count): mixed
{
    $sink($count);
    return $make();
}

function passes(): void
{
    optional(fn (int $value) => null);
    variadic(fn (int $first, int $second) => null);
    silent(fn () => 1);
    fractions(fn (int $value) => 'x');
    numbers('strlen');
    numbers('App\Callables\described');
    closure('abs');
    unbound(fn (int $value): int => $value);
}

/** @param callable(int, string): void $sink */
function positional(callable $sink): void
{
    $sink(1, 2);
}

/** @param pure-callable(int): int $callback */
function purely(callable $callback): void
{
}

function passes_purity(): void
{
    purely(fn (int $value): int => $value + 1);
    purely(function (int $value): int {
        echo $value;
        return $value;
    });
}
