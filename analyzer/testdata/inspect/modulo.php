<?php

namespace Inspect\Modulo;

/**
 * @param int<0, 10> $small
 */
function modulo(mixed $m, int $x, float $f, int $small, ?int $n): void
{
    $seen = $m % 5;
    $seen = 5 % $m;
    $seen = $m % $small;
    $seen = $x % true;
    $seen = $x % 1.5;
    $seen = $x % '3';
    $seen = $f % 2;
    $seen = $small % 3;
    $seen = $n % 3;
    $seen = $m % $m;
}
