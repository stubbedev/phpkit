<?php

namespace Raised;

/** @param non-empty-string $path */
function opened(string $path, string $any): void
{
    fopen($path, 'r');
    fopen($any, 'r');
    try {
        fopen($any, 'r');
    } catch (\ValueError) {
    }
}

function divided(int $by): \GMP
{
    if ($by !== 0) {
        return gmp_div(1, $by);
    }

    return gmp_div(1, $by);
}

/** @param resource $directory */
function listed($directory): string|false
{
    readdir();

    return readdir($directory);
}

function named(string $name): void
{
    define('Raised\ANSWER', 42);
    define('M_PI', 3);
    define($name, 1);
}

/**
 * @param array<string, int> $named
 * @param list<int> $listed
 */
function passed(array $named, array $listed): void
{
    call_user_func_array(max(...), $named);
    call_user_func_array(max(...), $listed);
}

function warned(string $packed): mixed
{
    return igbinary_unserialize($packed);
}
