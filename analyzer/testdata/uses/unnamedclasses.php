<?php

namespace Uses\UnnamedClasses;

class Settings
{
    public const LIMIT = 1;

    public static int $level = 1;
}

final class Limits
{
    public const LIMIT = 2;

    public static int $level = 2;
}

function named(string $class): int
{
    $class::$level = 3;
    $class::$level++;

    return isset($class::$level) ? $class::$level : $class::LIMIT;
}

/** @param class-string<Settings>|class-string<Limits> $class */
function either(string $class): int
{
    $class::$level = 3;

    return $class::$level + $class::LIMIT;
}

/** @param Settings|class-string $class */
function oneKnown(object|string $class): int
{
    return $class::LIMIT;
}

function ofObject(Settings $settings): int
{
    return $settings::LIMIT + $settings::$level;
}

function computed(string $name): int
{
    Limits::$$name = 3;

    return Limits::{$name} + Limits::$$name;
}

function absent(): int
{
    return Absent::LIMIT + Absent::$level;
}

function name(object $object): string
{
    return $object::class . Settings::class;
}

enum Format: string
{
    case Pdf = 'pdf';

    public function mime(): string
    {
        return 'application/' . $this->value;
    }
}

function ofCase(): string
{
    return Format::Pdf->value . Format::Pdf->name . Format::Pdf->mime();
}
