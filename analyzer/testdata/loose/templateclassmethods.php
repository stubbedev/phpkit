<?php

namespace Loose\Templateclassmethods;

class Known
{
    public static function make(): void
    {
    }
}

/**
 * @template T of object
 * @template K of Known
 * @param class-string<T> $any
 * @param class-string<K> $known
 * @param class-string $plain
 */
function called(string $any, string $known, string $plain): void
{
    $any::make();
    $known::make();
    $plain::make();
    if (method_exists($any, 'make')) {
        $any::make();
    }
}
