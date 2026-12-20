<?php

namespace App\Comparisons;

/**
 * @param int<0, max> $count
 * @param int<1, 3> $width
 */
function compare(int $count, int $width, int $any): void
{
    if ($count < 0) {
        echo 'negative';
    }
    if ($width <= 3) {
        echo 'narrow';
    }
    $positive = $count >= 0;
    while ($width > 5) {
        echo 'wide';
    }
    if ($any < 0 || $width < 2) {
        echo 'maybe';
    }
}
