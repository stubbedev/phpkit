<?php

declare(strict_types=1);

namespace NamedOwners;

function property(string $class, string $name): \ReflectionProperty
{
    return new \ReflectionProperty($class, $name);
}

function constant(object|string $class, string $name): \ReflectionClassConstant
{
    return new \ReflectionClassConstant($class, $name);
}

function number(int|string $value): \BcMath\Number
{
    return new \BcMath\Number($value);
}

/** @param class-string $class */
function known(string $class, string $name): \ReflectionProperty
{
    return new \ReflectionProperty($class, $name);
}

function asked(string $class, string $name): ?\ReflectionProperty
{
    return class_exists($class) ? new \ReflectionProperty($class, $name) : null;
}

function held(object $of, string $name): \ReflectionClassConstant
{
    return new \ReflectionClassConstant($of, $name);
}

function again(\ReflectionProperty $property, \ReflectionMethod $method, string $constant): \ReflectionClassConstant
{
    echo (new \ReflectionProperty($property->class, $property->name))->getName(), "\n";
    $of = new \ReflectionClassConstant($method->class, $constant);
    return new \ReflectionClassConstant($of->class, $of->name);
}

function counted(int $value): \BcMath\Number
{
    return new \BcMath\Number($value);
}

function numeric(string $value): ?\BcMath\Number
{
    return is_numeric($value) ? new \BcMath\Number($value) : null;
}

$calls = [
    static fn (): object => property('no class', 'name'),
    static fn (): object => constant('no class', 'NAME'),
    static fn (): object => number('no number'),
    static fn (): object => known(\Exception::class, 'message'),
    static fn (): object => counted(5),
    static fn (): object => again(known(\Exception::class, 'message'), new \ReflectionMethod(\DateTimeInterface::class, 'format'), 'ATOM'),
];
foreach ($calls as $call) {
    try {
        echo $call()::class, "\n";
    } catch (\Throwable $error) {
        echo $error::class, ': ', $error->getMessage(), "\n";
    }
}
