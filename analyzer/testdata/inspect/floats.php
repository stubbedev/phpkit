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
