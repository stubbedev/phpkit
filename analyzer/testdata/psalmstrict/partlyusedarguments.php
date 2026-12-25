<?php

namespace PartlyUsedArguments;

/** @param class-string $class */
function whole(string $class, object $object): array
{
    return [
        method_exists($class, 'a'),
        method_exists($object, 'a'),
        method_exists(\ArrayObject::class, 'a'),
        is_a($object, $class),
        is_a($object, \ArrayObject::class),
        is_subclass_of($object, $class),
        glob('*', \GLOB_BRACE | \GLOB_MARK),
        glob('*'),
        new \FilesystemIterator('a', \FilesystemIterator::SKIP_DOTS | \FilesystemIterator::FOLLOW_SYMLINKS),
        new \RecursiveDirectoryIterator('a'),
        (new \ReflectionObject($object))->getAttributes($class),
        (new \ReflectionObject($object))->getAttributes(),
        (new \ReflectionObject($object))->getAttributes(null),
        new \ReflectionFunction('strlen'),
        new \ReflectionFunction(strlen(...)),
        class_exists($class),
        property_exists($class, 'a'),
    ];
}

/** @param object|string $either */
function partly(string $text, int $number, object $object, object|string $either): array
{
    return [
        method_exists($text, 'a'),
        method_exists($either, 'a'),
        is_a($object, $text),
        is_a($object, 'NotThere', true),
        is_subclass_of($object, $text),
        glob('*', $number),
        new \FilesystemIterator('a', $number),
        new \RecursiveDirectoryIterator('a', $number),
        (new \ReflectionObject($object))->getAttributes($text),
        (new \ReflectionClass($object))->getAttributes($text),
        (new \ReflectionMethod($object, 'a'))->getAttributes($text, \ReflectionAttribute::IS_INSTANCEOF),
        (new \ReflectionFunction('strlen'))->getAttributes($text),
        (new \ReflectionProperty($object, 'a'))->getAttributes($text),
        (new \ReflectionParameter('strlen', 0))->getAttributes($text),
        (new \ReflectionClassConstant($object, 'A'))->getAttributes($text),
        new \ReflectionFunction($text),
        class_exists($text),
        property_exists($text, 'a'),
    ];
}
