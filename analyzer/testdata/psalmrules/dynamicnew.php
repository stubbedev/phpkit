<?php

namespace App\DynamicNew;

interface Shape
{
}

interface Built
{
    public function __construct(int $size);
}

class Plain
{
}

class Sized implements Built
{
    public function __construct(public int $size)
    {
    }
}

final class Sealed
{
    public function __construct(public int $size = 1)
    {
    }
}

/** @psalm-consistent-constructor */
class Consistent
{
    public function __construct()
    {
    }
}

abstract class Fixed
{
    final public function __construct()
    {
    }
}

abstract class Loose
{
}

function unsafeObject(Plain $object): object
{
    return new $object();
}

function unsafeIntersection(Plain&Shape $object): object
{
    return new $object();
}

/** @param class-string<Plain> $class */
function unsafeName(string $class): object
{
    return new $class();
}

/**
 * @template T of Loose
 * @param class-string<T> $class
 * @return T
 */
function unsafeTemplate(string $class): Loose
{
    return new $class();
}

/** @param class-string<\DateTimeImmutable> $class */
function unsafeBuiltinName(string $class): object
{
    return new $class();
}

/** @param Plain|class-string<Loose> $either */
function reportedOnce(object|string $either): object
{
    return new $either();
}

function builtinObject(\ArrayObject $object): object
{
    return new $object();
}

function sealed(Sealed $object): object
{
    return new $object(2);
}

function builtByInterface(Sized $object): object
{
    return new $object(2);
}

function consistent(Consistent $object, Fixed $other): object
{
    return new $object() ?? new $other();
}

/** @param class-string<Fixed> $class */
function fixedName(string $class): object
{
    return new $class();
}

/** @param class-string<Shape> $class */
function interfaceName(string $class): object
{
    return new $class();
}

function named(): object
{
    $class = Plain::class;

    return new $class();
}
