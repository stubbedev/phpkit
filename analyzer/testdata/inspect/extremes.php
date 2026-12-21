<?php

namespace Inspect\Extremes;

/**
 * @param int<1, max> $positive
 * @param int<1, 9>|string $mixed
 */
function extremes(int $any, int $positive, string $text, int|string $mixed): void
{
    $floor = max(0, 20 - $any);
    $clamped = min(350, max(0, 20 - $any));
    $between = max(5, 20 - strlen($text));
    $above = max(-3, $positive);
    $atMost = min($any, $positive);
    $capped = min(5, strlen($text));
    $kept = max($mixed, 5);
}
