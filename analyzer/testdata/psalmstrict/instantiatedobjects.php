<?php

namespace App\InstantiatedObjects;

/** @psalm-consistent-constructor */
class Fixed
{
    public function __construct()
    {
    }

    public static function make(): self
    {
        return new self();
    }
}

function fromKnown(Fixed $object): object
{
    return new $object();
}

function fromTested(object $object): object
{
    return $object instanceof Fixed ? new $object() : $object;
}

/** @param class-string<Fixed> $name */
function fromKnownName(string $name): object
{
    return new $name();
}

/**
 * @template T of Fixed
 *
 * @param T $object
 */
function fromKnownBound(object $object): object
{
    return new $object();
}

function calledOnKnown(Fixed $object): object
{
    return $object::make();
}

function fromObject(object $object): object
{
    return new $object();
}

function fromMaybe(?object $object): ?object
{
    return $object === null ? null : new $object();
}

/** @param object{a: int} $object */
function fromShape(object $object): object
{
    return new $object();
}

/**
 * @template T of object
 *
 * @param T $object
 */
function fromBound(object $object): object
{
    return new $object();
}

/**
 * @template T
 *
 * @param T $object
 */
function fromUnbound(mixed $object): object
{
    return new $object();
}

/**
 * @template T of string
 *
 * @param T $name
 */
function fromNameOfBound(string $name): object
{
    if (\class_exists($name)) {
        return new $name();
    }

    return new Fixed();
}

function calledOnObject(object $object): mixed
{
    return $object::make();
}
