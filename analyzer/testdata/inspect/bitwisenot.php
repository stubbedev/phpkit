<?php

namespace Inspect\BitwiseNot;

/**
 * @param non-empty-string $filled
 * @param int<1, 8>|string $either
 */
function inverted(string $filled, string $text, int|string $either, float $number): void
{
    $stillFilled = ~$filled;
    $string = ~$text;
    $literal = ~5;
    $both = ~$either;
    $whole = ~$number;
}
