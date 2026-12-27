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

function besideInfinity(int $any, int $other, string $text, float $float): void
{
    $lowest = min($any, INF);
    $highest = max(-INF, $any);
    $unbounded = max($any, INF);
    $lower = min($any, rand(0, 1) ? INF : $other);
    $upper = max(rand(0, 1) ? -INF : 7, $any);
    $bounded = min(strlen($text), rand(0, 1) ? INF : 5);
    $either = min($any, $float);
    $three = min($any, NAN, INF);
}
