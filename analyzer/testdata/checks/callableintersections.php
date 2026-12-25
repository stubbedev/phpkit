<?php

namespace Checks\CallableIntersections;

class Service
{
    public function run(): void
    {
    }

    public static function make(): void
    {
    }
}

/** @param callable&array $pair */
function pair(mixed $pair): void
{
}

/** @param callable-array $pair */
function named(mixed $pair): void
{
}

/** @param callable&array{object, string} $pair */
function bound(mixed $pair): void
{
}

/** @param callable&array{class-string|object, string} $pair */
function owned(mixed $pair): void
{
}

/** @param callable&list<mixed> $pair */
function listed(mixed $pair): void
{
}

/** @param callable&string $name */
function text(mixed $name): void
{
}

/** @param callable-string $name */
function name(mixed $name): void
{
}

/** @param (callable&array)|int $pair */
function either(mixed $pair): void
{
}

/** @return callable&array */
function returned(Service $service): array
{
    return [$service, 'run'];
}

function fits(Service $service): void
{
    pair([$service, 'run']);
    named([$service, 'run']);
    bound([$service, 'run']);
    owned([$service, 'run']);
    listed([$service, 'run']);
    either([$service, 'run']);
    either(1);
    pair([Service::class, 'make']);
    named([Service::class, 'make']);
    owned([Service::class, 'make']);
    text('strlen');
    text(Service::class . '::make');
    text('Checks\CallableIntersections\Service::make');
    name('Checks\CallableIntersections\Service::make');
}

/** @param array<mixed> $any */
function known(array $any, string $text, callable $called): void
{
    if (is_callable($any)) {
        pair($any);
        named($any);
        owned($any);
    }
    if (is_callable($text)) {
        text($text);
        name($text);
    }
    if (is_array($called)) {
        pair($called);
        owned($called);
    }
}

/** @param array<mixed> $any */
function misses(Service $service, array $any, string $text, callable $called): void
{
    pair([$service, 'none']);
    named([$service, 'none']);
    bound([Service::class, 'make']);
    pair([Service::class, 'run']);
    pair([$service, $text]);
    pair(['a', 'b']);
    pair([1]);
    named([]);
    pair('strlen');
    pair(fn () => 1);
    pair($called);
    pair($any);
    text('missing');
    text('Checks\CallableIntersections\Service::none');
    name('Checks\CallableIntersections\Service::none');
    text([$service, 'run']);
    text($text);
}
