<?php

namespace App\UnknownClass;

/** @param class-string<\Not\Known> $class */
function create(string $class): object
{
    return new $class();
}

register_shutdown_function(static function (): void {
    throw new \Error('x');
});
