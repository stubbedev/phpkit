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
