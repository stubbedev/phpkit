<?php

namespace Strict\ClosureSignatures;

/** @param \Closure(int): string $closure */
function signed(\Closure $closure): void
{
    $closure(1);
}

function bare(\Closure $closure): void
{
    $closure();
}

/** @param callable(int): string $callable */
function anyCallable(callable $callable): void
{
    $callable(1);
}

/**
 * @param callable(int): string $signature
 * @param \Closure(int, int): string $two
 * @param \Closure(int, int=): string $optional
 * @param callable-string $name
 */
function pass(callable $signature, callable $opaque, \Closure $closure, \Closure $two, \Closure $optional, string $name): void
{
    signed($signature);
    signed($opaque);
    signed($closure);
    signed($two);
    signed($optional);
    signed($name);
    bare($signature);
    bare($opaque);
    bare($closure);
    bare($name);
    anyCallable($two);
    anyCallable($opaque);
    if ($signature instanceof \Closure) {
        signed($signature);
        anyCallable($signature);
        bare($signature);
    }
}
