<?php

declare(strict_types=1);

namespace FoundMembers;

function property(string $class, string $name): ?\ReflectionProperty
{
    return property_exists($class, $name) ? new \ReflectionProperty($class, $name) : null;
}

function method(string $class, string $name): ?string
{
    return method_exists($class, $name) ? (new \ReflectionClass($class))->getName() : null;
}

function named(string $class): ?string
{
    return method_exists($class, 'format') ? (new \ReflectionClass($class))->getName() : null;
}

function either(object|string $of, string $name): ?\ReflectionProperty
{
    if (!property_exists($of, $name)) {
        return null;
    }
    return new \ReflectionProperty($of, $name);
}

function unfound(string $class, string $name): ?\ReflectionProperty
{
    return property_exists($class, $name) ? null : new \ReflectionProperty($class, $name);
}

foreach (['no class', \Exception::class, \DateTimeInterface::class] as $class) {
    echo property($class, 'message')?->getName(), '|', method($class, 'getMessage'), '|', named($class), '|', either($class, 'message')?->getName(), "\n";
}
try {
    unfound('no class', 'name');
} catch (\ReflectionException $error) {
    echo $error->getMessage(), "\n";
}
