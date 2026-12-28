<?php

namespace Uses\Includes;

function reads(): mixed { return require __DIR__ . '/included.php'; }

function once(): mixed { return include_once __DIR__ . '/included.php'; }

function writesAny(): mixed { return include __DIR__ . '/includedany.php'; }

function nowhere(): mixed { return include __DIR__ . '/absent.php'; }

function anywhere(string $file): mixed { return include $file; }

/** @param 'a'|'b' $name */
function either(string $name): mixed { return include __DIR__ . "/$name.php"; }

function leavesObject(): int
{
    include __DIR__ . '/includedobject.php';

    return 1;
}

function leavesNumber(): int
{
    include __DIR__ . '/includednumber.php';

    return 1;
}
