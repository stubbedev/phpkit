<?php

namespace Comparisoncallbacks;

/** @param array<string, int> $a
 * @param callable(string, string): int $s
 * @param callable(int, int): int $i */
function g(array $a, callable $s, callable $i): void
{
    print_r(array_udiff($a, $a, $s));
    print_r(array_udiff($a, $a, $a, $s));
    print_r(array_udiff_assoc($a, $a, $s));
    print_r(array_uintersect($a, $a, $s));
    print_r(array_uintersect_assoc($a, $a, $s));
    print_r(array_udiff_uassoc($a, $a, $s, $s));
    print_r(array_udiff($a, $a, $i));
    print_r(array_udiff($a, $a, function ($x, $y) {
        strrev($x);
        return $x <=> $y;
    }));
    print_r(array_diff_ukey($a, $a, function ($x, $y) {
        strrev($x);
        return $x <=> $y;
    }));
    print_r(array_diff_ukey($a, $a, 5));
    print_r(array_diff_ukey($a, 5, $s));
    print_r(array_diff_ukey($a, $s));
    print_r(array_diff_ukey($a, $a, 'strcmp'));
    print_r(array_udiff($a, $a, 'strcmp'));
}
