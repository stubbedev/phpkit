<?php
namespace App\BenevolentOffsets;
/** @param array<int, int> $a */
function difference(array $a, $index, int $precision): int
{
    return isset($a[$index - $precision]) ? $a[$index - $precision] : 0;
}
/** @param array<int, int> $a */
function floats(array $a, float $f): int
{
    return $a[$f];
}
