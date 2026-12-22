<?php

namespace App\PlatformConstants;

final class Limits
{
    public const DOUBLED = PHP_INT_MAX * 2;
    public const NEXT = \PHP_INT_MAX + 1;
    public const BITS = PHP_INT_SIZE * 8;
    public const LARGEST = PHP_INT_MAX;
    public const LINE = 'end' . PHP_EOL;
    public const VERSION = PHP_VERSION_ID;
}

const WIDTH = PHP_INT_SIZE;

function limits(): void
{
    echo Limits::DOUBLED, Limits::NEXT, Limits::BITS, Limits::LARGEST, Limits::LINE, Limits::VERSION, WIDTH;
}
