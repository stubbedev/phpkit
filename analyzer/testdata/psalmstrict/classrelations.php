<?php

declare(strict_types=1);

namespace ClassRelations;

/**
 * @param class-string $class
 * @return array<string, string>
 */
function lineage(string $class): array
{
    return class_parents($class) + class_implements($class) + class_uses($class);
}

/**
 * @param class-string|object $of
 * @return array<string, string>
 */
function either(object|string $of): array
{
    return class_implements($of);
}

/**
 * @param class-string $class
 * @return array<string, string>
 */
function unloaded(string $class): array
{
    return class_parents($class, false);
}

/** @return array<string, string> */
function anyText(string $class): array
{
    return class_parents($class);
}

echo implode(',', lineage(\ArrayIterator::class)), "\n";
try {
    anyText('NoSuchClass');
} catch (\TypeError $error) {
    echo $error->getMessage(), "\n";
}
