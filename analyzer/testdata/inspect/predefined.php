<?php

namespace Inspect\Predefined;

function predefined(): void
{
    $max = PHP_INT_MAX;
    $size = PHP_INT_SIZE;
    $separator = DIRECTORY_SEPARATOR;
    $family = PHP_OS_FAMILY;
    $version = PHP_VERSION_ID;
    $os = PHP_OS;
    $written = fwrite(STDERR, 'x');
}
