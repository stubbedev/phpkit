<?php

namespace Illuminate\Support;

$measured = [];

function abs(int|float $number): int|float
{
    global $measured;

    return $measured[] = \abs($number);
}

return Pluralizer::plural('word', PHP_INT_MIN) !== '' && $measured === [-(float) PHP_INT_MIN];
