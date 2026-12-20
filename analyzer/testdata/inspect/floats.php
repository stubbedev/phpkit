<?php

namespace Inspect\Floats;

function compared(float $f, int|float $n, ?float $nullable): void
{
    if ($f > 0.0) {
        $positive = $f;
    } else {
        $rest = $f;
    }
    if ($f <= 1) {
        $atMostOne = $f;
    }
    if (2.5 > $f) {
        $below = $f;
    }
    if ($n >= 0) {
        $nonNegative = $n;
    } else {
        $negativeInt = $n;
    }
    if ($nullable < 1.5) {
        $nullableBelow = $nullable;
    }
    if ($f < -INF) {
        $never = $f;
    }
}

/**
 * @param positive-float $positive
 * @param float<-2.5, 1.0> $spanning
 * @param float<-3.0, -1.0> $negative
 * @param int<-5, 3> $ints
 * @param int<min, -2> $belowTwo
 */
function absolute(float $f, int $i, $positive, $spanning, $negative, $ints, $belowTwo, int|float $mixed): void
{
    $plain = abs($f);
    $int = abs($i);
    $literal = abs(-3);
    $smallest = abs(PHP_INT_MIN);
    $float = abs(-2.5);
    $kept = abs($positive);
    $spanned = abs($spanning);
    $flipped = abs($negative);
    $intSpan = abs($ints);
    $intFlip = abs($belowTwo);
    $union = abs($mixed);
}
