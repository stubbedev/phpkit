<?php

namespace Reference\ReflectedValues;

final class NamedProperty extends \ReflectionProperty {}

function stored(\ReflectionProperty $property, mixed $anything, ?object $target, string|object $either, string $text): void
{
    $property->setValue($anything, 1);
    $property->setValue($target, 1);
    $property->setValue($either, 1);
    $property->setValue($text, 1);
    $property->setValue(null, 1);
    $property->setValue(value: 1, objectOrValue: $text);
}

function storedStatically(\ReflectionProperty $property, mixed $anything, string $text): void
{
    $property->setValue($anything);
    $property->setValue($text);
}

/** @param array{object, int} $arguments */
function unpacked(\ReflectionProperty $property, array $arguments): void
{
    $property->setValue(...$arguments);
}

function inherited(NamedProperty $property, string $text): void
{
    $property->setValue($text, $text);
}

$trace = new \ReflectionProperty(\Exception::class, 'trace');
$bound = \Closure::bind(static function ($exception, $frames) use ($trace) {
    $trace->setValue($exception, $frames);
}, null, new class extends \Exception {});
$bound(new \Exception(), []);
