<?php

namespace Checks\BoundScope;

final class Known
{
}

/** @param class-string $class */
function anyClass(string $class): bool
{
    return \Closure::bind(static function (): void {
    }, null, $class) !== null;
}

function ofObject(object $object): bool
{
    return \Closure::bind(static fn (): int => 1, null, $object::class) !== null;
}

function builtin(): bool
{
    return \Closure::bind(static fn (): int => 1, null, 'stdClass') !== null;
}

function known(): bool
{
    return \Closure::bind(static fn (): int => 1, null, Known::class) !== null;
}

function unscoped(): bool
{
    return \Closure::bind(static fn (): int => 1, null) !== null;
}

/** @param class-string $class */
function called(string $class): int
{
    return \Closure::bind(static fn (): int => 1, null, $class)();
}

set_error_handler(static fn (): bool => true);
print(json_encode([anyClass('stdClass'), ofObject(new \ArrayObject()), builtin(), known(), unscoped(), called(Known::class)]));
