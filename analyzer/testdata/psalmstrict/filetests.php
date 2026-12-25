<?php

namespace FileTests;

function executable(mixed $path): string
{
    return is_executable($path) ? $path : '';
}

function readable(mixed $path): string
{
    return is_readable($path) ? $path : '';
}

function text(string $path): string
{
    return is_readable($path) ? $path : '';
}

/** @return ?non-empty-string */
function filled(string $path): ?string
{
    return is_readable($path) ? $path : null;
}

function joined(mixed $path): string
{
    if ('' === $path) {
        $path = '.';
    }
    if (is_writable($path)) {
        return $path;
    }

    return '';
}
