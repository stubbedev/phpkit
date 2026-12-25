<?php

namespace PsalmStrict\RefusedArguments;

/** @param callable(string, int): mixed $callback */
function pair(callable $callback): void
{
    $callback('a', 1);
}

/** @param (callable(string, int): mixed)|null $callback */
function optional(?callable $callback): void
{
    if ($callback !== null) {
        $callback('a', 1);
    }
}

/** @param callable(string): mixed $callback */
function single(callable $callback): void
{
    pair($callback);
    optional($callback);
}

/** @param (callable(string): mixed)|null $callback */
function perhaps(?callable $callback): void
{
    optional($callback);
}

/** @param (callable(string): mixed)|(callable(string, int): mixed) $callback */
function either(callable $callback): void
{
    pair($callback);
}

/** @param callable(string, mixed ...): mixed $callback */
function variadic(callable $callback): void
{
    pair($callback);
}

/** @param \Closure(string): mixed $callback */
function closed(\Closure $callback): void
{
    pair($callback);
    pair(function (string $value): string {
        return $value;
    });
}

final class Named
{
    public function call(string $value): string
    {
        return $value;
    }

    public function pass(): void
    {
        pair([$this, 'call']);
    }
}
