<?php

namespace Inspect\Ranges;

/**
 * @param 1|2 $one
 * @param 'a'|'b' $letter
 * @param numeric-string $numeric
 * @param non-empty-string $text
 * @param int<-5, 10> $span
 * @param 1|'x' $mixed
 * @param float<1.0, 2.0> $floats
 */
function ranges($one, $letter, $numeric, $text, $span, $mixed, $floats, int $i, float $f, int|string $is, ?int $ni, bool $b): void
{
    $letters = range('a', 'e');
    $ints = range(1, 5);
    $long = range(0, 100);
    $open = range($i, 5);
    $halves = range(1.5, 3);
    $floatLong = range(0.0, 100.0);
    $skipping = range('a', 'z', 2);
    $wide = range('A', 'z');
    $unionStart = range($one, 4);
    $letterUnion = range($letter, 'c');
    $numericString = range($numeric, '5');
    $numericInt = range($numeric, 5);
    $texts = range($text, 'z');
    $spanned = range($span, 20);
    $intOrString = range($is, 20);
    $floatInt = range($f, 20);
    $floatFloat = range($f, 20.0);
    $nullable = range($ni, 20);
    $unionEnd = range(1, $one);
    $unionEndStep = range(1, $one, 5);
    $unionStep = range(1, 2, $one);
    $mixedStart = range($mixed, 3);
    $floatRange = range($floats, 3);
    $boolean = range($b, 3);
    $zeroStep = range(1, 5, 0);
    $negativeStep = range(1, 5, -1);
    $down = range(5, 1, -1);
    $tooWide = range(1, 2, 5);
    $integralFloats = range(1.0, 3.0);
    $integralStep = range(1, 3, 1.0);
    $digits = range('1', '3');
    $numericStrings = range('1', '13');
    $letterNumber = range('a', 5);
    $tenths = range(0, 1, 0.1);
    $longStep = range(0, 1000, 3);
    $longFractionStep = range(0, 1000, 3.5);
    $letterFraction = range('a', 'z', 1.5);
    $empty = range('', 'c');
    $huge = range(1, 10000000000);
    $countdown = range(10, 1);
    $backwards = range('z', 'a', 3);
    $spaced = range(' 1', '3 ');
    $sixty = range(1, 60.0);
    $fiftyOne = range(1, 51);
    $fifty = range(1, 50);
    $letterNegative = range('a', 'z', -1);
    $letterIntegral = range('A', 'z', 1.0);
    $letterTwo = range('A', 'z', 2.0);
    $longIntegral = range(0, 300, 1.0);
    $halfLong = range(0.5, 300);
    $allDigits = range('0', '9');
    $digitLetters = range('0', 'z');
    $fiveToA = range('5', 'a');
    $negatives = range(-3, -1);
    $letterLong = range('a', 1000);
    $exponent = range('1e1', 12);
    $wordStart = range('ab', 'cd');
    $single = range(7, 7);
}
