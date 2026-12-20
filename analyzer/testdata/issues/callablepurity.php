<?php

namespace App\CallablePurity;

/**
 * @param pure-callable(): int $f
 * @return pure-callable(): int
 */
function wrap(callable $f): callable
{
    return fn (): int => $f();
}

/**
 * @param callable(): int $f
 * @return pure-callable(): int
 */
function wrapImpure(callable $f): callable
{
    return fn (): int => $f();
}

/**
 * @param pure-Closure(): int $f
 * @return pure-callable(): int
 */
function wrapClosure(\Closure $f): callable
{
    return fn (): int => $f();
}

/**
 * @param pure-callable(): int $f
 * @phpstan-pure
 */
function call(callable $f): int
{
    return $f();
}

/**
 * @param callable(): int $f
 * @phpstan-pure
 */
function callImpure(callable $f): int
{
    return $f();
}
