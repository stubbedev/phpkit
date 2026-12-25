<?php

namespace OverflowingItems;

/** @param list<int> $list
 * @param array<string, int> $map */
function items(int $a, int $b, array $list, array $map): void
{
    $items = [$a + $b, 'k' => $a * $b, 'one' => 1];
    if (is_int($items[0]) || is_float($items['k'])) {
        echo 1;
    }
    if (is_int($items['one'])) {
        echo 1;
    }
    foreach ($items as $item) {
        if (is_float($item)) {
            echo 1;
        }
    }
    [$sum, $one, 'r' => [$nested]] = [$a + $b, 1, 'r' => [$a - $b]];
    if (is_int($sum) || is_int($nested)) {
        echo 1;
    }
    if (is_int($one)) {
        echo 1;
    }
    $sums = [];
    foreach ($list as $value) {
        if (is_int($value)) {
            $sums[] = $value + 1;
        }
    }
    foreach ($sums as $value) {
        if (is_int($value)) {
            echo 1;
        }
    }
    if (is_int($map['a'] ?? 1)) {
        echo 1;
    }
    $map['b'] = $a + 1;
    if (is_int($map['b'])) {
        echo 1;
    }
    $two = [[$a + 1]];
    if (is_int($two[0][0])) {
        echo 1;
    }
    if (is_array($two[0])) {
        echo 1;
    }
}

/** @param list<int> $list
 * @param list<int<0, 10>> $small
 * @param array{int<0, 5>, int<0, 5>} $few
 * @param int<0, 10> $digit */
function builtins(int $a, array $list, array $small, array $few, int $digit): void
{
    if (is_float(abs($a)) || is_float(array_sum($list)) || is_float(array_product($list)) || is_float(max($a + 1, 2))) {
        echo 1;
    }
    if (is_float(abs($digit))) {
        echo 1;
    }
    if (is_float(array_sum($small))) {
        echo 1;
    }
    if (is_float(array_product($small))) {
        echo 1;
    }
    if (is_float(array_sum($few))) {
        echo 1;
    }
    if (is_float(array_product($few))) {
        echo 1;
    }
    if (is_float(max($digit, 2))) {
        echo 1;
    }
}
