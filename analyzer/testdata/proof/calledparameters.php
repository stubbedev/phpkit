<?php

namespace Proof\CalledParameters;

/** @param callable(): string $callable */
function run(callable $callable): string
{
    return $callable();
}

/**
 * @param callable(): string $callable
 * @return callable(): string
 */
function keep(callable $callable): callable
{
    $callable();

    return $callable;
}

function ran(): string
{
    $x = 1;
    $read = run(function () use (&$x): string {
        return $x === 1 ? 'one' : 'other';
    });
    $x = 'text';

    return $read . $x;
}

function kept(): string
{
    $x = 1;
    $kept = keep(function () use (&$x): string {
        return $x === 1 ? 'one' : 'other';
    });
    $x = 'text';

    return $kept() . $x;
}

echo ran(), "\n", kept(), "\n";
