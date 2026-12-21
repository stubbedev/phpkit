<?php

namespace Inspect\ScalarCast;

/**
 * @template TInt of int
 * @param int<1, 5> $small
 * @param positive-int $positive
 * @param 'a'|'0'|'' $texts
 * @param 1|2.5|true|null $mixed
 * @param non-empty-array<int> $filled
 * @param array{} $none
 * @param TInt $bounded
 */
function casts(int $number, float $ratio, string $text, bool $flag, array $list, $small, $positive, $texts, $mixed, $filled, $none, $bounded, \stdClass $object): void
{
    $a = (int) $flag;
    $b = (int) $list;
    $c = (int) $small;
    $d = (int) $texts;
    $e = (int) $mixed;
    $f = (int) $filled;
    $g = (int) ' 12abc';
    $h = (int) 3.7;
    $i = (int) 1e20;
    $j = (int) '99999999999999999999';
    $k = (int) INF;
    $l = (int) $ratio;
    $m = (int) $bounded;
    $n = (float) $flag;
    $o = (float) $small;
    $p = (float) $positive;
    $q = (float) $mixed;
    $r = (float) '1.5e3';
    $s = (float) $number;
    $t = (bool) $filled;
    $u = (bool) $positive;
    $v = (bool) $object;
    $w = (bool) $none;
    $x = (bool) $text;
    $y = (int) $text;
}

/**
 * @param int<1, 5> $small
 * @param 'a'|'0'|'' $texts
 * @param non-empty-string $filled
 */
function functions($small, $texts, $filled, string $text): void
{
    $a = intval($small);
    $b = intval($texts);
    $c = intval($text, 16);
    $d = floatval($small);
    $e = doubleval($texts);
    $f = boolval($filled);
    $g = boolval($small);
}
