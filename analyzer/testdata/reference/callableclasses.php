<?php

namespace CallableClasses;

class Known
{
    public const SIZE = 1;
}

/**
 * @param callable|Known $either
 * @param iterable<int> $items
 * @param callable-object $invokable
 * @param callable-array $pair
 */
function names(callable $any, $either, iterable $items, object $object, \Closure $closure, $invokable, $pair, ?callable $optional): void
{
    echo $any::class;
    echo $either::class;
    echo $items::class;
    echo $object::class;
    echo $closure::class;
    echo $invokable::class;
    echo $pair::class;
    echo $optional::class;
    echo $either::SIZE;
    if (!\is_array($any) && !$any instanceof \Closure && !\is_string($any)) {
        echo $any::class;
    }
}
