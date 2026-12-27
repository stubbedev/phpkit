<?php

namespace Agreed\RaisedNumbers;

/** @param int $precision */
function precise(float $value, $precision): float
{
    return round($value / pow(10, 6 - $precision));
}

function power(int $exponent, float $base): string
{
    return pow($base, $exponent);
}
