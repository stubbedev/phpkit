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

/**
 * @param positive-float $positive
 * @param float<1.0, 2.0> $bounded
 * @param float<-3.0, 5.0> $spanning
 * @param int<1, 10> $ints
 * @param non-negative-float $nonNegative
 */
function builtins(float $f, $positive, $bounded, $spanning, $ints, $nonNegative, int $i, bool $flag, mixed $unknown): void
{
    $hrFloat = hrtime(true);
    $hrParts = hrtime();
    $hrEither = hrtime($flag);
    $microFloat = microtime(true);
    $microText = microtime();
    $microEither = microtime($flag);
    $microUnknown = microtime($unknown);
    $dayFloat = gettimeofday(as_float: true);
    $dayParts = gettimeofday();
    $dayEither = gettimeofday($flag);
    $dayUnknown = gettimeofday($unknown);
    $root = sqrt($f);
    $rootPositive = sqrt($positive);
    $rootBounded = sqrt($bounded);
    $rootFour = sqrt(4);
    $rootNegative = sqrt(-4);
    $rootInts = sqrt($ints);
    $rootNonNegative = sqrt($nonNegative);
    $rootSpanning = sqrt($spanning);
    $mod = fmod($f, 2.0);
    $modPositive = fmod($positive, 2.0);
    $modBounded = fmod($bounded, 2.0);
    $modLiteral = fmod(5.5, 2.0);
    $modSpanning = fmod($spanning, 2.0);
    $modZero = fmod($bounded, 0.0);
    $rounded = round($f);
    $roundedBounded = round($bounded);
    $roundedPrecision = round($spanning, 1);
    $roundedLiteral = round(2.5);
    $roundedInts = round($ints);
    $roundedPositive = round($positive);
    $roundedInt = round($i);
    $ceiled = ceil($bounded);
    $floored = floor($spanning);
    $ceiledLiteral = ceil(1.2);
}

/**
 * @param positive-float $positive
 * @param float<1.0, 2.0> $bounded
 * @param float<-3.0, 5.0> $spanning
 * @param int<1, 10> $ints
 * @param non-negative-float $nonNegative
 * @param 1.5|2.5 $pair
 */
function arithmetic(float $f, $positive, $bounded, $spanning, $ints, $nonNegative, $pair, int $i): void
{
    $plusOne = $bounded + 1.0;
    $sum = $bounded + $spanning;
    $difference = $bounded - $spanning;
    $product = $bounded * $spanning;
    $quotient = $bounded / $spanning;
    $half = $bounded / 2.0;
    $positivePlus = $positive + 1.0;
    $square = $positive * $positive;
    $positiveMinus = $positive - 1.0;
    $mixedSum = $bounded + $ints;
    $doubled = $bounded * 2;
    $negated = -$bounded;
    $power = $bounded ** 2;
    $plain = $f + 1.0;
    $nonNegativeSum = $nonNegative + $nonNegative;
    $unbounded = $bounded + $i;
    $literals = 1.5 + 2.5;
    $byInts = $bounded / $ints;
    $pairs = $pair * 2.0;
    $plainProduct = $f * 2.0;
    $negatedPlain = -$f;
    $infinite = $positive * 0.0;
    $intByFloat = $ints / 2.0;
    $intMinusFloat = 10 - $bounded;
}

const FOLDED_MIN = -9223372036854775807 - 1;
const FOLDED_OVER = 9223372036854775807 + 1;
const FOLDED_MIXED = 1 + 2.5;

function folded(): void
{
    $min = FOLDED_MIN;
    $over = FOLDED_OVER;
    $mixed = FOLDED_MIXED;
}
