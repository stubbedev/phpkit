<?php

namespace Inspect\ClassUnion;

final class Counter
{
    public static function next(): int
    {
        return 1;
    }
}

final class Label
{
    public static function next(): string
    {
        return '';
    }
}

final class Blank
{
}

/**
 * @param class-string<Counter>|class-string<Label> $either
 * @param class-string<Counter>|null $maybe
 */
function calls(Counter|Label $object, Counter|Label|null $nullable, Counter|Blank $partly, string $either, ?string $maybe): void
{
    $onObjects = $object::next();
    $onNullable = $nullable::next();
    $onPartly = $partly::next();
    $onClassStrings = $either::next();
    $onMaybe = $maybe::next();
    $fromObjects = new $object();
    $fromClassStrings = new $either();
    $fromMaybe = new $maybe();
}
