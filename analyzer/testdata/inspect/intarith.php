<?php

namespace Inspect\IntArith;

/**
 * @param 1|2 $pair
 * @param 3|4 $other
 * @param int<1, 5> $small
 * @param positive-int $positive
 * @param int<-5, -1>|int<10, 20> $split
 * @param int<min, -2> $negative
 * @param int<0, max> $natural
 */
function products(int $number, bool $flag, $pair, $other, $small, $positive, $split, $negative, $natural): void
{
    $a = $pair * $other;
    $b = $small * 2;
    $c = $small * -1;
    $d = $positive * 2;
    $e = $number * 2;
    $f = $split * $split;
    $g = $negative * $natural;
    $h = $natural * 0;
    $i = 2 * 3;
    $j = $flag * 3;
    $k = PHP_INT_SIZE * 2;
    $l = PHP_INT_MAX * 2;
    $m = PHP_INT_MIN * -1;
}

/**
 * @param 1|2 $pair
 * @param int<-5, -1>|int<10, 20> $split
 * @param int<min, -2> $negative
 */
function sums($pair, $split, $negative): void
{
    $a = PHP_INT_MAX + 1;
    $b = PHP_INT_MAX + $pair;
    $c = PHP_INT_MIN - 1;
    $d = -$pair;
    $e = -$split;
    $f = -$negative;
    $g = -PHP_INT_MIN;
    $h = $split + 1;
}

/**
 * @param int<1, 10> $small
 * @param int<-5, 10> $mixedSign
 * @param int<0, max> $natural
 * @param int<min, -3> $negative
 * @param 1|7|9 $odd
 * @param int<-3, -1> $minusThree
 * @param int<2, 5> $two
 */
function modulos(int $number, $small, $mixedSign, $natural, $negative, $odd, $minusThree, $two): void
{
    $a = $small % 3;
    $b = $mixedSign % 3;
    $c = $natural % 4;
    $d = $number % 4;
    $e = $small % $mixedSign;
    $f = $negative % $small;
    $g = $number % $odd;
    $h = $number % $minusThree;
    $i = $mixedSign % $natural;
    $k = $small % PHP_INT_MIN;
    $l = $number % $number;
    $m = $small % $two;
    $n = $odd % $minusThree;
    $o = $negative % $negative;
}

/**
 * @param '3'|'4.5' $either
 */
function numericStrings(int $number, $either): void
{
    $a = '3' * 2;
    $b = '3' + '4.5';
    $c = '3.0' - 1;
    $d = " 3\n" * 2;
    $e = '1e3' + 1;
    $f = '6' / '3';
    $g = '7' / 2;
    $h = '7' % 4;
    $i = '2' ** 3;
    $j = $number * '3';
    $k = $number + '3.5';
    $l = $either * 2;
    $m = '-3' * 2;
    $n = '.5' * 2;
    $o = '9223372036854775808' * 1;
}

/**
 * @param int<1, 10> $small
 * @param int<-5, 5> $signed
 * @param int<0, max> $natural
 * @param 2|4 $even
 */
function quotients(int $any, int $small, int $signed, int $natural, int $even, int|float $number): void
{
    $halved = $small / 2;
    $byAny = $small / $any;
    $anyByAny = $any / $any;
    $bySigned = $small / $signed;
    $byRange = $natural / $small;
    $byEven = $small / $even;
    $negated = $signed / -1;
    $byOne = $any / 1;
    $byNumber = $small / $number;
    $overflow = PHP_INT_MIN / $small;
}

/**
 * @param '3'|'5' $digits
 */
function bitwiseScalars(int $any, string $digits, bool $flag): void
{
    $numericAnd = '3' & 1;
    $numericOr = 6 | '1';
    $fraction = '1.5' & 1;
    $exponent = '1e3' | 0;
    $literals = $digits & 1;
    $masked = '3' & $any;
    $truth = true & 1;
    $flagged = $flag | 2;
    $floating = 1.5 & 1;
    $nothing = null | 4;
}
