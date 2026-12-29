<?php

namespace Uses\ComputedNames;

class Jobs
{
    public const FIRST = 1;
    public const SECOND = 2;

    public static int $made = 0;

    public int $left = 0;
    public int $right = 0;

    public function run(): void
    {
    }

    public function stop(): void
    {
    }

    public static function make(): void
    {
    }

    public static function drop(): void
    {
    }
}

final class Timers
{
    public int $left = 0;
}

interface Named
{
}

function ofClass(string $name): mixed
{
    (new Jobs())->$name();
    Jobs::$name();
    Jobs::$$name = 1;

    return [(new Jobs())->$name, Jobs::{$name}, Jobs::$$name];
}

/**
 * @param Jobs|Timers|null $either
 * @param Jobs&Named $both
 */
function ofSeveral(?object $either, object $both, string $name): void
{
    $either?->$name();
    $either->$name = 1;
    $both->$name();
    unset($both->$name);
}

function ofAny(mixed $any, object $object, string $class, string $name): mixed
{
    $any->$name();
    $class::$name();

    return $object->$name;
}

/**
 * @param 'run'|'stop' $method
 * @param 'make'|'drop' $static
 * @param 'left'|'right' $property
 * @param 'FIRST'|'SECOND' $constant
 */
function ofLiterals(string $method, string $static, string $property, string $constant): mixed
{
    $jobs = new Jobs();
    $jobs->$method();
    Jobs::$static();
    $jobs::$static();
    $jobs->$property = 1;
    $made = 'made';

    return [$jobs->$property, Jobs::{$constant}, Jobs::$$made, isset($jobs->$property)];
}
