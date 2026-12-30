<?php

namespace CheckedConstants;

define('CheckedConstants\OWN', realpath(__DIR__));
define('CHECKED_GLOBAL', realpath(__DIR__));
define('CHECKED_NEVER', realpath(__DIR__));

if (OWN === false || \CHECKED_GLOBAL === false) {
    exit(1);
}

takes(OWN);
takes(\CheckedConstants\OWN);
takes(CHECKED_GLOBAL);
takes(\CHECKED_GLOBAL);
takes(CHECKED_NEVER);

function takes(string $path): void
{
    echo $path;
}

function inFunction(): void
{
    takes(OWN);
    takes(CHECKED_GLOBAL);
    takes(\CHECKED_NEVER);
}

function byEitherName(): int
{
    if (PHP_OS_FAMILY === 'Windows') {
        return \PHP_OS_FAMILY === 'Linux' ? 1 : 2;
    }
    if (\PHP_VERSION_ID < 80200) {
        return 3;
    }

    return PHP_VERSION_ID < 80100 ? 4 : 5;
}
