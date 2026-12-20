<?php

namespace App\DynamicNew;

/** @param class-string<\Missing\Thing> $class */
function missing(string $class): object
{
    return new $class();
}

final class Plain
{
}

class Open
{
}

final class Effectful
{
    public function __construct()
    {
        echo 'built';
    }
}

final class Pure
{
    /** @phpstan-pure */
    public function __construct(public int $size)
    {
    }
}

/**
 * @param class-string<Plain> $plain
 * @param class-string<Open> $open
 * @param class-string<Effectful> $effectful
 * @param class-string<Plain>|class-string<Pure> $either
 */
function discarded(string $plain, string $open, string $effectful, string $either): void
{
    new $plain();
    new $open();
    new $effectful();
    new $either();
    $named = Pure::class;
    new $named(1);
    new $named(count([1]) + rand());
}
