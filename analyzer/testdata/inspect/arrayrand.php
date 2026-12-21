<?php

namespace Inspect\ArrayRand;

/**
 * @param non-empty-array<int, string> $filled
 * @param array{a: 1, b: 2} $shape
 * @param int<2, max> $several
 */
function picks($filled, $shape, int $count, $several): void
{
    $a = array_rand($filled, $count);
    $b = array_rand($filled, $several);
    $c = array_rand($filled, 1);
    $d = array_rand($shape, $count);
    $e = array_rand([]);
}
