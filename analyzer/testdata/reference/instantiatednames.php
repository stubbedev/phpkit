<?php

namespace App\InstantiatedNames;

/**
 * @template T of string
 *
 * @param T $name
 */
function fromNameOfBound(string $name): object
{
    if (class_exists($name)) {
        return new $name();
    }

    return new \stdClass();
}

/** @param object{a: int} $object */
function fromShape(object $object): object
{
    return new $object();
}

/**
 * @template T of string
 *
 * @param T $name
 */
function wrong(string $name): int
{
    if (class_exists($name)) {
        return new $name();
    }

    return 0;
}
