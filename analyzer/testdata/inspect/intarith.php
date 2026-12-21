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
