<?php

/**
 * @param Closure<T>(T $value): list<T> $wrap
 */
function wrapped(Closure $wrap): void
{
    $wrap(1);
}

/**
 * @method static list<U> wrap<U of int>(U $item)
 */
class Wrapper
{
    public static function __callStatic(string $name, array $args): mixed
    {
        return $args;
    }
}

function wrapping(): void
{
    Wrapper::wrap(1);
}
