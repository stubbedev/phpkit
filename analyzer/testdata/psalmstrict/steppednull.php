<?php

declare(strict_types=1);

namespace SteppedNull;

function lowered(?int $n): bool
{
    $n--;

    return $n === null;
}

function loweredFirst(?int $n): bool
{
    --$n;

    return $n === null;
}

function countedDown(?int $n): bool
{
    while ($n-- > 0) {
    }

    return $n === null;
}

function loweredFloat(?float $n): bool
{
    $n--;

    return $n === null;
}

function raised(?int $n): bool
{
    $n++;

    return $n === null;
}

function reduced(?int $n): bool
{
    $n -= 1;

    return $n === null;
}

function flagged(bool $flag): bool
{
    $flag++;

    return $flag === true;
}

function anything(mixed $n): bool
{
    $n--;

    return $n === null;
}

/** @param literal-string $text */
function letters(string $text): bool
{
    $text++;

    return $text === 'b' || $text === 6;
}
