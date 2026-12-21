<?php

namespace Inspect\IntFold;

/**
 * @param 1|2 $small
 * @param 3|4 $large
 */
function folded($small, $large): void
{
    $quotient = $large / $small;
    $fraction = $small / $large;
    $remainder = $large % $small;
    $negative = -7 % 3;
    $power = $small ** $large;
    $inverse = 2 ** -1;
    $overflow = 2 ** 63;
    $shifted = $small << $large;
    $wide = 1 << 64;
    $sign = -8 >> 70;
    $minimum = PHP_INT_MIN / -1;
    $byZero = 7 / 0;
    $compound = 10;
    $compound /= 4;
}
