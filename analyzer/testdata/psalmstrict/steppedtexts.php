<?php

namespace SteppedTexts;

function steps(string $any, string $other, int|string $either): string
{
    $any++;
    ++$other;
    ++$either;
    $word = 'az';
    ++$word;

    return $any . $other . $either . $word;
}

/** @param numeric-string $digits */
function counts(string $digits, int $count, float $share, ?int $absent): string
{
    ++$digits;
    ++$count;
    ++$share;
    ++$absent;
    $written = '12';
    ++$written;

    return $digits . $count . $share . $absent . $written;
}

function decrements(string $any): string
{
    --$any;

    return (string) $any;
}
