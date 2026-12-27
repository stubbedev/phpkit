<?php

namespace Agreed\DynamicCalls;

/**
 * @template T of object
 * @param class-string<T>|string $class
 * @param T|null $object
 */
function onString(string $class, ?object $object): mixed
{
    return $class::create($object);
}

/**
 * @template T of object
 * @param class-string<T>|int $class
 * @param T|null $object
 */
function onNumber(string|int $class, ?object $object): mixed
{
    return $class::create($object);
}
